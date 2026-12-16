// Package datatest builds ruleset copies for tests: the data as it is, and the data with its
// monsters split over two files (BE_S02_11, GD_S02_10). It imports no ruleset package.
package datatest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// The files a split writes, and the base prefix that sends a monster to the first of them.
const (
	derivedFile       = "monsters/derived.json"
	plainFile         = "monsters/plain.json"
	monstersDirectory = "monsters"
	monsterBase       = "core:monster/"
	monsterSchema     = "../../schemas/monster.schema.json"
)

// Ruleset is a copy of ruleset/data, the path ../../../ruleset/data from a test in backend/internal/<package>.
func Ruleset(t *testing.T) fstest.MapFS {
	t.Helper()
	var files fstest.MapFS = fstest.MapFS{}
	var root fs.FS = os.DirFS("../../../ruleset/data")
	err := fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(root, name)
		files[name] = &fstest.MapFile{Data: content}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// SplitMonsters is the copy with the family files of monsters/ gone and its rows in two files: every monster
// whose base is another monster in monsters/derived.json, the rest in monsters/plain.json, so a base
// is always in the other file. The rows keep their order inside each file.
func SplitMonsters(t *testing.T) fstest.MapFS {
	t.Helper()
	var files fstest.MapFS = Ruleset(t)
	var rows []json.RawMessage = familyRows(t, files)
	var derived, plain []json.RawMessage
	for _, raw := range rows {
		var row struct {
			Base string `json:"base"`
		}
		if err := json.Unmarshal(raw, &row); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(row.Base, monsterBase) {
			derived = append(derived, raw)
		} else {
			plain = append(plain, raw)
		}
	}
	for _, name := range familyFiles(files) {
		delete(files, name)
	}
	for name, rows := range map[string][]json.RawMessage{derivedFile: derived, plainFile: plain} {
		content, err := json.Marshal(map[string]any{"$schema": monsterSchema, "monsters": rows})
		if err != nil {
			t.Fatal(err)
		}
		files[name] = &fstest.MapFile{Data: content}
	}
	return files
}

// familyFiles lists the files of monsters/ that hold the monsters array (not templates or bases).
func familyFiles(files fstest.MapFS) []string {
	var names []string
	for name, file := range files {
		if path.Dir(name) != monstersDirectory || !strings.HasSuffix(name, ".json") {
			continue
		}
		var wrapper struct {
			Monsters []json.RawMessage `json:"monsters"`
		}
		if json.Unmarshal(file.Data, &wrapper) == nil && wrapper.Monsters != nil {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// familyRows is every monster row of the family files, in file-name order.
func familyRows(t *testing.T, files fstest.MapFS) []json.RawMessage {
	t.Helper()
	var rows []json.RawMessage
	for _, name := range familyFiles(files) {
		var wrapper struct {
			Monsters []json.RawMessage `json:"monsters"`
		}
		if err := json.Unmarshal(files[name].Data, &wrapper); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, wrapper.Monsters...)
	}
	return rows
}
