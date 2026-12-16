// Package registry is the one table of functions an agent can call (BE_S32_07, docs/backend/mcp.md):
// the contract's commands, and the functions an adapter adds. `search` matches a pattern against it.
package registry

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// ErrNoPattern is the answer to an empty pattern.
var ErrNoPattern = errors.New("pattern is empty: name a word of the function you want, as in \"arena|roster\"")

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

// The functions that change the held session or a stored list (Mutating).
const (
	nameSessionStart  = "session_start"
	nameSessionStep   = "session_step"
	nameSessionLoad   = "session_load"
	nameSessionDev    = "session_dev"
	nameDev           = "dev"
	nameArenaStart    = "arena_start"
	nameArenaAct      = "arena_act"
	nameArenaEndTurn  = "arena_end_turn"
	nameProfileSelect = "profile_select"
	nameProfileClear  = "profile_clear"
	nameMonsterNew    = "monster_new"
	nameMonsterSave   = "monster_save"
	nameMonsterImport = "monster_import"
)

var mutating = map[string]bool{
	nameSessionStart:  true,
	nameSessionStep:   true,
	nameSessionLoad:   true,
	nameSessionDev:    true,
	nameDev:           true,
	nameArenaStart:    true,
	nameArenaAct:      true,
	nameArenaEndTurn:  true,
	nameProfileSelect: true,
	nameProfileClear:  true,
	nameMonsterNew:    true,
	nameMonsterSave:   true,
	nameMonsterImport: true,
}

// Entry is one function: what an agent reads to call it.
type Entry struct {
	Name        string
	Summary     string
	Docs        string
	Mutates     bool
	InputSchema map[string]any
}

// Query is `search`'s input. An empty Limit is DefaultLimit; an empty Detail is DetailFull. An empty
// Pattern is refused: a search never answers with the whole list, which would fill an agent's context.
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

// hit is one matching entry and whether its name is the part that matched.
type hit struct {
	entry  Entry
	byName bool
}

// Search matches the pattern (Go RE2, case-insensitive) against each entry's name, summary, and the
// names of its input's properties. Name matches come first, then the rest, each by name.
func Search(entries []Entry, query Query) (Result, error) {
	if query.Pattern == "" {
		return Result{}, ErrNoPattern
	}
	limit := query.Limit
	if limit == 0 {
		limit = DefaultLimit
	}
	if limit < 0 || limit > MaximumLimit {
		return Result{}, fmt.Errorf("limit %d is outside 1 to %d", limit, MaximumLimit)
	}
	detail := query.Detail
	if detail == "" {
		detail = DetailFull
	}
	switch detail {
	case DetailNames, DetailFull:
	default:
		return Result{}, fmt.Errorf("detail %q is names or full", detail)
	}
	pattern, err := regexp.Compile("(?i)" + query.Pattern)
	if err != nil {
		return Result{}, err
	}
	var hits []hit
	for _, entry := range entries {
		if pattern.MatchString(entry.Name) {
			hits = append(hits, hit{entry, true})
		} else if matchesRest(pattern, entry) {
			hits = append(hits, hit{entry, false})
		}
	}
	slices.SortStableFunc(hits, compareHits)
	shown := min(limit, len(hits))
	result := Result{Count: len(hits), Matches: make([]Match, 0, shown)}
	for _, found := range hits[:shown] {
		result.Matches = append(result.Matches, toMatch(found.entry, detail))
	}
	return result, nil
}

// matchesRest reports whether the pattern matches the summary or a top-level input field.
func matchesRest(pattern *regexp.Regexp, entry Entry) bool {
	if pattern.MatchString(entry.Summary) {
		return true
	}
	properties, _ := entry.InputSchema["properties"].(map[string]any)
	for field := range properties {
		if pattern.MatchString(field) {
			return true
		}
	}
	return false
}

// compareHits puts name matches first, then each group by name.
func compareHits(a, b hit) int {
	if a.byName != b.byName {
		if a.byName {
			return -1
		}
		return 1
	}
	return strings.Compare(a.entry.Name, b.entry.Name)
}

func toMatch(entry Entry, detail Detail) Match {
	match := Match{Name: entry.Name, Summary: entry.Summary, Docs: entry.Docs, Mutates: entry.Mutates}
	if detail == DetailFull {
		match.InputSchema = entry.InputSchema
	}
	return match
}

// Mutating reports whether the function changes the held session or a stored list.
func Mutating(name string) bool {
	return mutating[name]
}
