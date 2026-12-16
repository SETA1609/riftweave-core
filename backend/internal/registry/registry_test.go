package registry

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

func entries() []Entry {
	var schema = func(fields ...string) map[string]any {
		var properties = map[string]any{}
		for _, field := range fields {
			properties[field] = map[string]any{"type": "string"}
		}
		return map[string]any{"type": "object", "properties": properties}
	}
	return []Entry{
		{Name: "derived", Summary: "A character's pools and stats.", Docs: "docs/core/derived.md", InputSchema: schema("actor", "modifiers")},
		{Name: "arena", Summary: "Playtest a fight one turn at a time.", Docs: "docs/backend/sessions.md", InputSchema: schema("operation", "seed")},
		{Name: "arena_act", Summary: "Take a menu entry in the held arena.", Mutates: true, InputSchema: schema("entry")},
		{Name: "session_step", Summary: "Run one step of the held session.", Mutates: true, InputSchema: schema("step")},
		{Name: "session_start", Summary: "Start a session; the arena can be fought in it.", Mutates: true, InputSchema: schema("start")},
		{Name: "combat", Summary: "One strike against a defender.", InputSchema: schema("attacker", "defender", "roll")},
	}
}

func names(result Result) []string {
	var found []string
	for _, match := range result.Matches {
		found = append(found, match.Name)
	}
	return found
}

func TestANameMatchComesBeforeASummaryMatch(t *testing.T) {
	result, err := Search(entries(), Query{Pattern: "arena"})
	if err != nil {
		t.Fatal(err)
	}
	if got := names(result); !slices.Equal(got, []string{"arena", "arena_act", "session_start"}) || result.Count != 3 {
		t.Errorf("matches %v, count %d", got, result.Count)
	}
}

func TestThePatternIsAnchoredByTheCallerAndCaseInsensitive(t *testing.T) {
	result, _ := Search(entries(), Query{Pattern: "^SESSION_"})
	if got := names(result); !slices.Equal(got, []string{"session_start", "session_step"}) {
		t.Errorf("matches %v", got)
	}
}

func TestAFieldNameOfTheInputMatches(t *testing.T) {
	result, _ := Search(entries(), Query{Pattern: "^modifiers$"})
	if got := names(result); !slices.Equal(got, []string{"derived"}) {
		t.Errorf("matches %v", got)
	}
}

func TestAMatchCarriesWhatAnAgentNeedsToCall(t *testing.T) {
	result, _ := Search(entries(), Query{Pattern: "^arena_act$"})
	if len(result.Matches) != 1 {
		t.Fatalf("matches %v", result.Matches)
	}
	match := result.Matches[0]
	if match.Summary == "" || !match.Mutates || match.InputSchema["type"] != "object" {
		t.Errorf("match %+v", match)
	}
	if first, _ := Search(entries(), Query{Pattern: "^derived$"}); first.Matches[0].Mutates || first.Matches[0].Docs != "docs/core/derived.md" {
		t.Errorf("derived %+v", first.Matches[0])
	}
}

func TestNamesDetailLeavesTheSchemasOut(t *testing.T) {
	result, _ := Search(entries(), Query{Pattern: "arena", Detail: DetailNames})
	for _, match := range result.Matches {
		if match.InputSchema != nil || match.Summary == "" {
			t.Errorf("match %+v", match)
		}
	}
}

func TestAnEmptyPatternIsRefusedNotAnsweredWithTheWholeList(t *testing.T) {
	result, err := Search(entries(), Query{Limit: MaximumLimit})
	if !errors.Is(err, ErrNoPattern) || result.Count != 0 || len(result.Matches) != 0 {
		t.Fatalf("result %+v, %v", result, err)
	}
	if _, err := Search(entries(), Query{Pattern: "", Detail: DetailNames}); !errors.Is(err, ErrNoPattern) {
		t.Errorf("names detail: %v", err)
	}
}

func TestAPatternThatMatchesEverythingIsStillCutByTheLimit(t *testing.T) {
	result, err := Search(entries(), Query{Pattern: "."})
	if err != nil || result.Count != 6 || len(result.Matches) != 6 {
		t.Fatalf("result %+v, %v", result, err)
	}
	result, _ = Search(entries(), Query{Pattern: ".", Limit: 2})
	if result.Count != 6 || len(result.Matches) != 2 {
		t.Errorf("result %+v", result)
	}
}

