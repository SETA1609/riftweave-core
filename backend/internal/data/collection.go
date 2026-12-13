package data

import (
	"encoding/json"
	"errors"
	"io/fs"
)

// A collection in many files (BE_S02_09, docs/core/data-model.md#a-collection-in-many-files): the Go
// side of ruleset/scripts/collection.py, held to the same cases (ruleset/tests/fixtures/collections).

// identityKey is the field that names a row.
const identityKey = "key"

// CollectionFile is one file of a collection: its name as the errors say it, and its bytes.
type CollectionFile struct {
	Name    string
	Content []byte
}

// MergeCollection returns the rows of the array `array` across files, in the order given, as raw JSON.
// identity names the field that keys a row; a key in `replaces` may be repeated, the later row taking
// the earlier row's place. The errors are the ones of collection.py, word for word.
func MergeCollection(files []CollectionFile, array, identity string, replaces map[string]bool) ([]json.RawMessage, error) {
	return nil, errors.New("not implemented")
}

// collectionFiles lists the *.json files directly in directory, in file-name order, leaving out
// names that start with a dot and subdirectories.
func collectionFiles(fileSystem fs.FS, directory string) ([]string, error) {
	return nil, errors.New("not implemented")
}
