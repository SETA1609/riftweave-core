package registry

import (
	"encoding/json"
	"fmt"
	"github.com/SETA1609/riftweave-core/backend/internal/adapter"
	"io/fs"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/contract"
)

// notCommands are the contract's files that are not commands.
var notCommands = map[string]bool{
	"command.schema.json":  true,
	"plan.schema.json":     true,
	"common.json":          true,
	"settings.schema.json": true,
	"file.json":            true,
	"menu.json":            true,
}

const (
	contractSuffix = ".json"
	defsPrefix     = "#/$defs/"
	sharedPrefix   = adapter.RulesetPrefix
)

// contractFile is the part of a contract file the registry reads.
type contractFile struct {
	Summary       string         `json:"summary"`
	Doc           string         `json:"doc"`
	Documentation string         `json:"documentation"`
	InputSchema   map[string]any `json:"input_schema"`
	Definitions   map[string]any `json:"definitions"`
}

// Build is the contract's commands as entries, each with a standalone input schema. shared is
// ruleset/schemas/schema.json; nil leaves the schemas out.
func Build(shared []byte) ([]Entry, error) {
	pool, err := DefinitionPool(shared)
	if err != nil {
		return nil, err
	}
	files, err := fs.ReadDir(contract.Files, ".")
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, file := range files {
		name, isCommand := strings.CutSuffix(file.Name(), contractSuffix)
		if !isCommand || notCommands[file.Name()] {
			continue
		}
		content, err := fs.ReadFile(contract.Files, file.Name())
		if err != nil {
			return nil, err
		}
		var parsed contractFile
		if err := json.Unmarshal(content, &parsed); err != nil {
			return nil, fmt.Errorf("contract for %s: %w", name, err)
		}
		if parsed.InputSchema == nil {
			continue
		}
		entry, err := entryOf(name, parsed, pool)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	slices.SortFunc(entries, func(a, b Entry) int { return strings.Compare(a.Name, b.Name) })
	return entries, nil
}

// ReadEntry is one contract command, from its file's content, with its input schema standalone
// under pool (DefinitionPool). A nil pool leaves the schema out.
func ReadEntry(name string, content []byte, pool map[string]any) (Entry, error) {
	var parsed contractFile
	if err := json.Unmarshal(content, &parsed); err != nil {
		return Entry{}, err
	}
	return entryOf(name, parsed, pool)
}

// entryOf makes a command's entry: its input schema, and each definition the file holds, under the
// command's name.
func entryOf(name string, parsed contractFile, pool map[string]any) (Entry, error) {
	var schema map[string]any
	if pool != nil {
		own := map[string]any{}
		for key, definition := range parsed.Definitions {
			own[name+"_"+key] = Rewrite(definition, name+"_")
		}
		standalone, err := Standalone(Rewrite(parsed.InputSchema, name+"_").(map[string]any), pool, own)
		if err != nil {
			return Entry{}, fmt.Errorf("%s input: %w", name, err)
		}
		schema = standalone
	}
	document := parsed.Documentation
	if document == "" {
		document = parsed.Doc
	}
	return Entry{Name: name, Summary: parsed.Summary, Docs: document, Mutates: Mutating(name), InputSchema: schema}, nil
}

// DefinitionPool is every shared definition a tool may reach, under its $defs name: common.json's
// under their own name, and shared's (schema.json's content) with a ruleset_ prefix. A nil shared
// gives a nil pool.
func DefinitionPool(shared []byte) (map[string]any, error) {
	if shared == nil {
		return nil, nil
	}
	var pool = map[string]any{}
	common, err := fs.ReadFile(contract.Files, "common.json")
	if err != nil {
		return nil, err
	}
	for _, source := range []struct {
		content []byte
		prefix  string
	}{{common, ""}, {shared, sharedPrefix}} {
		var file struct {
			Definitions map[string]any `json:"definitions"`
		}
		if err := json.Unmarshal(source.content, &file); err != nil {
			return nil, err
		}
		for name, schema := range file.Definitions {
			pool[source.prefix+name] = Rewrite(schema, source.prefix)
		}
	}
	return pool, nil
}
