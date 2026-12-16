package data

import (
	"encoding/json"
	"io/fs"
	"slices"
)

type fsFile struct {
	name  string
	files fs.FS
}

func systems(modules []fsFile) []fs.FS {
	var result []fs.FS
	for _, module := range modules {
		result = append(result, module.files)
	}
	return result
}

func keysOfRows(rows map[string][]json.RawMessage) []string {
	var keys []string
	for key := range rows {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
