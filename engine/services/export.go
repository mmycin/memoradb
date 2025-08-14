package services

import (
	"fmt"

	"github.com/mmycin/memoradb/engine/store"
	"github.com/mmycin/memoradb/engine/utils/exports"
)

func ExportToCSV(name string) error {
	if storeName == MEMORY {
		if err := exports.ExportToCSV(name, data); err != nil {
			return err
		}
		return nil
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		return err
	}
	
	bodies := st.All()
	
	if err := exports.ExportToCSV(name, bodies); err != nil {
		return err
	}
	return nil
}

func ExportToJSON(name string) error {
	if storeName == MEMORY {
		if err := exports.ExportToJSON(name, data); err != nil {
			return err
		}
		return nil
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		return err
	}
	
	bodies := st.All()
	
	if err := exports.ExportToJSON(name, bodies); err != nil {
		return err
	}
	return nil
}

func ExportToMarkdown(name string) error {
	if storeName == MEMORY {
		if err := exports.ExportToMarkdown(name, data); err != nil {
			return err
		}
		return nil
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		return err
	}
	
	bodies := st.All()
	
	if err := exports.ExportToMarkdown(name, bodies); err != nil {
		return err
	}
	return nil
}

func ExportToYAML(name string) error {
	if storeName == MEMORY {
		if err := exports.ExportToYAML(name, data); err != nil {
			return err
		}
		return nil
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		return err
	}
	
	data := st.All()
	
	if err := exports.ExportToYAML(name, data); err != nil {
		return err
	}
	return nil
}

func ExportToHTMLTable(name string) error {
	if storeName == MEMORY {
		if err := exports.ExportToHTMLTable(name, data); err != nil {
			return err
		}
		return nil
	}
	st, err := store.NewStore(storeName)
	if err != nil {
		return err
	}
	
	bodies := st.All()
	
	if err := exports.ExportToHTMLTable(name, bodies); err != nil {
		return err
	}
	return nil
}

func ExportToSQLite(name string) error {
	if storeName == MEMORY {
		if err := exports.ExportBodyToSQLite(name, data, "data"); err != nil {
			return err
		}
		return nil
	}
	
	st, err := store.NewStore(storeName)
	if err != nil {
		fmt.Printf("Error accessing store: %v\n", err)
		return err
	}
	
	bodies := st.All() 
	
	
	err, storename := GetStoreName()
	if err != nil {
		return err
	}
	if err := exports.ExportBodyToSQLite(name, bodies, storename); err != nil {
		return err
	}
	return nil
}