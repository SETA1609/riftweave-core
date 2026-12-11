package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The agent CLI builds, edits, lists, exports, and imports a GM's own monster (BE_S20_03).
func TestTheMonsterCommandsRoundTripAMonsterFile(t *testing.T) {
	gm := newDevice(t)
	made := reportOf(t, gm.must("monster", "new", "pit_brute", "--from", "core:creature_type/humanoid"))
	if made["sheet"] == nil {
		t.Fatalf("monster new shows the stat block: %v", made)
	}
	var row = `{"key": "pit_brute", "base": "core:creature_type/humanoid", "overrides": {"label": "Pit Brute",
		"description": "Fights for coin in the pits.", "level": 6, "attributes": {"str": 14, "end": 13}}}`
	code, stdout, stderr := gm.run(row, "monster", "edit")
	if code != exitOK || reportOf(t, stdout)["sheet"] == nil {
		t.Fatalf("monster edit: exit %d %s %s", code, stdout, stderr)
	}
	code, _, stderr = gm.run(strings.Replace(row, "humanoid", "no_such_type", 1), "monster", "edit")
	if code != exitRule || !strings.Contains(stderr, "no_such_type") {
		t.Fatalf("a monster with problems is refused with them: exit %d %s", code, stderr)
	}
	var listed []map[string]any
	if err := json.Unmarshal([]byte(gm.must("monster", "list")), &listed); err != nil || len(listed) != 1 || listed[0]["label"] != "Pit Brute" {
		t.Fatalf("monster list: %v %v", listed, err)
	}
	var file string = filepath.Join(t.TempDir(), "pit_brute.riftweave.json")
	if err := os.WriteFile(file, []byte(gm.must("monster", "export", "pit_brute")), 0o600); err != nil {
		t.Fatal(err)
	}
	other := newDevice(t)
	other.must("monster", "import", file)
	if shown := reportOf(t, other.must("monster", "show", "pit_brute")); shown["monster"].(map[string]any)["key"] != "pit_brute" {
		t.Fatalf("monster show after import: %v", shown)
	}
}
