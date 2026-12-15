package core

import (
	"io/fs"
	"sync"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/registry"
)

// searchInput is the `search` command's input (BE_S32_07, docs/backend/mcp.md).
type searchInput struct {
	Pattern string          `json:"pattern"`
	Limit   int             `json:"limit"`
	Detail  registry.Detail `json:"detail"`
}

// searchIndex is one ruleset's built registry, made once.
type searchIndex struct {
	once    sync.Once
	entries []registry.Entry
	err     error
}

// searchIndexes holds each ruleset's searchIndex, by the ruleset's pointer.
var searchIndexes sync.Map

// searchEntries is the registry of the ruleset's commands, built on first use.
func searchEntries(ruleset *data.Ruleset) ([]registry.Entry, error) {
	stored, _ := searchIndexes.LoadOrStore(ruleset, &searchIndex{})
	index := stored.(*searchIndex)
	index.once.Do(func() {
		var shared []byte
		if ruleset.Schemas != nil {
			shared, index.err = fs.ReadFile(ruleset.Schemas, "schema.json")
			if index.err != nil {
				return
			}
		}
		index.entries, index.err = registry.Build(shared)
	})
	return index.entries, index.err
}

func runSearch(ruleset *data.Ruleset, input searchInput) (registry.Result, error) {
	entries, err := searchEntries(ruleset)
	if err != nil {
		return registry.Result{}, err
	}
	return registry.Search(entries, registry.Query{Pattern: input.Pattern, Limit: input.Limit, Detail: input.Detail})
}
