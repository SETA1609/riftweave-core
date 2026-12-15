package mcp

import (
	"slices"
	"testing"
)

// BE_S32_07: over MCP `search` finds the adapter's functions as well as the contract's, and only
// those the server can run.

func found(t *testing.T, served *Server, arguments map[string]any) (names []string, count float64, matches []any) {
	t.Helper()
	result, isError := tool(t, served, "search", arguments)
	if isError {
		t.Fatalf("search %v: %v", arguments, result)
	}
	answer := result.(map[string]any)
	matches, _ = answer["matches"].([]any)
	for _, match := range matches {
		names = append(names, match.(map[string]any)["name"].(string))
	}
	return names, answer["count"].(float64), matches
}

func TestSearchFindsTheSessionFunctionsAndTheArenaOnes(t *testing.T) {
	served, _ := server(t, false)
	names, count, matches := found(t, served, map[string]any{"pattern": "^session_"})
	want := []string{"session_load", "session_replay", "session_save", "session_start", "session_step"}
	if !slices.Equal(names, want) || count != 5 {
		t.Errorf("names %v, count %v", names, count)
	}
	for _, match := range matches {
		if match.(map[string]any)["input_schema"] == nil {
			t.Errorf("%v has no schema", match)
		}
	}
	arena, _, _ := found(t, served, map[string]any{"pattern": "^arena", "detail": "names"})
	for _, name := range []string{"arena", "arena_start", "arena_act", "arena_end_turn", "arena_menu", "arena_state", "arena_audit"} {
		if !slices.Contains(arena, name) {
			t.Errorf("%s is not found among %v", name, arena)
		}
	}
}

func TestSearchSaysWhichFunctionsChangeState(t *testing.T) {
	served, _ := server(t, false)
	_, _, matches := found(t, served, map[string]any{"pattern": "^session_(step|save)$"})
	mutates := map[string]bool{}
	for _, match := range matches {
		entry := match.(map[string]any)
		mutates[entry["name"].(string)] = entry["mutates"].(bool)
	}
	if !mutates["session_step"] || mutates["session_save"] {
		t.Errorf("mutates %v", mutates)
	}
}

func TestSearchLeavesOutWhatTheServerCannotRun(t *testing.T) {
	served, _ := server(t, false)
	names, count, _ := found(t, served, map[string]any{"pattern": "^(profile_|monster_new|session_dev$|dev$)"})
	if len(names) != 0 || count != 0 {
		t.Errorf("found %v without a profile store, a monster list, or --dev", names)
	}
	dev, _ := server(t, true)
	devNames, _, _ := found(t, dev, map[string]any{"pattern": "^(session_dev|dev)$"})
	if !slices.Equal(devNames, []string{"dev", "session_dev"}) {
		t.Errorf("with --dev: %v", devNames)
	}
}

func TestSearchOverMCPRefusesABadPattern(t *testing.T) {
	served, _ := server(t, false)
	if _, isError := tool(t, served, "search", map[string]any{"pattern": "["}); !isError {
		t.Error("a bad pattern is not an error result")
	}
}

func TestSearchOverMCPRefusesAnEmptyPatternRatherThanListEveryTool(t *testing.T) {
	served, _ := server(t, false)
	for _, arguments := range []map[string]any{{}, {"pattern": ""}, {"limit": 50}} {
		if _, isError := tool(t, served, "search", arguments); !isError {
			t.Errorf("%v: an empty pattern is not an error result", arguments)
		}
	}
}
