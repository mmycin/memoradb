package services

import (
	"errors"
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

func UseStore(name string) error {
	if name == MEMORY {
		storeName = name
		isStoreSelected = true
		return nil
	}
	encoded := utils.Encode(name)
	storePath := storeDir + "/" + encoded
	if _, err := os.Stat(storePath); os.IsNotExist(err) {
		fmt.Printf("No store found named: %s\n", name)
		return errors.New("no store found named: " + name)
	}
	storeName = storePath
	isStoreSelected = true
	return nil
}

func Unuse() {
	UseStore(MEMORY)
}

func CreateStore(name string) error {
	encoded := utils.Encode(name)
	storePath := storeDir + "/" + encoded
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		fmt.Printf("Error creating store directory: %v\n", err)
		return errors.New("error creating store directory: " + err.Error())
	}
	if _, err := os.Stat(storePath); err == nil {
		fmt.Printf("Store already exists: %s\n", name)
		return errors.New("store already exists: " + name)
	}
	file, err := os.Create(storePath)
	if err != nil {
		fmt.Printf("Error creating store: %v\n", err)
		return errors.New("error creating store: " + err.Error())
	}
	defer file.Close()
	return nil
}

func DropStore(name string) error {
	encoded := utils.Encode(name)
	storePath := storeDir + "/" + encoded
	if _, err := os.Stat(storePath); os.IsNotExist(err) {
		fmt.Printf("Store does not exist: %s\n", name)
		return errors.New("store does not exist: " + name)
	}
	if err := os.Remove(storePath); err != nil {
		fmt.Printf("Error deleting store: %v\n", err)
		return errors.New("error deleting store: " + err.Error())
	}
	return nil
}

func GetKeyValue(rest []string) (error, store.Body) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return errors.New("no store selected"), store.Body{}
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
					return nil, kv
				}
				if utils.IsValidJson(kv.Value) {
					utils.ShowJson(kv.Value)
				} else {
					fmt.Println(kv.Value)
				}
				return nil, kv
			}
		}
		return errors.New("key not found: " + key), store.Body{}
	}

	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return errors.New("error accessing store: " + err.Error()), store.Body{}
	}

	val, found := st.Get(key)
	if !found {
		fmt.Println("Null")
		return errors.New("key not found: " + key), store.Body{}
	}

	if isShowTable {
		utils.ShowJsonAsTable(val)
		return nil, store.Body{Key: key, Value: val}
	} else if utils.IsValidJson(val) {
		utils.ShowJson(val)
		return nil, store.Body{Key: key, Value: val}
	} else {
		fmt.Println(val)
		return nil, store.Body{Key: key, Value: val}
	}
}

func GetAllKeys() (error, []store.Body) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return errors.New("no store selected"), []store.Body{}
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
		return nil, data
	}

	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return errors.New("error accessing store: " + err.Error()), []store.Body{}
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
	return nil, keys
}

func SetKeyValue(rest []string) (error, bool) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return errors.New("no store selected"), false
	}
	key := rest[0]
	value := strings.Join(rest[1:], " ")
	if storeName == MEMORY {
		data = append(data, store.Body{Key: key, Value: value})
		fmt.Println("OK")
		return nil, true
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return errors.New("error accessing store: " + err.Error()), false
	}
	if err := st.Set(key, value); err != nil {
		fmt.Printf("Error setting key: %v\n", err)
		return errors.New("error setting key: " + err.Error()), false
	}
	fmt.Println("OK")
	return nil, true
}

func UpdateKeyValue(rest []string) (error, bool) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return errors.New("no store selected"), false
	}
	key := rest[0]
	value := strings.Join(rest[1:], " ")
	if storeName == MEMORY {
		for i, kv := range data {
			if kv.Key == key {
				data[i].Value = value
				return nil, true
			}
		}
		fmt.Println("Null")
		return errors.New("key not found: " + key), false
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return errors.New("error accessing store: " + err.Error()), false
	}
	if err := st.UpdateKey(key, value); err != nil {
		fmt.Printf("Error updating key: %v\n", err)
		return errors.New("error updating key: " + err.Error()), false
	} else {
		fmt.Println("1 row affected.")
		return nil, true
	}
}

func RenameKey(rest []string) (error, bool) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return errors.New("no store selected"), false
	}
	oldKey := rest[1]
	newKey := rest[2]
	if storeName == MEMORY {
		for i, kv := range data {
			if kv.Key == oldKey {
				data[i].Key = newKey
				return nil, true
			}
		}
		return errors.New("key not found: " + oldKey), false
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return errors.New("error accessing store: " + err.Error()), false
	}
	if err := st.RenameKey(oldKey, newKey); err != nil {
		fmt.Printf("Error renaming key: %v\n", err)
		return errors.New("error renaming key: " + err.Error()), false
	} else {
		fmt.Println("1 row affected.")
		return nil, true
	}
}

func DeleteKey(key string) (error, bool) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Error: no store selected")
		return errors.New("no store selected"), false
	}
	if storeName == MEMORY {
		for i, kv := range data {
			if kv.Key == key {
				data = append(data[:i], data[i+1:]...)
				return nil, true
			}
		}
		// Key not found
		return errors.New("key not found: " + key), false
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return errors.New("error accessing store: " + err.Error()), false
	}
	if err := st.Delete(key); err != nil {
		fmt.Printf("Error deleting key: %v\n", err)
		return errors.New("error deleting key: " + err.Error()), false
	}
	fmt.Println("OK")
	return nil, true
}

func ShowStores() (error, [][]string) {
	info, err := os.Stat(storeDir)
	if err != nil || !info.IsDir() {
		table.RenderTable(os.Stdout, []string{"Store"}, [][]string{{"NULL"}}, "", false)
		return nil, [][]string{}
	}

	files, err := os.ReadDir(storeDir)
	if err != nil {
		fmt.Printf("Error reading directory: %v\n", err)
		return errors.New("error reading directory: " + err.Error()), [][]string{}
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
	return nil, data
}

func RenameStore(rest []string) (error, bool) {
	oldName := rest[1]
	newName := rest[2]

	if err := store.RenameStore(oldName, newName); err != nil {
		fmt.Printf("Error renaming store: %v\n", err)
		return errors.New("error renaming store: " + err.Error()), false
	}
	fmt.Printf("OK\n")
	return nil, true
}

func NoStore() {
	storeName  = utils.Encode(MEMORY)
	isStoreSelected = false
	fmt.Println("OK")
}

func LoadDefaultStore() (error, bool) {
	err := UseStore(MEMORY)
	if err != nil {
		return errors.New("error loading default store: " + err.Error()), false
	}
	return nil, true
}

func ShowStore() (error, string) {
	if storeName == "" || !isStoreSelected {
		fmt.Println("Null")
		return errors.New("no store selected"), "NULL"
	}
	if storeName == MEMORY {
		fmt.Println(storeName)
		return nil, storeName
	}
	storeName = strings.Split(storeName, "/")[2]
	storeName = utils.Decode(storeName)
	fmt.Println(storeName)
	return nil, storeName
}

func GetStoreName() (error, string) {
	if storeName == "" || !isStoreSelected {
		return errors.New("no store selected"), "NULL"
	}
	if storeName == MEMORY {
		return nil, storeName
	}
	storeName = strings.Split(storeName, "/")[2]
	storeName = utils.Decode(storeName)
	return nil, storeName
}