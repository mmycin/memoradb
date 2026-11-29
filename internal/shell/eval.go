package shell

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/mmycin/memoradb"
	"github.com/mmycin/memoradb/internal/export"
	"github.com/mmycin/memoradb/internal/table"
	lua "github.com/yuin/gopher-lua"
	"golang.org/x/term"
)

// Session encapsulates an interactive or scripted MemoraDB shell session without global state.
type Session struct {
	db          *memoradb.DB
	activeStore *memoradb.Store
	out         io.Writer
	errOut      io.Writer
	in          io.Reader
	luaState    *lua.LState
}

// NewSession creates a new shell Session bound to db.
func NewSession(db *memoradb.DB, in io.Reader, out, errOut io.Writer) *Session {
	if in == nil {
		in = os.Stdin
	}
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}
	s := &Session{
		db:          db,
		activeStore: db.MemoryStore(),
		in:          in,
		out:         out,
		errOut:      errOut,
	}
	s.initLua()
	return s
}

// Close releases resources held by the session (such as the Lua VM).
func (s *Session) Close() {
	if s.luaState != nil {
		s.luaState.Close()
		s.luaState = nil
	}
}

// ActiveStoreName returns the currently selected store's name.
func (s *Session) ActiveStoreName() string {
	if s.activeStore == nil {
		return memoradb.MemoryStoreName
	}
	return s.activeStore.Name()
}

