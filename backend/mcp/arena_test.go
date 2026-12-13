package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The held arena tools (BE_S08_33, docs/backend/mcp.md#the-arena-tools): an agent fights in the
// arena turn by turn over the held session and audits the AP after every round.

var arenaTools = []string{"arena_start", "arena_menu", "arena_act", "arena_end_turn", "arena_state", "arena_audit"}

// fighters is the two fighters of the arena vectors: the fencer (party) and the bandit (foes).
func fighters(t *testing.T, fencer, bandit string) []any {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repo, "ruleset", "tests", "vectors", "arena.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors []map[string]any
	if err := json.Unmarshal(content, &vectors); err != nil {
		t.Fatal(err)
	}
	combatants := vectors[2]["combatants"].([]any)
	for index, control := range []string{fencer, bandit} {
		if control == "" {
			delete(combatants[index].(map[string]any), "control")
		} else {
			combatants[index].(map[string]any)["control"] = control
		}
	}
	return combatants
}

// arenaServer holds a session and an arena on seed 7.
func arenaServer(t *testing.T, fencer, bandit string, extra map[string]any) *Server {
	t.Helper()
	served, _ := server(t, false)
	if _, isError := tool(t, served, "session_start", map[string]any{"start": storedActor(t)}); isError {
		t.Fatal("session_start failed")
	}
	arguments := map[string]any{"seed": 7, "combatants": fighters(t, fencer, bandit)}
	for key, value := range extra {
		arguments[key] = value
	}
	if started, isError := tool(t, served, "arena_start", arguments); isError {
		t.Fatalf("arena_start: %v", started)
	}
	return served
}

func asMap(t *testing.T, value any) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("not an object: %v", value)
	}
	return object
}

func state(t *testing.T, served *Server) map[string]any {
	t.Helper()
	result, isError := tool(t, served, "arena_state", map[string]any{})
	if isError {
		t.Fatalf("arena_state: %v", result)
	}
	return asMap(t, result)
}

func apLeft(t *testing.T, served *Server) float64 {
	t.Helper()
	return asMap(t, state(t, served)["turn"])["ap"].(float64)
}

// affordableAttack is the first menu entry the arena resolves that the AP left covers; "" if none.
func affordableAttack(t *testing.T, served *Server) string {
	t.Helper()
	menu, isError := tool(t, served, "arena_menu", map[string]any{})
	if isError {
		t.Fatalf("arena_menu: %v", menu)
	}
	left := asMap(t, menu)["ap"].(float64)
	for _, entry := range asMap(t, menu)["entries"].([]any) {
		entry := asMap(t, entry)
		switch entry["key"] {
		case "attack", "jab", "full_attack", "circle_cut":
			if entry["available"] == true && entry["ap"].(float64) > 0 && entry["ap"].(float64) <= left {
				return entry["key"].(string)
			}
		}
	}
	return ""
}

func TestTheArenaToolsAreListedWithTheSessionTools(t *testing.T) {
	served, _ := server(t, false)
	names := strings.Join(toolNames(t, served), " ")
	for _, name := range arenaTools {
		if !strings.Contains(names, name) {
			t.Errorf("tools/list has no %s", name)
		}
	}
	if !strings.Contains(names, "arena ") && !strings.Contains(names, " arena") {
		t.Error("the arena command keeps its generated tool")
	}
}

func TestAnArenaToolWithNoSessionOrNoArenaIsAnError(t *testing.T) {
	served, _ := server(t, false)
	if _, isError := tool(t, served, "arena_start", map[string]any{"seed": 1, "combatants": fighters(t, "manual", "auto")}); !isError {
		t.Fatal("arena_start with no session is an error")
	}
	if _, isError := tool(t, served, "session_start", map[string]any{"start": storedActor(t)}); isError {
		t.Fatal("session_start failed")
	}
	for _, name := range []string{"arena_state", "arena_menu", "arena_audit", "arena_end_turn"} {
		if message, isError := tool(t, served, name, map[string]any{}); !isError {
			t.Errorf("%s with no arena is an error, got %v", name, message)
		}
	}
	if _, isError := tool(t, served, "arena_act", map[string]any{"entry": "attack"}); !isError {
		t.Error("arena_act with no arena is an error")
	}
}

