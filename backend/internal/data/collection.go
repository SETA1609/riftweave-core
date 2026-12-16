package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"reflect"
	"strings"
)

// A collection in many files (BE_S02_09, docs/core/data-model.md#a-collection-in-many-files): the Go
// side of ruleset/scripts/collection.py, held to the same cases (ruleset/tests/fixtures/collections).

// The words the collection code compares or names: the identity field of a row, the schema field of
// a file, the suffix of a collection file, and the dot that hides a file.
const (
	identityKey  = "key"
	schemaKey    = "$schema"
	jsonSuffix   = ".json"
	hiddenPrefix = "."
)

// CollectionFile is one file of a collection: its name as the errors say it, and its bytes.
type CollectionFile struct {
	Name    string
	Content []byte
}

// MergeCollection returns the rows of the array `array` across files, in the order given, as raw JSON.
// identity names the field that keys a row; a key in `replaces` may be repeated, the later row taking
// the earlier row's place. The errors are the ones of collection.py, word for word.
func MergeCollection(files []CollectionFile, array, identity string, replaces map[string]bool) ([]json.RawMessage, error) {
	var rows []json.RawMessage
	var owners = map[string]string{}
	var positions = map[string]int{}
	var firstSchemaFile string
	var firstSchema any
	for _, file := range files {
		wrapper, err := topLevelObject(file.Content)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file.Name, err)
		}
		fileRows, ok := wrapper[array]
		if !ok {
			return nil, fmt.Errorf("%s: has no %s array", file.Name, array)
		}
		var rowList []json.RawMessage
		if err := json.Unmarshal(fileRows, &rowList); err != nil || rowList == nil {
			return nil, fmt.Errorf("%s: %s is not an array", file.Name, array)
		}
		if rawSchema, ok := wrapper[schemaKey]; ok {
			var schema any
			if err := json.Unmarshal(rawSchema, &schema); err != nil {
				return nil, fmt.Errorf("%s: %w", file.Name, err)
			}
			if firstSchemaFile == "" {
				firstSchemaFile, firstSchema = file.Name, schema
			} else if !reflect.DeepEqual(schema, firstSchema) {
				return nil, fmt.Errorf("%s: %s differs from %s", file.Name, schemaKey, firstSchemaFile)
			}
		}
		for _, raw := range rowList {
			key, err := rowKey(raw, identity)
			if err != nil {
				return nil, fmt.Errorf("%s: a row of %s has no %s", file.Name, array, identity)
			}
			owner, seen := owners[key]
			if !seen {
				owners[key], positions[key] = file.Name, len(rows)
				rows = append(rows, raw)
				continue
			}
			if owner == file.Name {
				return nil, fmt.Errorf("%s: key %s is twice in %s", array, key, file.Name)
			}
			if !replaces[key] {
				return nil, fmt.Errorf("%s: key %s is in both %s and %s", array, key, owner, file.Name)
			}
			rows[positions[key]] = raw
			owners[key] = file.Name
		}
	}
	return rows, nil
}

// topLevelObject decodes the top-level keys of a file's JSON object, with their raw values. Valid JSON
// that is not an object has no keys (nil); invalid JSON is an error.
func topLevelObject(content []byte) (map[string]json.RawMessage, error) {
	var value any
	if err := json.Unmarshal(content, &value); err != nil {
		return nil, err
	}
	if _, isObject := value.(map[string]any); !isObject {
		return nil, nil
	}
	var wrapper map[string]json.RawMessage
	err := json.Unmarshal(content, &wrapper)
	return wrapper, err
}

// rowKey reads the identity field of a row, a JSON string. A row that is not an object, lacks the
// field, or holds a non-string there is an error.
func rowKey(raw json.RawMessage, identity string) (string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return "", err
	}
	value, ok := fields[identity]
	if !ok {
		return "", fmt.Errorf("no %s", identity)
	}
	var key string
	err := json.Unmarshal(value, &key)
	return key, err
}

// collectionFiles lists the *.json files directly in directory, in file-name order, leaving out
// names that start with a dot and subdirectories. A directory that does not exist has no files.
func collectionFiles(fileSystem fs.FS, directory string) ([]string, error) {
	entries, err := fs.ReadDir(fileSystem, directory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasPrefix(name, hiddenPrefix) || !strings.HasSuffix(name, jsonSuffix) {
			continue
		}
		names = append(names, path.Join(directory, name))
	}
	return names, nil
}

// CollectionRows is the merged rows of a collection, as raw JSON: for a collection named like its
// directory (monsters/core.json with monsters) every file of that directory that holds the array, in
// file-name order; for any other, the one file named (BE_S02_11, docs/backend/files.md).
func CollectionRows(fileSystem fs.FS, file, array string) ([]json.RawMessage, error) {
	directory := path.Dir(file)
	if path.Base(directory) != array {
		return FileRows(fileSystem, file, array)
	}
	names, err := collectionFiles(fileSystem, directory)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var files []CollectionFile
	for _, name := range names {
		content, err := fs.ReadFile(fileSystem, name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		wrapper, err := topLevelObject(content)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if _, holds := wrapper[array]; holds {
			files = append(files, CollectionFile{Name: name, Content: content})
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: no file of %s in %s", file, array, directory)
	}
	return MergeCollection(files, array, identityKey, nil)
}

// FileRows is the raw rows of the array in the one file named, with no merge: a file that does not
// hold the array has no rows. Files that hold several collections (the equipment files) read this way.
func FileRows(fileSystem fs.FS, file, array string) ([]json.RawMessage, error) {
	content, err := fs.ReadFile(fileSystem, file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	wrapper, err := topLevelObject(content)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	raw, holds := wrapper[array]
	if !holds {
		return nil, nil
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return rows, nil
}