// Exec executes a single MemoraDB shell command line.
func (s *Session) Exec(line string) (shouldExit bool, err error) {
	tokens, err := Tokenize(line)
	if err != nil {
		return false, err
	}
	if len(tokens) == 0 {
		return false, nil
	}

	root := strings.ToUpper(tokens[0])
	rest := tokens[1:]

	switch root {
	case "PING":
		fmt.Fprintln(s.out, "PONG")
		return false, nil

	case ".HELP", "HELP":
		s.printHelp(Commands)
		return false, nil

	case "CLS", "CLEAR":
		clearScreen(s.out)
		return false, nil

	case "QUIT", ".QUIT", "EXIT":
		return true, nil

	case "CREATE":
		if len(rest) == 2 && strings.EqualFold(rest[0], "STORE") {
			if _, err := s.db.CreateStore(rest[1]); err != nil {
				return false, err
			}
			fmt.Fprintln(s.out, "OK")
			return false, nil
		}
		return false, fmt.Errorf("usage: CREATE STORE <name>")

	case "USE":
		if len(rest) != 1 {
			return false, fmt.Errorf("usage: USE <store>")
		}
		st, err := s.db.OpenStore(rest[0])
		if err != nil {
			return false, err
		}
		s.activeStore = st
		fmt.Fprintln(s.out, "OK")
		return false, nil

	case "UNUSE":
		s.activeStore = s.db.MemoryStore()
		fmt.Fprintln(s.out, "OK")
		return false, nil

	case "DROP":
		var target string
		if len(rest) == 2 && strings.EqualFold(rest[0], "STORE") {
			target = rest[1]
		} else if len(rest) == 1 {
			target = rest[0]
		} else {
			return false, fmt.Errorf("usage: DROP STORE <name>")
		}
		if err := s.db.DropStore(target); err != nil {
			return false, err
		}
		if s.activeStore != nil && s.activeStore.Name() == target {
			s.activeStore = s.db.MemoryStore()
		}
		fmt.Fprintln(s.out, "OK")
		return false, nil

	case "SHOW":
		if len(rest) == 1 && strings.EqualFold(rest[0], "STORES") {
			return false, s.showStores()
		}
		if len(rest) == 1 && strings.EqualFold(rest[0], "USER") {
			fmt.Fprintf(s.out, "Username: %s\n", s.db.Username())
			return false, nil
		}
		return false, fmt.Errorf("usage: SHOW STORES | SHOW USER")

	case "CURRENT":
		if len(rest) == 1 && strings.EqualFold(rest[0], "STORE") {
			fmt.Fprintln(s.out, s.ActiveStoreName())
			return false, nil
		}
		if len(rest) == 1 && strings.EqualFold(rest[0], "USER") {
			fmt.Fprintf(s.out, "Username: %s\n", s.db.Username())
			return false, nil
		}
		return false, fmt.Errorf("usage: CURRENT STORE | CURRENT USER")

	case "RENAME":
		if len(rest) == 3 && strings.EqualFold(rest[0], "STORE") {
			oldName, newName := rest[1], rest[2]
			if err := s.db.RenameStore(oldName, newName); err != nil {
				return false, err
			}
			if s.activeStore != nil && s.activeStore.Name() == oldName {
				if st, err := s.db.OpenStore(newName); err == nil {
					s.activeStore = st
				}
			}
			fmt.Fprintln(s.out, "OK")
			return false, nil
		}
		if len(rest) == 3 && strings.EqualFold(rest[0], "KEY") {
			if err := s.activeStore.RenameKey(rest[1], rest[2]); err != nil {
				return false, err
			}
			fmt.Fprintln(s.out, "OK")
			return false, nil
		}
		return false, fmt.Errorf("usage: RENAME STORE <old> <new> | RENAME KEY <old> <new>")

	case "SET":
		key, val, err := ParseKVArgs(rest)
		if err != nil {
			return false, fmt.Errorf("usage: SET <key> [=] <value>")
		}
		if err := s.activeStore.Set(key, val); err != nil {
			return false, err
		}
		fmt.Fprintln(s.out, "OK")
		return false, nil

	case "UPDATE":
		key, val, err := ParseKVArgs(rest)
		if err != nil {
			return false, fmt.Errorf("usage: UPDATE <key> [=] <value>")
		}
		if err := s.activeStore.Update(key, val); err != nil {
			return false, err
		}
		fmt.Fprintln(s.out, "OK")
		return false, nil

	case "GET":
		if len(rest) != 1 {
			return false, fmt.Errorf("usage: GET <key>[::table]")
		}
		key := rest[0]
		asTable := false
		if strings.HasSuffix(key, "::table") {
			key = strings.TrimSuffix(key, "::table")
			asTable = true
		}
		val, ok := s.activeStore.Get(key)
		if !ok {
			return false, fmt.Errorf("%w: %s", memoradb.ErrKeyNotFound, key)
		}
		if asTable {
			if err := table.RenderJSONTable(s.out, val); err != nil {
				return false, err
			}
		} else if table.IsJSONObjectOrArray(val) {
			fmt.Fprintln(s.out, table.FormatPrettyJSON(val))
		} else {
			fmt.Fprintln(s.out, val)
		}
		return false, nil

	case "DELETE":
		if len(rest) == 1 {
			if err := s.activeStore.Delete(rest[0]); err != nil {
				return false, err
			}
			fmt.Fprintln(s.out, "OK")
			return false, nil
		}
		if len(rest) == 2 && rest[1] == "--permanent" {
			if err := s.activeStore.Purge(rest[0]); err != nil {
				return false, err
			}
			fmt.Fprintln(s.out, "OK")
			return false, nil
		}
		return false, fmt.Errorf("usage: DELETE <key> [--permanent]")

	case "LIST":
		if len(rest) == 1 && strings.EqualFold(rest[0], "ALL") {
			s.renderEntries(s.activeStore.All())
			return false, nil
		}
		return false, fmt.Errorf("usage: LIST ALL")

	case "SEARCH":
		if len(rest) < 1 {
			return false, fmt.Errorf("usage: SEARCH <query>")
		}
		query := strings.Join(rest, " ")
		s.renderEntries(s.activeStore.Search(query))
		return false, nil

	case "SNAPSHOT":
		return false, s.execSnapshot(rest)

	case "TRASH":
		return false, s.execTrash(rest)

	case "EXPORT":
		return false, s.execExport(rest)

	case "CHANGE":
		return false, s.execChangeUser(rest)

	default:
		suggestions := Suggest(line, 3)
		if len(suggestions) > 0 {
			return false, fmt.Errorf("unknown command %q. Did you mean: %s", tokens[0], strings.Join(suggestions, ", "))
		}
		return false, fmt.Errorf("unknown command %q (type '.help' for commands)", tokens[0])
	}
}