func TestArenaStartPutsTheFirstFighterOnTurnAndStateReadsIt(t *testing.T) {
	served := arenaServer(t, "manual", "auto", nil)
	current := state(t, served)
	turn := asMap(t, current["turn"])
	if turn["id"] != "fencer" || turn["ap"].(float64) != 4 || turn["ap_start"].(float64) != 4 {
		t.Fatalf("the fencer is on turn with its 4 AP: %v", turn)
	}
	if current["round"].(float64) != 1 {
		t.Fatalf("round 1: %v", current["round"])
	}
	if _, over := current["winner"]; over {
		t.Fatal("no winner yet")
	}
	fighters := current["fighters"].([]any)
	if len(fighters) != 2 {
		t.Fatalf("two fighters: %v", fighters)
	}
	first := asMap(t, fighters[0])
	for _, field := range []string{"id", "side", "hp", "hp_max", "control"} {
		if _, has := first[field]; !has {
			t.Errorf("a fighter in arena_state has %s: %v", field, first)
		}
	}
}

func TestArenaMenuListsTheEntriesAndTheAPLeftAndActSpendsIt(t *testing.T) {
	served := arenaServer(t, "manual", "auto", nil)
	menu, _ := tool(t, served, "arena_menu", map[string]any{})
	if asMap(t, menu)["id"] != "fencer" || asMap(t, menu)["ap"].(float64) != 4 {
		t.Fatalf("the menu is the fencer's with 4 AP: %v", menu)
	}
	acted, isError := tool(t, served, "arena_act", map[string]any{"entry": "attack"})
	if isError {
		t.Fatalf("arena_act: %v", acted)
	}
	if asMap(t, acted)["ap"].(float64) != 2 {
		t.Fatalf("an attack costs 2 AP and the result says 2 are left: %v", acted)
	}
	if apLeft(t, served) != 2 {
		t.Fatal("arena_state agrees: 2 AP left")
	}
	menu, _ = tool(t, served, "arena_menu", map[string]any{})
	if asMap(t, menu)["ap"].(float64) != 2 {
		t.Fatalf("the menu now shows 2 AP: %v", menu)
	}
}

func TestAnEntryTheMenuDoesNotAllowIsRefusedWithItsReason(t *testing.T) {
	served := arenaServer(t, "manual", "auto", nil)
	message, isError := tool(t, served, "arena_act", map[string]any{"entry": "jab"})
	if !isError || !strings.Contains(toJSON(message), "not available") {
		t.Fatalf("a jab with a light weapon is refused with why: %v", message)
	}
	if _, isError := tool(t, served, "arena_act", map[string]any{}); !isError {
		t.Fatal("arena_act needs an entry")
	}
	if apLeft(t, served) != 4 {
		t.Fatal("a refused act spends nothing")
	}
}

func TestEndingATurnWithAffordableAPLeftNeedsPassAndTheRefusalChangesNothing(t *testing.T) {
	served := arenaServer(t, "manual", "auto", nil)
	if _, isError := tool(t, served, "arena_act", map[string]any{"entry": "attack"}); isError {
		t.Fatal("attack failed")
	}
	refused, isError := tool(t, served, "arena_end_turn", map[string]any{})
	if !isError || !strings.Contains(toJSON(refused), "pass: true") {
		t.Fatalf("2 AP and an affordable entry left, without pass: %v", refused)
	}
	if apLeft(t, served) != 2 || asMap(t, asMap(t, state(t, served)["turn"]))["id"] != "fencer" {
		t.Fatal("the refused end leaves the turn as it was")
	}
	audit, _ := tool(t, served, "arena_audit", map[string]any{})
	if asMap(t, audit)["ok"] != true {
		t.Fatalf("a refused end is not a ledger fault: %v", audit)
	}
	ended, isError := tool(t, served, "arena_end_turn", map[string]any{"pass": true})
	if isError {
		t.Fatalf("pass: true ends it: %v", ended)
	}
	if asMap(t, state(t, served)["turn"])["id"] == "fencer" && state(t, served)["round"].(float64) == 1 {
		t.Fatal("the turn moved on")
	}
	audit, _ = tool(t, served, "arena_audit", map[string]any{})
	rounds := asMap(t, audit)["ledger"].([]any)
	if asMap(t, audit)["ok"] != true || len(rounds) == 0 || asMap(t, rounds[0])["verdict"] != "passed" {
		t.Fatalf("the audit shows the passed turn: %v", audit)
	}
}

