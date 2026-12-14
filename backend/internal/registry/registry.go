// Package registry is the one table of functions an agent can call (BE_S32_07, docs/backend/mcp.md):
// the contract's commands, and the functions an adapter adds. `search` matches a pattern against it.
package registry

import "errors"

// Detail is how much of a match `search` returns.
type Detail string

const (
	DetailNames Detail = "names"
	DetailFull  Detail = "full"
)

// Limits of `search`'s limit.
const (
	DefaultLimit = 10
	MaximumLimit = 50
)

// Entry is one function: what an agent reads to call it.
type Entry struct {
	Name        string
	Summary     string
	Docs        string
	Mutates     bool
	InputSchema map[string]any
}

// Query is `search`'s input. An empty Limit is DefaultLimit; an empty Detail is DetailFull, or
// DetailNames when the pattern is empty.
type Query struct {
	Pattern string
	Limit   int
	Detail  Detail
}

// Match is one found function. InputSchema is left out when Detail is DetailNames.
type Match struct {
	Name        string         `json:"name"`
	Summary     string         `json:"summary"`
	Docs        string         `json:"docs,omitempty"`
	Mutates     bool           `json:"mutates"`
	InputSchema map[string]any `json:"input_schema,omitempty"`
}

// Result is `search`'s answer: Count is every match, Matches the first Limit of them.
type Result struct {
	Count   int     `json:"count"`
	Matches []Match `json:"matches"`
}

// Search matches the pattern (Go RE2, case-insensitive) against each entry's name, summary, and the
// names of its input's properties. Name matches come first, then the rest, each by name.
func Search(entries []Entry, query Query) (Result, error) {
	return Result{}, errors.New("not implemented")
}

// Build is the contract's commands as entries, each with a standalone input schema. shared is
// ruleset/schemas/schema.json; nil leaves the schemas out.
func Build(shared []byte) ([]Entry, error) {
	return nil, errors.New("not implemented")
}

// Mutating reports whether the function changes the held session or a stored list.
func Mutating(name string) bool {
	return false
}