func TestTheLimitCutsTheMatchesAndCountStaysTheTotal(t *testing.T) {
	result, _ := Search(entries(), Query{Pattern: ".", Limit: 2})
	if len(result.Matches) != 2 || result.Count != 6 {
		t.Errorf("matches %d, count %d", len(result.Matches), result.Count)
	}
	if got := names(result); !slices.Equal(got, []string{"arena", "arena_act"}) {
		t.Errorf("matches %v", got)
	}
}

func TestTheDefaultLimitIsTen(t *testing.T) {
	var many []Entry
	for _, letter := range "abcdefghijklmnop" {
		many = append(many, Entry{Name: "fn_" + string(letter), Summary: "x"})
	}
	result, _ := Search(many, Query{Pattern: "^fn_"})
	if len(result.Matches) != DefaultLimit || result.Count != 16 {
		t.Errorf("matches %d, count %d", len(result.Matches), result.Count)
	}
}

func TestALimitOutsideOneToFiftyIsRefused(t *testing.T) {
	for _, limit := range []int{-1, 51, 500} {
		if _, err := Search(entries(), Query{Pattern: "a", Limit: limit}); err == nil || !strings.Contains(err.Error(), "limit") {
			t.Errorf("limit %d: %v", limit, err)
		}
	}
}

func TestAPatternThatDoesNotCompileIsRefusedWithTheCompilersWords(t *testing.T) {
	_, err := Search(entries(), Query{Pattern: "["})
	if err == nil || !strings.Contains(err.Error(), "error parsing regexp") {
		t.Errorf("error %v", err)
	}
}

func TestNothingFoundIsACountOfZeroAndAnEmptyList(t *testing.T) {
	result, err := Search(entries(), Query{Pattern: "zzz_nothing"})
	if err != nil || result.Count != 0 || result.Matches == nil || len(result.Matches) != 0 {
		t.Errorf("result %+v, %v", result, err)
	}
}

func TestNothingMutatesExceptTheHeldStateFunctions(t *testing.T) {
	for _, name := range []string{"session_start", "session_step", "session_load", "arena_start", "arena_act", "arena_end_turn", "profile_select", "profile_clear", "monster_new", "monster_save", "monster_import", "session_dev", "dev"} {
		if !Mutating(name) {
			t.Errorf("%s should mutate", name)
		}
	}
	for _, name := range []string{"derived", "session", "arena", "session_save", "session_replay", "arena_menu", "arena_state", "arena_audit", "profile_get", "monster_list", "monster_options", "monster_export"} {
		if Mutating(name) {
			t.Errorf("%s should not mutate", name)
		}
	}
}

func TestBuildMakesAnEntryOfEveryContractCommandWithAStandaloneSchema(t *testing.T) {
	shared, err := os.ReadFile("../../../ruleset/schemas/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	built, err := Build(shared)
	if err != nil {
		t.Fatal(err)
	}
	var byName = map[string]Entry{}
	for _, entry := range built {
		byName[entry.Name] = entry
	}
	for _, name := range []string{"derived", "arena", "session", "search", "creation"} {
		entry, ok := byName[name]
		if !ok || entry.Summary == "" || !strings.HasPrefix(entry.Docs, "docs/") || entry.InputSchema["type"] != "object" {
			t.Errorf("%s: %+v", name, entry)
		}
	}
	if _, reaches := byName["session"].InputSchema["$defs"]; !reaches {
		t.Error("session's schema does not carry its definitions")
	}
	if byName["session"].Mutates || byName["dev"].Mutates != true {
		t.Errorf("mutates: session %v, dev %v", byName["session"].Mutates, byName["dev"].Mutates)
	}
}

func TestBuildWithoutTheSharedSchemaLeavesTheSchemasOut(t *testing.T) {
	built, err := Build(nil)
	if err != nil || len(built) == 0 {
		t.Fatalf("%d entries, %v", len(built), err)
	}
	for _, entry := range built {
		if entry.InputSchema != nil {
			t.Errorf("%s has a schema", entry.Name)
		}
	}
}