func TestAFightIsPlayedToTheEndThroughTheHeldToolsAndTheAuditIsOkEveryRound(t *testing.T) {
	served := arenaServer(t, "manual", "auto", nil)
	for step := 0; step < 400; step++ {
		current := state(t, served)
		if _, over := current["winner"]; over {
			break
		}
		if entry := affordableAttack(t, served); entry != "" {
			if result, isError := tool(t, served, "arena_act", map[string]any{"entry": entry}); isError {
				t.Fatalf("arena_act %s: %v", entry, result)
			}
			continue
		}
		if result, isError := tool(t, served, "arena_end_turn", map[string]any{}); isError {
			if result, isError = tool(t, served, "arena_end_turn", map[string]any{"pass": true}); isError {
				t.Fatalf("arena_end_turn: %v", result)
			}
		}
		audit, _ := tool(t, served, "arena_audit", map[string]any{})
		if asMap(t, audit)["ok"] != true {
			t.Fatalf("the audit is ok after every round: %v", audit)
		}
	}
	end := state(t, served)
	winner, over := end["winner"]
	if !over || (winner != "party" && winner != "foes" && winner != "draw") {
		t.Fatalf("the fight ends with a winner: %v", end)
	}
	if after, isError := tool(t, served, "arena_act", map[string]any{"entry": "attack"}); !isError {
		t.Fatalf("a step after the end is refused: %v", after)
	}
	if after, isError := tool(t, served, "arena_end_turn", map[string]any{}); !isError {
		t.Fatalf("ending a turn after the end is refused: %v", after)
	}
}

func TestControlGivesEveryFighterWhoNamesNoneItsDefault(t *testing.T) {
	served := arenaServer(t, "", "", map[string]any{"control": "auto"})
	end := state(t, served)
	if _, over := end["winner"]; !over {
		t.Fatalf("both auto: the fight is played out at the start: %v", end)
	}
	audit, _ := tool(t, served, "arena_audit", map[string]any{})
	if asMap(t, audit)["ok"] != true || len(asMap(t, audit)["ledger"].([]any)) == 0 {
		t.Fatalf("the audit reads a whole fight: %v", audit)
	}
	manual := arenaServer(t, "", "", nil)
	if turn := asMap(t, state(t, manual)["turn"]); turn["id"] == nil {
		t.Fatal("with no control given every fighter is manual, so the first is on turn")
	}
	if _, over := state(t, manual)["winner"]; over {
		t.Fatal("manual fighters wait for the driver")
	}
}

func TestAnArenaSavesAndReplaysThroughTheSessionTools(t *testing.T) {
	served := arenaServer(t, "manual", "auto", nil)
	tool(t, served, "arena_act", map[string]any{"entry": "attack"})
	tool(t, served, "arena_end_turn", map[string]any{"pass": true})
	replayed, isError := tool(t, served, "session_replay", map[string]any{})
	if isError || asMap(t, replayed)["matches"] != true {
		t.Fatalf("the arena replays: %v", replayed)
	}
	saved, _ := tool(t, served, "session_save", map[string]any{})
	other, _ := server(t, false)
	if _, isError := tool(t, other, "session_load", map[string]any{"session": saved}); isError {
		t.Fatal("session_load failed")
	}
	if toJSON(state(t, other)) != toJSON(state(t, served)) {
		t.Fatal("a loaded session holds the same arena")
	}
	if _, isError := tool(t, other, "arena_act", map[string]any{"entry": "attack"}); isError {
		t.Fatal("the loaded fight goes on")
	}
}

func TestTheAuditNamesAnUnspentTurnWithItsRoundActorAndAffordableEntries(t *testing.T) {
	served := arenaServer(t, "manual", "auto", nil)
	tool(t, served, "arena_act", map[string]any{"entry": "attack"})
	saved, _ := tool(t, served, "session_save", map[string]any{})
	session := asMap(t, saved)
	arena := asMap(t, session["arena"])
	arena["ledger"] = append(arena["ledger"].([]any), map[string]any{
		"round": 1, "id": "fencer", "ap_start": 4, "actions": []any{map[string]any{"entry": "attack", "ap": 2}}, "ap_end": 2, "verdict": "unspent",
	})
	other, _ := server(t, false)
	if _, isError := tool(t, other, "session_load", map[string]any{"session": session}); isError {
		t.Fatal("session_load failed")
	}
	audit, isError := tool(t, other, "arena_audit", map[string]any{})
	if isError {
		t.Fatalf("an audit that finds a fault is a result: %v", audit)
	}
	found := asMap(t, audit)
	if found["ok"] != false {
		t.Fatalf("an unspent turn makes ok false: %v", found)
	}
	fault := asMap(t, found["unspent"])
	if fault["round"].(float64) != 1 || fault["id"] != "fencer" {
		t.Fatalf("the fault names the round and the actor: %v", fault)
	}
	entries, _ := fault["affordable"].([]any)
	if len(entries) == 0 || !strings.Contains(toJSON(entries), "attack") {
		t.Fatalf("the fault lists the entries the 2 AP left could buy: %v", fault)
	}
}

func toJSON(value any) string {
	body, _ := json.Marshal(value)
	return string(body)
}
