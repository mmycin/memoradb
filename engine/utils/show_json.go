package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/mmycin/memoradb/engine/table"
	"github.com/tidwall/pretty"
)

func ShowJson(data string) {
	indent := "  "
	if !IsValidJson(data) {
		return
	}
	dataByte := []byte(data)

	prettyJson := pretty.Color(pretty.PrettyOptions(dataByte, &pretty.Options{Indent: indent}), nil)
	fmt.Println(string(prettyJson))
}

func ShowJsonAsTable(data string) {
	headers, rows, err := JSONToTable(data)
	if err != nil {
		fmt.Printf("Error converting JSON to table: %v\n", err)
		return
	}

	table.RenderTable(os.Stdout, headers, rows, "", false)
}

func IsValidJson(data string) bool {
	if data == "" {
		return false
	}

	var js any
	err := json.Unmarshal([]byte(data), &js)
	if err != nil {
		return false
	}

	// Reject raw JSON values like numbers, strings, booleans, or null
	switch js.(type) {
	case map[string]any, []any:
		return true
	default:
		return false
	}
}

func JSONToTable(jsonStr string) ([]string, [][]string, error) {
	var data interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, nil, fmt.Errorf("invalid JSON: %v", err)
	}

	switch v := data.(type) {
	case []interface{}:
		return handleArray(v)
	case map[string]interface{}:
		return handleObject(v)
	default:
		// Single value - convert to key-value pair
		return []string{"key", "value"}, [][]string{{"data", formatValue(v)}}, nil
	}
}

func handleArray(arr []interface{}) ([]string, [][]string, error) {
	if len(arr) == 0 {
		return []string{}, [][]string{}, nil
	}

	// Check if all elements are objects with similar structure
	if areAllObjects(arr) {
		return handleObjectArray(arr)
	}

	// Handle array of primitives or mixed types
	headers := []string{"index", "value"}
	var rows [][]string
	for i, item := range arr {
		rows = append(rows, []string{fmt.Sprintf("%d", i), formatValue(item)})
	}
	return headers, rows, nil
}

func handleObject(obj map[string]interface{}) ([]string, [][]string, error) {
	// Single object - convert to key-value pairs
	var keys []string
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys) // Consistent ordering

	headers := []string{"key", "value"}
	var rows [][]string
	for _, k := range keys {
		rows = append(rows, []string{k, formatValue(obj[k])})
	}
	return headers, rows, nil
}

func handleObjectArray(arr []interface{}) ([]string, [][]string, error) {
	// Collect all unique keys from all objects
	keySet := make(map[string]bool)
	for _, item := range arr {
		if obj, ok := item.(map[string]interface{}); ok {
			for k := range obj {
				keySet[k] = true
			}
		}
	}

	// Convert to sorted slice for consistent ordering
	var headers []string
	for k := range keySet {
		headers = append(headers, k)
	}
	sort.Strings(headers)

	// Build rows
	var rows [][]string
	for _, item := range arr {
		var row []string
		if obj, ok := item.(map[string]interface{}); ok {
			for _, header := range headers {
				if val, exists := obj[header]; exists {
					row = append(row, formatValue(val))
				} else {
					row = append(row, "")
				}
			}
		} else {
			// Non-object in array of mostly objects
			row = make([]string, len(headers))
			if len(headers) > 0 {
				row[0] = formatValue(item)
			}
		}
		rows = append(rows, row)
	}

	return headers, rows, nil
}

func formatValue(v interface{}) string {
	switch val := v.(type) {
	case map[string]interface{}:
		// Convert object to JSON string for better readability
		if bytes, err := json.Marshal(val); err == nil {
			return string(bytes)
		}
		return fmt.Sprintf("%v", val)
	case []interface{}:
		// Convert array to JSON string for better readability  
		if bytes, err := json.Marshal(val); err == nil {
			return string(bytes)
		}
		return fmt.Sprintf("%v", val)
	case string:
		return val
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", val)
	}
}

func areAllObjects(arr []interface{}) bool {
	objCount := 0
	for _, item := range arr {
		if _, ok := item.(map[string]interface{}); ok {
			objCount++
		}
	}
	// Consider it an object array if majority are objects
	return objCount > len(arr)/2
}
