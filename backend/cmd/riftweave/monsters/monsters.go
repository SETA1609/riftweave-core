// Package monsters is a GM's own monster list (BE_S20_03, docs/backend/files.md#the-monster-list):
// each monster a written row, one file per key in one directory, checked by the core before it is
// saved. A monster file (kind monster) exports and imports like a character. It holds no game
// rule: composing, checking, and the stat block are the core's (core.CustomMonster).
package monsters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/files"
	"github.com/SETA1609/riftweave-core/backend/core"
)

// The suffix of a saved monster's file, and the label a new monster starts with when none is given.
const (
	fileSuffix         = ".json"
	newDescription     = "A GM's own monster."
	labelField         = "label"
	roleField          = "role"
	levelField         = "level"
	creatureTypePrefix = "core:creature_type/"
	monsterPrefix      = "core:monster/"
	commandCatalog     = "catalog"
	catalogGet         = "get"
	catalogMonsters    = "monsters"
)

// keyPattern is a monster key: lowercase snake case, so it is also a safe file name.
var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Library is the GM's monsters on one device.
type Library struct {
	Directory    string // os.UserConfigDir()/riftweave/monsters in the CLI
	Core         *core.Core
	Checker      files.Checker
	RulesVersion string
	Modules      []files.Module // the modules enabled here, at their manifests' versions
}

// Checked is a saved monster: the row as written, composed, and its stat block.
type Checked struct {
	Monster  json.RawMessage `json:"monster"`
	Composed map[string]any  `json:"composed"`
	Sheet    map[string]any  `json:"sheet"`
}

// Entry is one row of the list.
type Entry struct {
	Key     string `json:"key"`
	Label   string `json:"label,omitempty"`
	Level   int64  `json:"level,omitempty"`
	Role    string `json:"role,omitempty"`
	Problem string `json:"problem,omitempty"`
}

// ProblemsError is a monster the rules refuse, with every problem.
type ProblemsError struct {
	Key      string
	Problems []string
}

func (refused *ProblemsError) Error() string {
	return fmt.Sprintf("monster %q has problems: %s", refused.Key, strings.Join(refused.Problems, "; "))
}

// ErrNotSaved is a key the list does not hold.
var ErrNotSaved = errors.New("no saved monster has this key")

func (library Library) path(key string) (string, error) {
	if !keyPattern.MatchString(key) {
		return "", fmt.Errorf("monster key %q is not lowercase snake case", key)
	}
	return filepath.Join(library.Directory, key+fileSuffix), nil
}

// Check composes a written row and gives its stat block, or its problems as a ProblemsError.
func (library Library) Check(written json.RawMessage) (Checked, error) {
	var head struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(written, &head); err != nil {
		return Checked{}, &ProblemsError{Problems: []string{"the row is not a JSON object"}}
	}
	if _, err := library.path(head.Key); err != nil {
		return Checked{}, &ProblemsError{Key: head.Key, Problems: []string{err.Error()}}
	}
	checked, err := library.Core.CustomMonster(written)
	if err != nil {
		return Checked{}, err
	}
	if len(checked.Problems) > 0 {
		return Checked{}, &ProblemsError{Key: head.Key, Problems: checked.Problems}
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, written); err != nil {
		return Checked{}, err
	}
	return Checked{Monster: compact.Bytes(), Composed: checked.Composed, Sheet: checked.Sheet}, nil
}

// New starts a monster from a creature type or a core monster and saves it. A key already saved
// is refused.
func (library Library) New(key, from string) (Checked, error) {
	path, err := library.path(key)
	if err != nil {
		return Checked{}, err
	}
	if _, err := os.Stat(path); err == nil {
		return Checked{}, fmt.Errorf("monster %q is already saved", key)
	}
	if !strings.HasPrefix(from, creatureTypePrefix) && !strings.HasPrefix(from, monsterPrefix) {
		return Checked{}, fmt.Errorf("a monster starts from a core:creature_type or a core:monster, not %q", from)
	}
	var words []string = strings.Split(key, "_")
	for index, word := range words {
		words[index] = strings.ToUpper(word[:1]) + word[1:]
	}
	type overrides struct {
		Label       string `json:"label"`
		Description string `json:"description,omitempty"`
		Level       *int64 `json:"level,omitempty"`
	}
	var start overrides = overrides{Label: strings.Join(words, " ")}
	if strings.HasPrefix(from, creatureTypePrefix) {
		start.Description = newDescription
	} else {
		// A monster derived from a core monster states its level; it starts at the core one's.
		if start.Level, err = library.coreLevel(from); err != nil {
			return Checked{}, err
		}
	}
	row, err := json.Marshal(struct {
		Key       string    `json:"key"`
		Base      string    `json:"base"`
		Overrides overrides `json:"overrides"`
	}{key, from, start})
	if err != nil {
		return Checked{}, err
	}
	return library.Save(row)
}

