package services

import (
	"fmt"
	"os"
	"strings"

	"github.com/mmycin/memoradb/engine/store"
	"github.com/mmycin/memoradb/engine/table"
	"github.com/mmycin/memoradb/engine/utils"
)

const MEMORY string = ":memory:"
var (
	storeDir string = utils.DATADIR + "/" + utils.Encode(".store")
	storeName string
	isStoreSelected bool
	data []store.Body
)

func UseStore(name string) {
	if name == MEMORY {
		storeName = name
		isStoreSelected = true
		fmt.Println("OK")
		return
	}
	encoded := utils.Encode(name)
	storePath := storeDir + "/" + encoded
	if _, err := os.Stat(storePath); os.IsNotExist(err) {
		fmt.Printf("No store found named: %s\n", name)
		return
	}
	storeName = storePath
	isStoreSelected = true
	fmt.Println("OK")

}

func Unuse() {
	UseStore(MEMORY)
}

func CreateStore(name string) {
	encoded := utils.Encode(name)
	storePath := storeDir + "/" + encoded
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		fmt.Printf("Error creating store directory: %v\n", err)
		return
	}
	if _, err := os.Stat(storePath); err == nil {
		fmt.Printf("Store already exists: %s\n", name)
		return
	}
	file, err := os.Create(storePath)
	if err != nil {
		fmt.Printf("Error creating store: %v\n", err)
		return
	}
	defer file.Close()
}

func DropStore(name string) {
	encoded := utils.Encode(name)
	storePath := storeDir + "/" + encoded
	if _, err := os.Stat(storePath); os.IsNotExist(err) {
		fmt.Printf("Store does not exist: %s\n", name)
		return
	}
	if err := os.Remove(storePath); err != nil {
		fmt.Printf("Error deleting store: %v\n", err)
		return
	}
}

func GetKeyValue(rest []string) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return
	}

	var key string = rest[0]
	var isShowTable bool

	splitKey := strings.Split(key, "::")
	if len(splitKey) > 1 && splitKey[1] == "table" {
		key = splitKey[0]
		isShowTable = true
	}

	if storeName == MEMORY {
		for _, kv := range data {
			if kv.Key == key {
				if isShowTable {
					utils.ShowJsonAsTable(kv.Value)
					return
				}
				if utils.IsValidJson(kv.Value) {
					utils.ShowJson(kv.Value)
				} else {
					fmt.Println(kv.Value)
				}
				return
			}
		}
		fmt.Println("Null")
		return
	}

	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return
	}

	val, found := st.Get(key)
	if !found {
		fmt.Println("Null")
		return
	}

	if isShowTable {
		utils.ShowJsonAsTable(val)
		return
	} else if utils.IsValidJson(val) {
		utils.ShowJson(val)
		return
	} else {
		fmt.Println(val)
	}
}

func GetAllKeys() {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return
	}

	if storeName == MEMORY {
		// utils.ShowJsonAsTable(data)
		var rows [][]string
		for _, kv := range data {
			if utils.IsValidJson(kv.Value) {
				rows = append(rows, []string{kv.Key, "[JSON]"})
			} else {
				rows = append(rows, []string{kv.Key, kv.Value})
			}
		}
		table.RenderTable(os.Stdout, []string{"Key", "Value"}, rows, "", false)
		return
	}

	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return
	}

	keys := st.All() // This should return []store.Pair or similar
	var rows [][]string
	if len(keys) == 0 {
		rows = [][]string{{"NULL", "NULL"}}
	}

	for _, kv := range keys {
		if utils.IsValidJson(kv.Value) {
			rows = append(rows, []string{kv.Key, "[JSON]"})
		} else {
			rows = append(rows, []string{kv.Key, kv.Value})
		}
	}

	table.RenderTable(os.Stdout, []string{"Key", "Value"}, rows, "", false)
}

func SetKeyValue(rest []string) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return
	}
	key := rest[0]
	value := strings.Join(rest[1:], " ")
	if storeName == MEMORY {
		data = append(data, store.Body{Key: key, Value: value})
		fmt.Println("OK")
		return
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return
	}
	if err := st.Set(key, value); err != nil {
		fmt.Printf("Error setting key: %v\n", err)
		return
	}
	fmt.Println("OK")
}

func UpdateKeyValue(rest []string) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return
	}
	key := rest[0]
	value := strings.Join(rest[1:], " ")
	if storeName == MEMORY {
		for i, kv := range data {
			if kv.Key == key {
				data[i].Value = value
				return
			}
		}
		fmt.Println("Null")
		return
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return
	}
	if err := st.UpdateKey(key, value); err != nil {
		fmt.Printf("Error updating key: %v\n", err)
		return
	} else {
		fmt.Println("1 row affected.")
	}
}

func RenameKey(rest []string) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return
	}
	oldKey := rest[1]
	newKey := rest[2]
	if storeName == MEMORY {
		for i, kv := range data {
			if kv.Key == oldKey {
				data[i].Key = newKey
				return
			}
		}
		return
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return
	}
	if err := st.RenameKey(oldKey, newKey); err != nil {
		fmt.Printf("Error renaming key: %v\n", err)
		return
	} else {
		fmt.Println("1 row affected.")
	}
}

func DeleteKey(key string) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return
	}
	if storeName == MEMORY {
		for i, kv := range data {
			if kv.Key == key {
				data = append(data[:i], data[i+1:]...)
				return
			}
		}
		// Key not found
		return
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return
	}
	if err := st.Delete(key); err != nil {
		fmt.Printf("Error deleting key: %v\n", err)
		return
	}
	fmt.Println("OK")
}

func ShowStores() {
	info, err := os.Stat(storeDir)
	if err != nil || !info.IsDir() {
		table.RenderTable(os.Stdout, []string{"Store"}, [][]string{{"NULL"}}, "", false)
		return
	}

	files, err := os.ReadDir(storeDir)
	if err != nil {
		fmt.Printf("Error reading directory: %v\n", err)
		return
	}

	var data [][]string
	for _, file := range files {
		if !file.IsDir() {
			name := utils.Decode(file.Name())
			if name == MEMORY {
				continue
			}
			data = append(data, []string{name})
		}
	}
	if len(data) == 0 {
		data = [][]string{{"NULL"}}
	}
	table.RenderTable(os.Stdout, []string{"Store"}, data, "", false)
}

func RenameStore(rest []string) {
	oldName := rest[1]
	newName := rest[2]

	if err := store.RenameStore(oldName, newName); err != nil {
		fmt.Printf("Error renaming store: %v\n", err)
		return
	}
	fmt.Printf("OK\n")
}

func NoStore() {
	storeName  = utils.Encode(MEMORY)
	isStoreSelected = false
	fmt.Println("OK")
}

func LoadDefaultStore() {
	UseStore(MEMORY)
}

func ShowStore() {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Null")
		return
	}
	if storeName == MEMORY {
		fmt.Println(storeName)
		return
	}
	storeName = strings.Split(storeName, "/")[2]
	storeName = utils.Decode(storeName)
	fmt.Println(storeName)
}

func GetStoreName() string {
	if storeName == "" || !isStoreSelected {
		return "NULL"
	}
	if storeName == MEMORY {
		return storeName
	}
	storeName = strings.Split(storeName, "/")[2]
	storeName = utils.Decode(storeName)
	return storeName
}