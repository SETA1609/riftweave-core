package core

import (
	"encoding/json"
	"reflect"
	"testing"
)

// BE_S25_09: a finished character's session counts the creation perks' modifiers on its
// attributes, so its derived maxima are the check's, and its resources never pass them.
func TestASessionOfAFinishedCharacterHasTheCheckedMaxima(t *testing.T) {
	var opened *Core = open(t)
	var draft = map[string]any{
		"name": "T", "sex": "female", "race": "core:race/human", "background": "core:background/scout",
		"creation_perks": []string{"core:feature/gifted"},
		"tag_skills":     []string{"core:skill/blades", "core:skill/blunt", "core:skill/piercing", "core:skill/unarmed"},
		"points":         map[string]int{"str": 3, "end": 3, "agi": 2, "wil": 2},
	}
	var run = func(command string, input map[string]any) map[string]any {
		t.Helper()
		body, _ := json.Marshal(input)
		out, err := opened.Run(command, body)
		if err != nil {
			t.Fatalf("%s: %v: %s", command, err, out)
		}
		var result map[string]any
		if err := json.Unmarshal(out, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	var checked = run("creation", map[string]any{"operation": "check", "draft": draft})["derived"]
	var finished = run("creation", map[string]any{"operation": "finish", "draft": draft})["actor"]
	var session = run("session", map[string]any{"operation": "start", "start": finished})["session"]
	var stepped = run("session", map[string]any{"operation": "step", "session": session, "step": map[string]any{"command": "derived", "input": map[string]any{}}})["result"].(map[string]any)
	var resources = finished.(map[string]any)["resources"].(map[string]any)
	for _, pool := range []string{"hp", "mp", "sp", "ap"} {
		if stepped[pool] != checked.(map[string]any)[pool] {
			t.Errorf("%s: the session's maximum is %v, the check's is %v", pool, stepped[pool], checked.(map[string]any)[pool])
		}
		if !reflect.DeepEqual(resources[pool], stepped[pool]) {
			t.Errorf("%s: the stored resource is %v, the session's maximum %v", pool, resources[pool], stepped[pool])
		}
	}
}
