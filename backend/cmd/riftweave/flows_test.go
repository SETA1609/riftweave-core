package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// Flows the terminal app's tests checked, through the agent CLI (QA_S23_04,
// docs/decisions/QA_S23_04_port-tui-flow-tests.md), so they stay when the app goes (BE_S23_05).

// TestDevStepsChainThroughTheAgentCLI is the agent half of the dev panel's test: a new actor from
// the core, a session started on it, then an item, a condition, an effect, and a level, each a dev
// step on the session the last one returned; the session ends marked dev with all four.
func TestDevStepsChainThroughTheAgentCLI(t *testing.T) {
	code, stdout, stderr := call(t, `{"new":{"attributes":{"str":5,"per":5,"end":5,"int":5,"wil":5,"agi":5,"cha":5,"lck":5}}}`, "--data", dataDirectory, "stored_actor")
	if code != exitOK {
		t.Fatalf("stored_actor new: exit %d: %s", code, stderr)
	}
	start, _ := json.Marshal(map[string]any{"operation": "start", "start": decode(t, stdout).(map[string]any)["actor"]})
	code, stdout, stderr = call(t, string(start), "--data", dataDirectory, "session")
	if code != exitOK {
		t.Fatalf("session start: exit %d: %s", code, stderr)
	}
	var session any = decode(t, stdout).(map[string]any)["session"]
	for _, operation := range []map[string]any{
		{"operation": "item", "base": "core:consumable/potion_healing", "quantity": 2},
		{"operation": "condition", "key": "blinded", "stacks": 1},
		{"operation": "effect", "effect": "core:effect/fortify_attribute", "magnitude": 2, "origin": "core:origin/arcane", "turns": 3},
		{"operation": "level", "set": 4},
	} {
		operation["session"] = session
		body, _ := json.Marshal(operation)
		code, stdout, stderr = call(t, string(body), "--data", dataDirectory, "--dev", "dev")
		if code != exitOK {
			t.Fatalf("dev %v: exit %d: %s", operation["operation"], code, stderr)
		}
		session = decode(t, stdout).(map[string]any)["session"]
	}
	encoded, _ := json.Marshal(session)
	var ended struct {
		Dev   bool `json:"dev"`
		Log   []any
		Actor struct {
			Level      int64
			Conditions []struct{ Key string }
			Modifiers  []any
			Inventory  []struct {
				Base     string
				Quantity int64
			}
		}
	}
	if err := json.Unmarshal(encoded, &ended); err != nil {
		t.Fatal(err)
	}
	if !ended.Dev || len(ended.Log) != 4 || ended.Actor.Level != 4 || len(ended.Actor.Conditions) != 1 || ended.Actor.Conditions[0].Key != "blinded" ||
		len(ended.Actor.Modifiers) == 0 || len(ended.Actor.Inventory) != 1 || ended.Actor.Inventory[0].Quantity != 2 ||
		!strings.HasSuffix(ended.Actor.Inventory[0].Base, "potion_healing") {
		t.Errorf("the session after four dev steps: %s", encoded)
	}
}
