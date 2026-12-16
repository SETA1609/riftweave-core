// Package datatest builds ruleset copies for tests: the data as it is, and the data with its
// monsters split over two files (BE_S02_11, GD_S02_10). It imports no ruleset package.
package datatest

import (
	"encoding/json"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// The files a split writes, and the base prefix that sends a monster to the first of them.
const (
	derivedFile   = "monsters/derived.json"
	plainFile     = "monsters/plain.json"
	coreFile      = "monsters/core.json"
	monsterBase   = "core:monster/"
	monsterSchema = "../../schemas/monster.schema.json"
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

// SplitMonsters is the copy with monsters/core.json gone and its rows in two files: every monster
// whose base is another monster in monsters/derived.json, the rest in monsters/plain.json, so a base
// is always in the other file. The rows keep their order inside each file.
func SplitMonsters(t *testing.T) fstest.MapFS {
	t.Helper()
	var files fstest.MapFS = Ruleset(t)
	var wrapper struct {
		Monsters []json.RawMessage `json:"monsters"`
	}
	if err := json.Unmarshal(files[coreFile].Data, &wrapper); err != nil {
		t.Fatal(err)
	}
	var derived, plain []json.RawMessage
	for _, raw := range wrapper.Monsters {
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
	delete(files, coreFile)
	for name, rows := range map[string][]json.RawMessage{derivedFile: derived, plainFile: plain} {
		content, err := json.Marshal(map[string]any{"$schema": monsterSchema, "monsters": rows})
		if err != nil {
			t.Fatal(err)
		}
		files[name] = &fstest.MapFile{Data: content}
	}
	return files
}