// coreLevel is a core monster's level, as the catalog gives it.
func (library Library) coreLevel(ref string) (*int64, error) {
	input, err := json.Marshal(struct {
		Operation  string `json:"operation"`
		Collection string `json:"collection"`
		Ref        string `json:"ref"`
	}{catalogGet, catalogMonsters, ref})
	if err != nil {
		return nil, err
	}
	output, err := library.Core.Run(commandCatalog, input)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", ref, err)
	}
	var found struct {
		Row struct {
			Row struct {
				Level *int64 `json:"level"`
			} `json:"row"`
		} `json:"row"`
	}
	if err := json.Unmarshal(output, &found); err != nil {
		return nil, err
	}
	return found.Row.Row.Level, nil
}

// Save checks a written row and keeps it under its key, replacing the one saved; a row the rules
// refuse is not saved.
func (library Library) Save(written json.RawMessage) (Checked, error) {
	checked, err := library.Check(written)
	if err != nil {
		return Checked{}, err
	}
	var head struct {
		Key string `json:"key"`
	}
	_ = json.Unmarshal(checked.Monster, &head)
	path, _ := library.path(head.Key)
	if err := os.MkdirAll(library.Directory, 0o700); err != nil {
		return Checked{}, err
	}
	if err := os.WriteFile(path, append(append([]byte{}, checked.Monster...), '\n'), 0o600); err != nil {
		return Checked{}, err
	}
	return checked, nil
}

// Get is a saved monster's row as written.
func (library Library) Get(key string) (json.RawMessage, error) {
	path, err := library.path(key)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNotSaved, key)
	}
	return bytes.TrimSpace(content), err
}

// Show is a saved monster checked again, with its stat block.
func (library Library) Show(key string) (Checked, error) {
	written, err := library.Get(key)
	if err != nil {
		return Checked{}, err
	}
	return library.Check(written)
}

// List is every saved monster by key; one that no longer checks is listed with its problem.
func (library Library) List() ([]Entry, error) {
	found, err := os.ReadDir(library.Directory)
	if errors.Is(err, os.ErrNotExist) {
		return []Entry{}, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []Entry = []Entry{}
	for _, item := range found {
		key, isMonster := strings.CutSuffix(item.Name(), fileSuffix)
		if item.IsDir() || !isMonster || !keyPattern.MatchString(key) {
			continue
		}
		checked, err := library.Show(key)
		if err != nil {
			entries = append(entries, Entry{Key: key, Problem: err.Error()})
			continue
		}
		var entry Entry = Entry{Key: key}
		entry.Label, _ = checked.Composed[labelField].(string)
		entry.Role, _ = checked.Composed[roleField].(string)
		if level, ok := checked.Composed[levelField].(float64); ok {
			entry.Level = int64(level)
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Key < entries[j].Key })
	return entries, nil
}

// Export is a saved monster as a monster file (docs/backend/files.md).
func (library Library) Export(key string) ([]byte, error) {
	written, err := library.Get(key)
	if err != nil {
		return nil, err
	}
	return files.Wrap(files.KindMonster, written, library.RulesVersion, library.Modules, library.Checker)
}

// Import reads a monster file and saves its monster, replacing one with its key. A file that
// names a module this device does not load is refused, so no row is lost silently.
func (library Library) Import(content []byte) (Checked, error) {
	read, err := files.Open(content, library.RulesVersion, library.Modules, library.Checker)
	if err != nil {
		return Checked{}, err
	}
	if read.Kind != files.KindMonster {
		return Checked{}, fmt.Errorf("a %s file is not a monster file", read.Kind)
	}
	if len(read.Missing) > 0 {
		return Checked{}, errors.New(files.Alert(read.Missing))
	}
	return library.Save(read.Data)
}

// Tools is the list as the MCP monster tools read it: each method returns the tool's JSON.
type Tools struct{ Library Library }

func (tools Tools) New(key, from string) (json.RawMessage, error) {
	return encoded(tools.Library.New(key, from))
}

func (tools Tools) Save(written json.RawMessage) (json.RawMessage, error) {
	return encoded(tools.Library.Save(written))
}

func (tools Tools) List() (json.RawMessage, error) {
	entries, err := tools.Library.List()
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string]any{"monsters": entries})
}

func (tools Tools) Export(key string) (json.RawMessage, error) {
	return tools.Library.Export(key)
}

func (tools Tools) Import(file json.RawMessage) (json.RawMessage, error) {
	return encoded(tools.Library.Import(file))
}

func encoded(checked Checked, err error) (json.RawMessage, error) {
	if err != nil {
		return nil, err
	}
	return json.Marshal(checked)
}
