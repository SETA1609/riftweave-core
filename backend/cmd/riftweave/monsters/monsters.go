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
	"slices"
	"sort"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/files"
	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/internal/monster"
)

// The template slots, and where a field of a checked monster came from (BE_S20_12).
const (
	SlotElement      = "element"
	SlotNature       = "nature"
	SourceOverridden = monster.SourceOverridden
	SourceTemplated  = monster.SourceTemplated
	SourceInherited  = monster.SourceInherited
)

// The suffix of a saved monster's file, and the label a new monster starts with when none is given.
const (
	fileSuffix         = ".json"
	newDescription     = "A GM's own monster."
	labelField         = "label"
	descriptionField   = "description"
	roleField          = "role"
	levelField         = "level"
	creatureTypePrefix = "core:creature_type/"
	monsterPrefix      = "core:monster/"
	customPrefix       = monster.CustomPrefix
	templateRefPrefix  = "core:template/"
	templateSeparator  = "="
	probeKey           = "options_probe"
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
	Monster  json.RawMessage   `json:"monster"`
	Composed map[string]any    `json:"composed"`
	Sources  map[string]string `json:"sources"`
	Sheet    map[string]any    `json:"sheet"`
}

// Start is a new monster: a key, what it is built on (a creature type, a core monster, or a saved
// custom one as custom:monster/<key>), the templates it takes as slot=key (one per slot), and the
// overrides it states, each field with its JSON value.
type Start struct {
	Key       string
	From      string
	Templates []string
	Overrides map[string]json.RawMessage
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
	bases, err := library.bases()
	if err != nil {
		return Checked{}, err
	}
	checked, err := library.Core.CustomMonster(written, bases)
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
	return Checked{Monster: compact.Bytes(), Composed: checked.Composed, Sources: checked.Sources, Sheet: checked.Sheet}, nil
}

// New starts a monster from a creature type or a core monster and saves it. A key already saved
// is refused.
func (library Library) New(key, from string) (Checked, error) {
	return library.NewWith(Start{Key: key, From: from})
}

// NewWith starts a monster as the start says, checks it, and saves it; a refused one is not saved.
func (library Library) NewWith(start Start) (Checked, error) {
	path, err := library.path(start.Key)
	if err != nil {
		return Checked{}, err
	}
	if _, err := os.Stat(path); err == nil {
		return Checked{}, fmt.Errorf("monster %q is already saved", start.Key)
	}
	overrides, err := library.startOverrides(start.Key, start.From)
	if err != nil {
		return Checked{}, err
	}
	for field, value := range start.Overrides {
		overrides[field] = value
	}
	var row struct {
		Key       string         `json:"key"`
		Base      string         `json:"base"`
		Templates []string       `json:"templates,omitempty"`
		Overrides map[string]any `json:"overrides"`
	} = struct {
		Key       string         `json:"key"`
		Base      string         `json:"base"`
		Templates []string       `json:"templates,omitempty"`
		Overrides map[string]any `json:"overrides"`
	}{Key: start.Key, Base: start.From, Overrides: overrides}
	if len(start.Templates) > 0 {
		options, err := library.Options(start.From)
		if err != nil {
			return Checked{}, err
		}
		if row.Templates, err = templateKeys(start.Templates, options); err != nil {
			return Checked{}, err
		}
	}
	encoded, err := json.Marshal(row)
	if err != nil {
		return Checked{}, err
	}
	return library.Save(encoded)
}

// startOverrides are the overrides a new monster starts with: a label from its key, and a level
// where it is derived from another monster (a derived monster states its level), or a description
// where it starts from a creature type.
func (library Library) startOverrides(key, from string) (map[string]any, error) {
	var words []string = strings.Split(key, "_")
	for index, word := range words {
		words[index] = strings.ToUpper(word[:1]) + word[1:]
	}
	var start map[string]any = map[string]any{labelField: strings.Join(words, " ")}
	var err error
	var level *int64
	switch {
	case strings.HasPrefix(from, creatureTypePrefix):
		start[descriptionField] = newDescription
	case strings.HasPrefix(from, monsterPrefix):
		level, err = library.coreLevel(from)
	case strings.HasPrefix(from, customPrefix):
		level, err = library.customLevel(strings.TrimPrefix(from, customPrefix))
	default:
		return nil, fmt.Errorf("a monster starts from a core:creature_type, a core:monster, or a saved custom:monster, not %q", from)
	}
	if err != nil {
		return nil, err
	}
	if level != nil {
		start[levelField] = *level
	}
	return start, nil
}

