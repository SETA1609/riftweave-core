package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/internal/registry"
)

// searchInput is the search tool's arguments, decoded as the core decodes them.
type searchInput struct {
	Pattern string          `json:"pattern"`
	Limit   int             `json:"limit"`
	Detail  registry.Detail `json:"detail"`
}

// search finds the functions this server serves, every tool in tools/list, not only the contract's
// (BE_S32_07). Its answer has the core's shape.
func (server *Server) search(raw json.RawMessage) ([]byte, error) {
	var input searchInput
	var decoder = json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return nil, fmt.Errorf("%w: %v", core.ErrInput, err)
	}
	if decoder.More() {
		return nil, fmt.Errorf("%w: more than one JSON value", core.ErrInput)
	}
	var entries = make([]registry.Entry, 0, len(server.tools))
	for _, tool := range server.tools {
		summary := tool.Summary
		if summary == "" {
			summary = tool.Description // an adapter's own function: its description is its summary
		}
		entries = append(entries, registry.Entry{Name: tool.Name, Summary: summary, Docs: tool.Docs, Mutates: registry.Mutating(tool.Name), InputSchema: tool.InputSchema})
	}
	result, err := registry.Search(entries, registry.Query{Pattern: input.Pattern, Limit: input.Limit, Detail: input.Detail})
	if err != nil {
		return nil, err
	}
	return json.Marshal(result)
}
