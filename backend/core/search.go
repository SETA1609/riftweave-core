package core

import (
	"errors"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/registry"
)

// searchInput is the `search` command's input (BE_S32_07, docs/backend/mcp.md).
type searchInput struct {
	Pattern string          `json:"pattern"`
	Limit   int             `json:"limit"`
	Detail  registry.Detail `json:"detail"`
}

func runSearch(ruleset *data.Ruleset, input searchInput) (registry.Result, error) {
	return registry.Result{}, errors.New("not implemented")
}
