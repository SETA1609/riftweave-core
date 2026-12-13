package core

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
)

// The game log (BE_S30_01): ruleset/tests/session_log.json (Go only: Python has no session reference) plays each vector's steps in a
// new session, then reads `session log` with its filter and compares the entries.

func runLogVectors(t *testing.T, path string) {
	t.Helper()
	opened := open(t)
	vectors := readJSON(t, path).([]any)
	if len(vectors) == 0 {
		t.Fatalf("%s holds no vectors", path)
	}
	for _, raw := range vectors {
		vector := raw.(map[string]any)
		name := vector["name"].(string)
		t.Run(name, func(t *testing.T) {
			var session any = sessionCall(t, opened, map[string]any{"operation": "start", "start": startingActor()})["session"]
			for _, step := range vector["steps"].([]any) {
				session = sessionCall(t, opened, map[string]any{"operation": "step", "session": session, "step": step})["session"]
			}
			call := map[string]any{"operation": "log", "session": session}
			if filter, given := vector["filter"]; given {
				call["log_filter"] = filter
			}
			answer := sessionCall(t, opened, call)
			got, present := answer["entries"]
			if !present {
				t.Fatalf("no entries in %v", answer)
			}
			if !reflect.DeepEqual(got, vector["expect"]) {
				gotJSON, _ := json.MarshalIndent(got, "", "  ")
				wantJSON, _ := json.MarshalIndent(vector["expect"], "", "  ")
				t.Errorf("entries:\n%s\nwant:\n%s", gotJSON, wantJSON)
			}
		})
	}
}

func TestTheGameLogMatchesItsVectors(t *testing.T) {
	runLogVectors(t, filepath.Join(repo, "ruleset", "tests", "session_log.json"))
}

func TestReadingTheLogChangesNothing(t *testing.T) {
	opened := open(t)
	var session any = sessionCall(t, opened, map[string]any{"operation": "start", "start": startingActor()})["session"]
	session = sessionCall(t, opened, map[string]any{"operation": "step", "session": session, "step": map[string]any{
		"command": "casting", "input": map[string]any{"spell": "fire_bolt", "caster": map[string]any{}, "roll": 30}}})["session"]
	answer := sessionCall(t, opened, map[string]any{"operation": "log", "session": session})
	if !reflect.DeepEqual(answer["session"], session) {
		t.Errorf("the log changed the session:\n%v\nwas\n%v", answer["session"], session)
	}
	if entries := answer["entries"].([]any); len(entries) != 1 {
		t.Errorf("entries: %v", entries)
	}
}

func TestALogFilterWithAnUnknownKindIsBadInput(t *testing.T) {
	opened := open(t)
	session := sessionCall(t, opened, map[string]any{"operation": "start", "start": startingActor()})["session"]
	if entries := sessionCall(t, opened, map[string]any{"operation": "log", "session": session, "log_filter": map[string]any{"kind": "attack"}})["entries"]; !reflect.DeepEqual(entries, []any{}) {
		t.Errorf("a known kind on an empty log: %v, want []", entries)
	}
	body, _ := json.Marshal(map[string]any{"operation": "log", "session": session, "log_filter": map[string]any{"kind": "dance"}})
	if _, err := opened.Run("session", body); err == nil {
		t.Error("a filter on an unknown kind ran")
	}
}