// customLevel is a saved custom monster's level, composed.
func (library Library) customLevel(key string) (*int64, error) {
	checked, err := library.Show(key)
	if err != nil {
		return nil, fmt.Errorf("%s%s: %v", customPrefix, key, err)
	}
	if level, ok := checked.Composed[levelField].(float64); ok {
		var stated int64 = int64(level)
		return &stated, nil
	}
	return nil, nil
}

// templateKeys read the choices as slot=key (a core:template/<key> ref is read as the key it
// names), each a template that fits its slot, one per slot, as the base leaves them.
func templateKeys(chosen []string, options core.MonsterOptions) ([]string, error) {
	var keys []string
	var slots = map[string]bool{}
	for _, choice := range chosen {
		slot, key, found := strings.Cut(choice, templateSeparator)
		if !found {
			slot, key = "", strings.TrimPrefix(choice, templateRefPrefix)
			if key == choice {
				return nil, fmt.Errorf("a template is chosen as slot=key or core:template/<key>, not %q", choice)
			}
		}
		var fits string
		for offered, templates := range options.Slots {
			if slot != "" && offered != slot {
				continue
			}
			if slices.ContainsFunc(templates, func(template monster.Template) bool { return template.Key == key }) {
				fits = offered
			}
		}
		if fits == "" {
			if taken, filled := options.Filled[slot]; filled {
				return nil, fmt.Errorf("the base already fills the %s slot with %s", slot, taken)
			}
			return nil, fmt.Errorf("%s is no template that fits %s", key, cmpOr(slot, "any open slot"))
		}
		if slots[fits] {
			return nil, fmt.Errorf("two templates are both in the %s slot", fits)
		}
		slots[fits] = true
		keys = append(keys, key)
	}
	return keys, nil
}

func cmpOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// Options are the choices a new monster has on a base: the slots still open with the templates
// that fit, the slots the base fills, and the fields an override may change.
func (library Library) Options(from string) (core.MonsterOptions, error) {
	overrides, err := library.startOverrides(probeKey, from)
	if err != nil {
		return core.MonsterOptions{}, err
	}
	probe, err := json.Marshal(map[string]any{"key": probeKey, "base": from, "overrides": overrides})
	if err != nil {
		return core.MonsterOptions{}, err
	}
	bases, err := library.bases()
	if err != nil {
		return core.MonsterOptions{}, err
	}
	options, err := library.Core.MonsterOptions(probe, bases)
	if err != nil {
		var refused interface{ Error() string } = err
		return core.MonsterOptions{}, fmt.Errorf("%s: %v", from, refused)
	}
	return options, nil
}

// bases are the saved monsters by key, as the rows a custom base is found in.
func (library Library) bases() (map[string]json.RawMessage, error) {
	found, err := os.ReadDir(library.Directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rows map[string]json.RawMessage = map[string]json.RawMessage{}
	for _, item := range found {
		key, isMonster := strings.CutSuffix(item.Name(), fileSuffix)
		if item.IsDir() || !isMonster || !keyPattern.MatchString(key) {
			continue
		}
		if written, err := library.Get(key); err == nil {
			rows[key] = written
		}
	}
	return rows, nil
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

func (tools Tools) New(key, from string, templates []string, overrides map[string]json.RawMessage) (json.RawMessage, error) {
	return encoded(tools.Library.NewWith(Start{Key: key, From: from, Templates: templates, Overrides: overrides}))
}

func (tools Tools) Options(from string) (json.RawMessage, error) {
	options, err := tools.Library.Options(from)
	if err != nil {
		return nil, err
	}
	return json.Marshal(options)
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
