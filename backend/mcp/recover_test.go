package mcp

import (
	"testing"

	"github.com/SETA1609/riftweave-core/backend/core"
)

// BE_S08_43 (review R-001, R-002): a panic in a handler is an error result, never the end of the
// server; a null combatant is refused with words.

func panickingServer(t *testing.T) *Server {
	t.Helper()
	opened, err := core.Open(dataDirectory)
	if err != nil {
		t.Fatal(err)
	}
	run := func(name string, input []byte) ([]byte, error) {
		if name == "derived" {
			panic("assignment to entry in nil map")
		}
		return opened.Run(name, input)
	}
	served, err := New(run, schemaPath, false)
	if err != nil {
		t.Fatal(err)
	}
	return served
}

func TestAPanicInAHandlerIsAnErrorResultAndTheServerAnswersTheNextCall(t *testing.T) {
	served := panickingServer(t)
	result, isError := tool(t, served, "derived", map[string]any{})
	if !isError {
		t.Fatalf("a panicking handler must be an error, got %v", result)
	}
	if _, isError := tool(t, served, "session_save", map[string]any{}); !isError {
		t.Fatal("session_save with no session held must still answer its own error")
	}
	if _, isError := rawTool(t, served, "search", map[string]any{"pattern": "derived"}); isError {
		t.Fatal("search must still answer after a panic")
	}
}

func TestAPanicOutsideThePlanIsAnErrorResultToo(t *testing.T) {
	served := panickingServer(t)
	// session_start is a server tool, not a plan step; a null start must not end the server.
	tool(t, served, "session_start", map[string]any{"start": nil})
	if _, isError := rawTool(t, served, "search", map[string]any{"pattern": "derived"}); isError {
		t.Fatal("search must still answer")
	}
}

func TestASessionStepWithANullInputAnswersAndTheServerStaysUp(t *testing.T) {
	served, _ := server(t, false)
	if _, isError := tool(t, served, "session_start", map[string]any{"start": storedActor(t)}); isError {
		t.Fatal("session_start failed")
	}
	result, isError := tool(t, served, "session_step", map[string]any{"step": map[string]any{"command": "derived", "input": nil}})
	if isError {
		t.Fatalf("a null input runs as {}: %v", result)
	}
	if _, ok := result.(map[string]any)["actor"]; !ok {
		t.Fatalf("no actor in %v", result)
	}
}

func TestArenaStartWithANullCombatantIsRefusedWithWords(t *testing.T) {
	served, _ := server(t, false)
	if _, isError := tool(t, served, "session_start", map[string]any{"start": storedActor(t)}); isError {
		t.Fatal("session_start failed")
	}
	combatants := append(fighters(t, "manual", "auto"), nil)
	result, isError := tool(t, served, "arena_start", map[string]any{"seed": 7, "control": "auto", "combatants": combatants})
	if !isError {
		t.Fatalf("a null combatant must be refused, got %v", result)
	}
	if _, isError := rawTool(t, served, "search", map[string]any{"pattern": "arena"}); isError {
		t.Fatal("search must still answer")
	}
}