func (s *Session) execSnapshot(rest []string) error {
	if len(rest) == 0 {
		return fmt.Errorf("usage: SNAPSHOT <CREATE|LIST|ROLLBACK|RESTORE|DELETE>")
	}
	sub := strings.ToUpper(rest[0])
	switch sub {
	case "CREATE":
		title := strings.Join(rest[1:], " ")
		info, err := s.db.CreateSnapshot(title)
		if err != nil {
			return err
		}
		fmt.Fprintf(s.out, "Snapshot created: %s (%s, %d stores, %d entries)\n", info.Title, info.ID, info.StoreCount, info.EntryCount)
		return nil

	case "LIST":
		snaps, err := s.db.ListSnapshots()
		if err != nil {
			return err
		}
		rows := make([][]string, 0, len(snaps))
		for _, sn := range snaps {
			rows = append(rows, []string{
				sn.ID,
				sn.Title,
				strconv.Itoa(sn.StoreCount),
				strconv.Itoa(sn.EntryCount),
				sn.CreatedAt.Local().Format("2006-01-02 15:04:05"),
			})
		}
		if len(rows) == 0 {
			rows = [][]string{{"NULL", "NULL", "0", "0", "NULL"}}
		}
		table.RenderTable(s.out, []string{"SnapID", "Title", "Stores", "Entries", "Created"}, rows, false)
		return nil

	case "ROLLBACK":
		if len(rest) < 2 {
			return fmt.Errorf("usage: SNAPSHOT ROLLBACK <title|id>")
		}
		target := strings.Join(rest[1:], " ")
		if err := s.db.RollbackSnapshot(target); err != nil {
			return err
		}
		s.refreshActiveStoreAfterRollback()
		fmt.Fprintln(s.out, "OK")
		return nil

	case "RESTORE":
		if err := s.db.RestorePresent(); err != nil {
			return err
		}
		s.refreshActiveStoreAfterRollback()
		fmt.Fprintln(s.out, "OK")
		return nil

	case "DELETE":
		if len(rest) < 2 {
			return fmt.Errorf("usage: SNAPSHOT DELETE <title|id>")
		}
		target := strings.Join(rest[1:], " ")
		if err := s.db.DeleteSnapshot(target); err != nil {
			return err
		}
		fmt.Fprintln(s.out, "OK")
		return nil

	default:
		return fmt.Errorf("usage: SNAPSHOT <CREATE|LIST|ROLLBACK|RESTORE|DELETE>")
	}
}

func (s *Session) refreshActiveStoreAfterRollback() {
	if s.activeStore == nil || s.activeStore.IsMemory() {
		return
	}
	if st, err := s.db.OpenStore(s.activeStore.Name()); err == nil {
		s.activeStore = st
	} else {
		s.activeStore = s.db.MemoryStore()
	}
}

func (s *Session) execTrash(rest []string) error {
	if len(rest) == 0 {
		return fmt.Errorf("usage: TRASH <LIST|RESTORE|DELETE|EMPTY>")
	}
	sub := strings.ToUpper(rest[0])
	switch sub {
	case "LIST":
		var items []memoradb.TrashItem
		var err error
		if len(rest) >= 2 {
			items, err = s.db.ListTrashByStore(rest[1])
		} else {
			items, err = s.db.ListTrash()
		}
		if err != nil {
			return err
		}
		rows := make([][]string, 0, len(items))
		for _, item := range items {
			target := item.Key
			if item.Kind == memoradb.TrashKindStore {
				target = fmt.Sprintf("[%d entries]", len(item.Entries))
			}
			rows = append(rows, []string{
				item.ID,
				string(item.Kind),
				item.StoreName,
				target,
				item.DeletedAt.Local().Format("2006-01-02 15:04:05"),
			})
		}
		if len(rows) == 0 {
			rows = [][]string{{"NULL", "NULL", "NULL", "NULL", "NULL"}}
		}
		table.RenderTable(s.out, []string{"TrashID", "Kind", "Store", "Target", "DeletedAt"}, rows, false)
		return nil

	case "RESTORE":
		if len(rest) < 2 {
			return fmt.Errorf("usage: TRASH RESTORE <id> [--overwrite]")
		}
		overwrite := len(rest) >= 3 && rest[2] == "--overwrite"
		if err := s.db.RestoreTrash(rest[1], overwrite); err != nil {
			return err
		}
		s.refreshActiveStoreAfterRollback()
		fmt.Fprintln(s.out, "OK")
		return nil

	case "DELETE":
		if len(rest) != 2 {
			return fmt.Errorf("usage: TRASH DELETE <id>")
		}
		if err := s.db.DeleteTrash(rest[1]); err != nil {
			return err
		}
		fmt.Fprintln(s.out, "OK")
		return nil

	case "EMPTY":
		if err := s.db.EmptyTrash(); err != nil {
			return err
		}
		fmt.Fprintln(s.out, "OK")
		return nil

	default:
		return fmt.Errorf("usage: TRASH <LIST|RESTORE|DELETE|EMPTY>")
	}
}

