package table

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/tidwall/pretty"
)

// IsJSONObjectOrArray reports whether data is a valid JSON object or array.
func IsJSONObjectOrArray(data string) bool {
	if data == "" {
		return false
	}
	var js any
	if err := json.Unmarshal([]byte(data), &js); err != nil {
		return false
	}
	switch js.(type) {
	case map[string]any, []any:
		return true
	default:
		return false
	}
}

// FormatPrettyJSON returns colorized, indented JSON if valid, or the raw string otherwise.
func FormatPrettyJSON(data string) string {
	if !IsJSONObjectOrArray(data) {
		return data
	}
	formatted := pretty.PrettyOptions([]byte(data), &pretty.Options{Indent: "  "})
	return string(pretty.Color(formatted, nil))
}

// RenderJSONTable renders a JSON string as a formatted table to w.
func RenderJSONTable(w io.Writer, data string) error {
	headers, rows, err := JSONToTable(data)
	if err != nil {
		return err
	}
	RenderTable(w, headers, rows, false)
	return nil
}

// JSONToTable converts a JSON object or array into table headers and rows.
func JSONToTable(jsonStr string) ([]string, [][]string, error) {
	var data any
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, nil, fmt.Errorf("invalid JSON: %w", err)
	}

	switch v := data.(type) {
	case []any:
		return handleArray(v)
	case map[string]any:
		return handleObject(v)
	default:
		return []string{"key", "value"}, [][]string{{"data", formatValue(v)}}, nil
	}
}

func handleArray(arr []any) ([]string, [][]string, error) {
	if len(arr) == 0 {
		return []string{"index", "value"}, [][]string{}, nil
	}
	if areMostlyObjects(arr) {
		return handleObjectArray(arr)
	}
	headers := []string{"index", "value"}
	rows := make([][]string, 0, len(arr))
	for i, item := range arr {
		rows = append(rows, []string{fmt.Sprintf("%d", i), formatValue(item)})
	}
	return headers, rows, nil
}

func handleObject(obj map[string]any) ([]string, [][]string, error) {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	rows := make([][]string, 0, len(keys))
	for _, k := range keys {
		rows = append(rows, []string{k, formatValue(obj[k])})
	}
	return []string{"key", "value"}, rows, nil
}

func handleObjectArray(arr []any) ([]string, [][]string, error) {
	keySet := make(map[string]bool)
	for _, item := range arr {
		if obj, ok := item.(map[string]any); ok {
			for k := range obj {
				keySet[k] = true
			}
		}
	}

	headers := make([]string, 0, len(keySet))
	for k := range keySet {
		headers = append(headers, k)
	}
	sort.Strings(headers)

	rows := make([][]string, 0, len(arr))
	for _, item := range arr {
		if obj, ok := item.(map[string]any); ok {
			row := make([]string, len(headers))
			for i, h := range headers {
				if val, exists := obj[h]; exists {
					row[i] = formatValue(val)
				}
			}
			rows = append(rows, row)
		} else {
			row := make([]string, len(headers))
			if len(headers) > 0 {
				row[0] = formatValue(item)
			}
			rows = append(rows, row)
		}
	}
	return headers, rows, nil
}

func formatValue(v any) string {
	switch val := v.(type) {
	case map[string]any, []any:
		if b, err := json.Marshal(val); err == nil {
			return string(b)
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

func areMostlyObjects(arr []any) bool {
	objCount := 0
	for _, item := range arr {
		if _, ok := item.(map[string]any); ok {
			objCount++
		}
	}
	return objCount > len(arr)/2
}
