package mcp

import (
	"encoding/json"
	"strings"
	"testing"
)

// BE_S32_10: an agent that connects sees two tools, `search` and `execute`; every other tool is a
// function behind them (docs/backend/mcp.md).

const listedToolLimit = 1024

func TestToolsListIsSearchAndExecuteAndNothingElse(t *testing.T) {
	for _, dev := range []bool{false, true} {
		served, _ := server(t, dev)
		served.UseProfiles(fakeProfiles{actor: json.RawMessage(`{}`)})
		names := listedNames(t, served)
		if len(names) != 2 || names[0] != "search" || names[1] != "execute" {
			t.Fatalf("dev=%v: tools/list names %v, want [search execute]", dev, names)
		}
		for _, entry := range call(t, served, "tools/list", map[string]any{})["result"].(map[string]any)["tools"].([]any) {
			encoded, _ := json.Marshal(entry)
			if len(encoded) > listedToolLimit {
				t.Errorf("dev=%v: %v is %d bytes, at most %d", dev, entry.(map[string]any)["name"], len(encoded), listedToolLimit)
			}
		}
	}
}

func TestTheDescriptionsTeachTheLoop(t *testing.T) {
	served, _ := server(t, false)
	descriptions := map[string]string{}
	for _, entry := range call(t, served, "tools/list", map[string]any{})["result"].(map[string]any)["tools"].([]any) {
		listed := entry.(map[string]any)
		descriptions[listed["name"].(string)] = listed["description"].(string)
	}
	if !strings.Contains(descriptions["search"], "execute") || !strings.Contains(descriptions["search"], "schema") {
		t.Errorf("search's description does not say to read the schema, then execute: %q", descriptions["search"])
	}
	for _, word := range []string{"plan", "steps", "call", "$ref"} {
		if !strings.Contains(descriptions["execute"], word) {
			t.Errorf("execute's description has no %q: %q", word, descriptions["execute"])
		}
	}
}

func TestAnOldToolNameIsUnknownWithThePointer(t *testing.T) {
	served, _ := server(t, true)
	for _, name := range []string{"derived", "session_start", "session_step", "arena_start", "monster_sheet", "no_such"} {
		response := call(t, served, "tools/call", map[string]any{"name": name, "arguments": map[string]any{}})
		failure, ok := response["error"].(map[string]any)
		if !ok {
			t.Fatalf("%s: a call by its old name is an error, got %v", name, response)
		}
		if failure["code"] != float64(invalidParams) {
			t.Errorf("%s: code %v, want %d", name, failure["code"], invalidParams)
		}
		message, _ := failure["message"].(string)
		if !strings.Contains(message, "unknown tool") || !strings.Contains(message, "use `search` to find it, then `execute`") {
			t.Errorf("%s: message %q", name, message)
		}
	}
}

func TestAPlanCannotCallExecuteOrAnUnknownFunction(t *testing.T) {
	served, _ := server(t, false)
	for _, name := range []string{"execute", "no_such"} {
		refused, isError := tool(t, served, "execute", map[string]any{"steps": []any{map[string]any{"id": "x", "call": name}}})
		if !isError || !strings.Contains(toJSON(refused), `step \"x\" calls \"`+name+`\", which is not a function`) {
			t.Errorf("%s: %v (error %v)", name, refused, isError)
		}
	}
}

// A held-session game plays through `execute` alone, in one plan: the session functions mutate, so
// they keep plan order, and the session saves.
func TestAHeldSessionGamePlaysInOnePlan(t *testing.T) {
	served, _ := server(t, false)
	out, isError := tool(t, served, "execute", map[string]any{
		"steps": []any{
			map[string]any{"id": "begin", "call": "session_start", "input": map[string]any{"start": storedActor(t)}},
			map[string]any{"id": "saved", "call": "session_save", "needs": []string{"begin"}},
		},
		"return": []string{"saved"},
	})
	if isError {
		t.Fatalf("plan refused: %v", out)
	}
	outcome := out.(map[string]any)
	for _, id := range []string{"begin", "saved"} {
		if status := outcome["steps"].(map[string]any)[id].(map[string]any)["status"]; status != "done" {
			t.Errorf("step %s is %v: %v", id, status, outcome)
		}
	}
	if outcome["returned"].(map[string]any)["saved"] == nil {
		t.Errorf("the saved session is not returned: %v", outcome)
	}
	if replayed, isError := tool(t, served, "session_replay", map[string]any{}); isError || replayed.(map[string]any)["matches"] != true {
		t.Errorf("the session does not replay: %v", replayed)
	}
}

func TestSearchFindsTheFunctionsBehindTheTwoTools(t *testing.T) {
	served, _ := server(t, false)
	for _, name := range []string{"session_step", "arena_act", "derived", "monster_sheet"} {
		if !hasFunction(t, served, name) {
			t.Errorf("search does not find %s", name)
		}
	}
}
