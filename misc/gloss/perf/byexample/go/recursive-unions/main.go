package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// JSON is one of: nil, bool, float64, string, []JSON, map[string]JSON.
type JSON any

func encode(j JSON) string {
	switch j := j.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(j)
	case float64:
		return strconv.FormatFloat(j, 'g', -1, 64)
	case string:
		return strconv.Quote(j)
	case []JSON:
		parts := make([]string, 0, len(j))
		for _, e := range j {
			parts = append(parts, encode(e))
		}
		return "[" + strings.Join(parts, ",") + "]"
	case map[string]JSON:
		return object(j)
	}
	panic("unreachable")
}

func object(m map[string]JSON) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fields := make([]string, 0, len(keys))
	for _, k := range keys {
		fields = append(fields, strconv.Quote(k)+":"+encode(m[k]))
	}
	return "{" + strings.Join(fields, ",") + "}"
}

func main() {
	doc := JSON(map[string]JSON{
		"name":  "gloss",
		"fast":  true,
		"tags":  []JSON{"go", "fork", 1.0},
		"extra": nil,
	})
	fmt.Println(encode(doc))
}
