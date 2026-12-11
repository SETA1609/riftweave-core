package core

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// The arena (BE_S08_32, docs/backend/sessions.md#the-arena): the same checks as
// ruleset/scripts/test_arena.py, through the `arena` command. The exact numbers a seed gives are in
// ruleset/tests/vectors/arena.json, which both languages run.

func arenaFighter(name, side string, initiative int, control string) map[string]any {
	return map[string]any{
		"id": name, "side": side, "control": control, "initiative": initiative, "agi": 5, "lck": 5,
		"ap": 4, "hp": 14,
		"menu":     map[string]any{"actor": map[string]any{"attributes": map[string]any{"agi": 5}}, "loadout": map[string]any{"main": "light", "off": "empty"}},
		"attacker": map[string]any{"skill": 60, "attributes": map[string]any{"lck": 0}},
		"damage":   map[string]any{"type": "slashing"}, "dice": "1d6",
		"defender": map[string]any{"evasion_skill": 20, "armor_dr": 1},
	}
}

// arenaCall runs the command and returns its answer, an error answer included.
func arenaCall(t *testing.T, input map[string]any) map[string]any {
	t.Helper()
	encoded, _ := json.Marshal(input)
	body, err := open(t).Run("arena", encoded)
	if body == nil && err != nil {
		t.Fatalf("arena: %v", err)
	}
	var answer map[string]any
	if err := json.Unmarshal(body, &answer); err != nil {
		t.Fatalf("arena: %v: %s", err, body)
	}
	return answer
}

func arenaStart(t *testing.T, first, second string, seed int) map[string]any {
	t.Helper()
	return arenaCall(t, map[string]any{"operation": "start", "seed": seed, "combatants": []any{
		arenaFighter("fencer", "party", 12, first), arenaFighter("bandit", "foes", 9, second)}})
}

func arenaStep(t *testing.T, operation string, state any, rest map[string]any) map[string]any {
	t.Helper()
	input := map[string]any{"operation": operation, "arena": state}
	for key, value := range rest {
		input[key] = value
	}
	return arenaCall(t, input)
}

func TestTheArenaStartPutsTheFirstActorOnTurnWithItsPool(t *testing.T) {
	result := arenaStart(t, "manual", "manual", 7)
	if !reflect.DeepEqual(result["current"], map[string]any{"id": "fencer", "ap": float64(4)}) {
		t.Errorf("current: %v", result["current"])
	}
}

func TestAnArenaAttackSpendsItsAPAndTwoDraws(t *testing.T) {
	state := arenaStart(t, "manual", "manual", 7)["arena"]
	result := arenaStep(t, "act", state, map[string]any{"entry": "attack"})
	arena := result["arena"].(map[string]any)
	if arena["draws"] != float64(2) || !reflect.DeepEqual(result["current"], map[string]any{"id": "fencer", "ap": float64(2)}) {
		t.Errorf("after an attack: draws %v, current %v", arena["draws"], result["current"])
	}
	if refused := arenaStep(t, "act", state, map[string]any{"entry": "jab"}); !strings.Contains(refused["error"].(string), "loadout") {
		t.Errorf("a jab with a light weapon: %v", refused)
	}
}

func TestAnArenaTurnEndsEarlyOnlyWithPass(t *testing.T) {
	state := arenaStep(t, "act", arenaStart(t, "manual", "manual", 7)["arena"], map[string]any{"entry": "attack"})["arena"]
	if refused := arenaStep(t, "turn_end", state, nil); !strings.Contains(refused["error"].(string), "pass") {
		t.Errorf("an early end without pass: %v", refused)
	}
	passed := arenaStep(t, "turn_end", state, map[string]any{"pass": true})
	ledger := passed["arena"].(map[string]any)["ledger"].([]any)
	want := map[string]any{"round": float64(1), "id": "fencer", "ap_start": float64(4), "ap_end": float64(2), "verdict": "passed",
		"actions": []any{map[string]any{"entry": "attack", "ap": float64(2)}}}
	if !reflect.DeepEqual(ledger[0], want) {
		t.Errorf("ledger: %v", ledger[0])
	}
}

func TestTwoAutoSidesFightToTheEndWithEveryLedgerSpentAndReplay(t *testing.T) {
	first := arenaStart(t, "auto", "auto", 7)
	arena := first["arena"].(map[string]any)
	if arena["winner"] != "party" && arena["winner"] != "foes" {
		t.Fatalf("winner: %v", arena["winner"])
	}
	for _, raw := range arena["ledger"].([]any) {
		turn := raw.(map[string]any)
		if turn["verdict"] != "spent" {
			t.Errorf("verdict: %v", turn)
		}
	}
	if !reflect.DeepEqual(first, arenaStart(t, "auto", "auto", 7)) {
		t.Errorf("the same seed must replay the same fight")
	}
	if refused := arenaStep(t, "act", arena, map[string]any{"entry": "attack"}); !strings.Contains(refused["error"].(string), "over") {
		t.Errorf("a step after the end: %v", refused)
	}
}