func (s *Session) execExport(rest []string) error {
	if len(rest) < 1 || len(rest) > 2 {
		return fmt.Errorf("usage: EXPORT <json|csv|yaml|markdown|html|sqlite> [filepath]")
	}
	format, err := export.ParseFormat(rest[0])
	if err != nil {
		return err
	}
	outPath := ""
	if len(rest) == 2 {
		outPath = rest[1]
	} else {
		base := s.ActiveStoreName()
		if base == memoradb.MemoryStoreName {
			base = "memory"
		}
		outPath = base + export.DefaultExtension(format)
	}
	if err := s.activeStore.Export(format, outPath); err != nil {
		return err
	}
	fmt.Fprintf(s.out, "Exported %s to %s\n", s.ActiveStoreName(), outPath)
	return nil
}

func (s *Session) execChangeUser(rest []string) error {
	if len(rest) == 0 {
		return fmt.Errorf("usage: CHANGE USERNAME [name] | CHANGE PASSWORD")
	}
	sub := strings.ToUpper(rest[0])
	switch sub {
	case "USERNAME":
		var newName string
		if len(rest) >= 2 {
			newName = rest[1]
		} else {
			fmt.Fprint(s.out, "Enter new username: ")
			reader := bufio.NewReader(s.in)
			line, err := reader.ReadString('\n')
			if err != nil {
				return err
			}
			newName = strings.TrimSpace(line)
		}
		if err := s.db.ChangeUsername(newName); err != nil {
			return err
		}
		fmt.Fprintln(s.out, "Username changed successfully.")
		return nil

	case "PASSWORD":
		oldPass, err := readSecretPrompt(s.in, s.out, "Enter current password: ")
		if err != nil {
			return err
		}
		newPass, err := readSecretPrompt(s.in, s.out, "Enter new password: ")
		if err != nil {
			return err
		}
		confirm, err := readSecretPrompt(s.in, s.out, "Confirm new password: ")
		if err != nil {
			return err
		}
		if newPass != confirm {
			return fmt.Errorf("passwords do not match")
		}
		if err := s.db.ChangePassword(oldPass, newPass); err != nil {
			return err
		}
		fmt.Fprintln(s.out, "Password changed successfully.")
		return nil

	default:
		return fmt.Errorf("usage: CHANGE USERNAME [name] | CHANGE PASSWORD")
	}
}

func (s *Session) showStores() error {
	stores, err := s.db.ListStores()
	if err != nil {
		return err
	}
	rows := make([][]string, 0, len(stores))
	for _, name := range stores {
		marker := ""
		if name == s.ActiveStoreName() {
			marker = "*"
		}
		rows = append(rows, []string{name, marker})
	}
	if len(rows) == 0 {
		rows = [][]string{{"NULL", ""}}
	}
	table.RenderTable(s.out, []string{"Store", "Active"}, rows, false)
	return nil
}

func (s *Session) renderEntries(entries []memoradb.Entry) {
	rows := make([][]string, 0, len(entries))
	for _, e := range entries {
		val := e.Value
		if table.IsJSONObjectOrArray(val) {
			val = "[JSON]"
		}
		rows = append(rows, []string{e.Key, val})
	}
	if len(rows) == 0 {
		rows = [][]string{{"NULL", "NULL"}}
	}
	table.RenderTable(s.out, []string{"Key", "Value"}, rows, true)
}

func (s *Session) printHelp(specs []CommandSpec) {
	rows := make([][]string, len(specs))
	for i, cmd := range specs {
		rows[i] = []string{cmd.Name, cmd.Help}
	}
	table.RenderTable(s.out, []string{"Command", "Description"}, rows, false)
}

func readSecretPrompt(in io.Reader, out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	if f, ok := in.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(out)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(b)), nil
	}
	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func clearScreen(out io.Writer) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = out
	_ = cmd.Run()
}

func printError(out io.Writer, err error) {
	fmt.Fprintln(out, color.RedString("Error:"), err)
}
