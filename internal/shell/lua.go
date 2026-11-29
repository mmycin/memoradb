package shell

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/mmycin/memoradb/internal/export"
	lua "github.com/yuin/gopher-lua"
)

func (s *Session) initLua() {
	L := lua.NewState()
	s.luaState = L

	okResult := func(L *lua.LState, err error) int {
		if err != nil {
			L.Push(lua.LFalse)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(lua.LTrue)
		return 1
	}

	L.SetGlobal("help", L.NewFunction(func(L *lua.LState) int {
		s.printHelp(LuaCommands)
		return 0
	}))
	L.SetGlobal("cls", L.NewFunction(func(L *lua.LState) int {
		clearScreen(s.out)
		return 0
	}))
	L.SetGlobal("ping", L.NewFunction(func(L *lua.LState) int {
		fmt.Fprintln(s.out, "PONG")
		L.Push(lua.LString("PONG"))
		return 1
	}))

	L.SetGlobal("show_user", L.NewFunction(func(L *lua.LState) int {
		L.Push(lua.LString(s.db.Username()))
		return 1
	}))
	L.SetGlobal("change_username", L.NewFunction(func(L *lua.LState) int {
		return okResult(L, s.db.ChangeUsername(L.CheckString(1)))
	}))

	L.SetGlobal("create_store", L.NewFunction(func(L *lua.LState) int {
		_, err := s.db.CreateStore(L.CheckString(1))
		return okResult(L, err)
	}))

	useFn := L.NewFunction(func(L *lua.LState) int {
		st, err := s.db.OpenStore(L.CheckString(1))
		if err != nil {
			return okResult(L, err)
		}
		s.activeStore = st
		return okResult(L, nil)
	})
	L.SetGlobal("use", useFn)
	L.SetGlobal("use_store", useFn)

	unuseFn := L.NewFunction(func(L *lua.LState) int {
		s.activeStore = s.db.MemoryStore()
		L.Push(lua.LTrue)
		return 1
	})
	L.SetGlobal("unuse", unuseFn)
	L.SetGlobal("unuse_store", unuseFn)

	dropFn := L.NewFunction(func(L *lua.LState) int {
		name := L.CheckString(1)
		err := s.db.DropStore(name)
		if err == nil && s.activeStore != nil && s.activeStore.Name() == name {
			s.activeStore = s.db.MemoryStore()
		}
		return okResult(L, err)
	})
	L.SetGlobal("drop_store", dropFn)
	L.SetGlobal("drop", dropFn)

	L.SetGlobal("rename_store", L.NewFunction(func(L *lua.LState) int {
		oldName := L.CheckString(1)
		newName := L.CheckString(2)
		err := s.db.RenameStore(oldName, newName)
		if err == nil && s.activeStore != nil && s.activeStore.Name() == oldName {
			if st, openErr := s.db.OpenStore(newName); openErr == nil {
				s.activeStore = st
			}
		}
		return okResult(L, err)
	}))

	L.SetGlobal("show_stores", L.NewFunction(func(L *lua.LState) int {
		stores, err := s.db.ListStores()
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		tbl := L.NewTable()
		for _, name := range stores {
			tbl.Append(lua.LString(name))
		}
		L.Push(tbl)
		return 1
	}))

	L.SetGlobal("current_store", L.NewFunction(func(L *lua.LState) int {
		L.Push(lua.LString(s.ActiveStoreName()))
		return 1
	}))

	L.SetGlobal("set", L.NewFunction(func(L *lua.LState) int {
		return okResult(L, s.activeStore.Set(L.CheckString(1), L.CheckString(2)))
	}))
	L.SetGlobal("update", L.NewFunction(func(L *lua.LState) int {
		return okResult(L, s.activeStore.Update(L.CheckString(1), L.CheckString(2)))
	}))
	L.SetGlobal("get", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(1)
		val, ok := s.activeStore.Get(key)
		if !ok {
			L.Push(lua.LNil)
			L.Push(lua.LString("key not found"))
			return 2
		}
		L.Push(lua.LString(val))
		return 1
	}))

	delFn := L.NewFunction(func(L *lua.LState) int {
		return okResult(L, s.activeStore.Delete(L.CheckString(1)))
	})
	L.SetGlobal("delete", delFn)
	L.SetGlobal("delete_key", delFn)

	L.SetGlobal("rename_key", L.NewFunction(func(L *lua.LState) int {
		return okResult(L, s.activeStore.RenameKey(L.CheckString(1), L.CheckString(2)))
	}))

	L.SetGlobal("list_all", L.NewFunction(func(L *lua.LState) int {
		tbl := L.NewTable()
		for _, e := range s.activeStore.All() {
			tbl.RawSetString(e.Key, lua.LString(e.Value))
		}
		L.Push(tbl)
		return 1
	}))

	L.SetGlobal("search", L.NewFunction(func(L *lua.LState) int {
		tbl := L.NewTable()
		for _, e := range s.activeStore.Search(L.CheckString(1)) {
			tbl.RawSetString(e.Key, lua.LString(e.Value))
		}
		L.Push(tbl)
		return 1
	}))

	L.SetGlobal("snapshot_create", L.NewFunction(func(L *lua.LState) int {
		title := L.OptString(1, "")
		info, err := s.db.CreateSnapshot(title)
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(lua.LString(info.Title))
		return 1
	}))
	L.SetGlobal("snapshot_list", L.NewFunction(func(L *lua.LState) int {
		snaps, err := s.db.ListSnapshots()
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		tbl := L.NewTable()
		for _, sn := range snaps {
			tbl.Append(lua.LString(sn.Title))
		}
		L.Push(tbl)
		return 1
	}))
	L.SetGlobal("snapshot_rollback", L.NewFunction(func(L *lua.LState) int {
		err := s.db.RollbackSnapshot(L.CheckString(1))
		if err == nil {
			s.refreshActiveStoreAfterRollback()
		}
		return okResult(L, err)
	}))
	L.SetGlobal("snapshot_restore", L.NewFunction(func(L *lua.LState) int {
		err := s.db.RestorePresent()
		if err == nil {
			s.refreshActiveStoreAfterRollback()
		}
		return okResult(L, err)
	}))
	L.SetGlobal("snapshot_delete", L.NewFunction(func(L *lua.LState) int {
		return okResult(L, s.db.DeleteSnapshot(L.CheckString(1)))
	}))

	L.SetGlobal("trash_list", L.NewFunction(func(L *lua.LState) int {
		storeFilter := L.OptString(1, "")
		items, err := s.db.ListTrash()
		if storeFilter != "" {
			items, err = s.db.ListTrashByStore(storeFilter)
		}
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		tbl := L.NewTable()
		for _, item := range items {
			tbl.Append(lua.LString(item.ID))
		}
		L.Push(tbl)
		return 1
	}))
	L.SetGlobal("trash_restore", L.NewFunction(func(L *lua.LState) int {
		id := L.CheckString(1)
		overwrite := L.OptBool(2, false)
		err := s.db.RestoreTrash(id, overwrite)
		if err == nil {
			s.refreshActiveStoreAfterRollback()
		}
		return okResult(L, err)
	}))
	L.SetGlobal("trash_delete", L.NewFunction(func(L *lua.LState) int {
		return okResult(L, s.db.DeleteTrash(L.CheckString(1)))
	}))
	L.SetGlobal("trash_empty", L.NewFunction(func(L *lua.LState) int {
		return okResult(L, s.db.EmptyTrash())
	}))

	registerExport := func(fnName string, format export.Format) {
		L.SetGlobal(fnName, L.NewFunction(func(L *lua.LState) int {
			path := L.OptString(1, "")
			if path == "" {
				base := s.ActiveStoreName()
				if base == ":memory:" {
					base = "memory"
				}
				path = base + export.DefaultExtension(format)
			}
			return okResult(L, s.activeStore.Export(format, path))
		}))
	}
	registerExport("export_json", export.FormatJSON)
	registerExport("export_csv", export.FormatCSV)
	registerExport("export_yaml", export.FormatYAML)
	registerExport("export_markdown", export.FormatMarkdown)
	registerExport("export_html", export.FormatHTML)
	registerExport("export_sqlite", export.FormatSQLite)
}

// ExecLua executes a single Lua snippet in the session's Lua VM.
func (s *Session) ExecLua(code string) error {
	if s.luaState == nil {
		s.initLua()
	}
	if err := s.luaState.DoString(code); err != nil {
		msg := err.Error()
		if strings.Contains(msg, "at EOF") {
			fmt.Fprintln(s.errOut, color.RedString("Syntax Error: Incomplete Lua statement."))
		} else {
			fmt.Fprintln(s.errOut, color.RedString("Lua Error:"), msg)
		}
		return err
	}
	return nil
}
