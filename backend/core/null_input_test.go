package core

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// BE_S08_43 (review R-001, R-003): a step whose input is null runs as {}; a non-object input is
// refused as bad input; neither panics.

func stepBody(session any, command string, input any) []byte {
	body, _ := json.Marshal(map[string]any{"operation": "step", "session": session, "step": map[string]any{"command": command, "input": input}})
	return body
}

// noPanic runs f and fails the test if it panics.
func noPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Errorf("%s panicked: %v", what, recovered)
		}
	}()
	f()
}

func TestANullInputRunsAsAnEmptyObjectForAnActorCommand(t *testing.T) {
	opened := open(t)
	session := startedSession(t, opened)
	noPanic(t, "derived with a null input", func() {
		out, err := opened.Run("session", stepBody(session, "derived", nil))
		if err != nil {
			t.Fatalf("derived with a null input: %v: %s", err, out)
		}
		var result map[string]any
		if err := json.Unmarshal(out, &result); err != nil {
			t.Fatal(err)
		}
		if _, ok := result["result"]; !ok {
			t.Errorf("no result in %v", result)
		}
	})
}

func TestANullInputDoesNotPanicForAStatefulCommand(t *testing.T) {
	opened := open(t)
	session := startedSession(t, opened)
	for _, command := range []string{"encounter", "arena", "bestiary", "conditions", "combat"} {
		noPanic(t, command+" with a null input", func() {
			_, err := opened.Run("session", stepBody(session, command, nil))
			if err != nil && !errors.Is(err, ErrInput) && !errors.Is(err, ErrRule) {
				t.Errorf("%s: want a result, bad input or a rule error, got %v", command, err)
			}
			if err != nil && strings.Contains(err.Error(), "nil map") {
				t.Errorf("%s: %v", command, err)
			}
		})
	}
}

func TestAnInputThatIsNotAnObjectIsBadInput(t *testing.T) {
	opened := open(t)
	session := startedSession(t, opened)
	for _, input := range []any{3, "text", []any{1}} {
		noPanic(t, "a non-object input", func() {
			if _, err := opened.Run("session", stepBody(session, "derived", input)); !errors.Is(err, ErrInput) {
				t.Errorf("input %v: want bad input, got %v", input, err)
			}
		})
	}
}

func TestASavedLogWithANullInputReplays(t *testing.T) {
	opened := open(t)
	session := startedSession(t, opened)
	answer := sessionCall(t, opened, map[string]any{"operation": "step", "session": session, "step": map[string]any{"command": "derived", "input": nil}})
	noPanic(t, "replay", func() {
		body, _ := json.Marshal(map[string]any{"operation": "replay", "session": answer["session"]})
		if out, err := opened.Run("session", body); err != nil {
			t.Errorf("replay: %v: %s", err, out)
		}
	})
}

func TestDevAttributeOnAnActorWithNoAttributes(t *testing.T) {
	opened := devCore(t)
	start := startingActor()
	delete(start, "attributes")
	session := sessionCall(t, opened, map[string]any{"operation": "start", "start": start})["session"]
	noPanic(t, "dev attribute", func() {
		result := dev(t, opened, session, map[string]any{"operation": "attribute", "key": "str", "set": 7})
		actor := result["session"].(map[string]any)["actor"].(map[string]any)
		if got := actor["attributes"].(map[string]any)["str"]; got != float64(7) {
			t.Errorf("str = %v, want 7", got)
		}
	})
}
