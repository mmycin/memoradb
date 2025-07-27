package engine

import "github.com/mmycin/memoradb/services"

func DeleteMemoryStore() {
	services.DropStore("MEMORY")
}