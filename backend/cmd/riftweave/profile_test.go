package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SETA1609/riftweave-core/backend/contract"
)

// The profile (BE_S25_04, docs/backend/files.md#the-profile): the current character of a single
// player, named by its id in the character list and kept beside it on this device.

const noSuchCharacter = "00000000-0000-4000-8000-000000000000"

// profileOf is the profile a characters current, select, or profile tool returned.
func profileOf(t *testing.T, report map[string]any) map[string]any {
	t.Helper()
	profile, ok := report["profile"].(map[string]any)
	if !ok {
		t.Fatalf("no profile in %v", report)
	}
	return profile
}

// TestTheProfileIsTheCurrentCharacter selects a character, reads it back as current, starts a
// session from it with no actor, and loses the profile when the character is deleted.
func TestTheProfileIsTheCurrentCharacter(t *testing.T) {
	var player device = newDevice(t)
	if code, _, stderr := player.run("", "characters", "current"); code != exitInput || !strings.Contains(stderr, "no profile") {
		t.Fatalf("current with no profile: %d %s", code, stderr)
	}
	if code, _, stderr := player.run(`{"operation":"start"}`, "session"); code != exitInput || !strings.Contains(stderr, "no profile") {
		t.Fatalf("a session with no actor and no profile: %d %s", code, stderr)
	}
	var added map[string]any = reportOf(t, player.must("characters", "import", filesFixtures+"character.riftweave.json", "--name", "Tam"))
	var id string = added["character"].(map[string]any)["id"].(string)
	if code, _, stderr := player.run("", "characters", "select", noSuchCharacter); code != exitInput || !strings.Contains(stderr, "no saved character") {
		t.Fatalf("selecting an unknown id: %d %s", code, stderr)
	}

	var selected map[string]any = profileOf(t, reportOf(t, player.must("characters", "select", id)))
	if selected["character_id"] != id {
		t.Fatalf("select: %v", selected)
	}
	if _, err := time.Parse(time.RFC3339, selected["selected_at"].(string)); err != nil {
		t.Errorf("selected_at is not RFC 3339: %v", selected)
	}
	var current map[string]any = reportOf(t, player.must("characters", "current"))
	if profileOf(t, current)["character_id"] != id || current["character"].(map[string]any)["name"] != "Tam" {
		t.Fatalf("current: %v", current)
	}

	// The file beside the character list has the contract's shape and nothing else.
	content, err := os.ReadFile(filepath.Join(player.environment("RIFTWEAVE_CONFIG_DIR"), "profile.json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored map[string]any = decode(t, string(content)).(map[string]any)
	var fields []string
	for key := range stored {
		fields = append(fields, key)
	}
	slices.Sort(fields)
	if !slices.Equal(fields, []string{"character_id", "selected_at"}) || stored["character_id"] != id {
		t.Errorf("profile.json: %s", content)
	}

	// A session with no actor starts from the profile's character; one with an actor keeps it.
	var started struct {
		Session struct {
			Actor struct {
				Level int `json:"level"`
			} `json:"actor"`
		} `json:"session"`
	}
	if err := json.Unmarshal([]byte(must(t, player, `{"operation":"start"}`, "session")), &started); err != nil || started.Session.Actor.Level != 3 {
		t.Fatalf("a session from the profile: %+v %v", started, err)
	}

	player.must("characters", "unselect")
	if code, _, stderr := player.run("", "characters", "current"); code != exitInput || !strings.Contains(stderr, "no profile") {
		t.Fatalf("current after unselect: %d %s", code, stderr)
	}
	player.must("characters", "unselect") // with none selected, nothing to do

	player.must("characters", "select", id)
	player.must("characters", "delete", id)
	if code, _, stderr := player.run("", "characters", "current"); code != exitInput || !strings.Contains(stderr, "no profile") {
		t.Fatalf("current after deleting the profile's character: %d %s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(player.environment("RIFTWEAVE_CONFIG_DIR"), "profile.json")); err == nil {
		t.Error("deleting the profile's character leaves profile.json")
	}
}

// must runs the CLI with stdin and fails the test on a non-zero exit.
func must(t *testing.T, d device, stdin string, args ...string) string {
	t.Helper()
	code, stdout, stderr := d.run(stdin, args...)
	if code != exitOK {
		t.Fatalf("%v: exit %d: %s", args, code, stderr)
	}
	return stdout
}

// TestTheProfileToolsServeOnStdio is the same flow through `riftweave mcp`.
func TestTheProfileToolsServeOnStdio(t *testing.T) {
	var player device = newDevice(t)
	var added map[string]any = reportOf(t, player.must("characters", "import", filesFixtures+"character.riftweave.json", "--name", "Tam"))
	var id string = added["character"].(map[string]any)["id"].(string)
	var calls = []string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"execute","arguments":{"steps":[{"id":"only","call":"profile_get","input":{}}],"return":["only"]}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"execute","arguments":{"steps":[{"id":"only","call":"session_start","input":{}}],"return":["only"]}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"execute","arguments":{"steps":[{"id":"only","call":"profile_select","input":{"character_id":"` + id + `"}}],"return":["only"]}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"execute","arguments":{"steps":[{"id":"only","call":"profile_get","input":{}}],"return":["only"]}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"execute","arguments":{"steps":[{"id":"only","call":"session_start","input":{}}],"return":["only"]}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"execute","arguments":{"steps":[{"id":"only","call":"profile_clear","input":{}}],"return":["only"]}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"execute","arguments":{"steps":[{"id":"only","call":"profile_get","input":{}}],"return":["only"]}}}`,
	}
	code, stdout, stderr := player.run(strings.Join(calls, "\n")+"\n", "mcp")
	if code != exitOK || stderr != "" {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var results []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		var response map[string]any = decode(t, line).(map[string]any)
		result, ok := response["result"].(map[string]any)
		if !ok {
			t.Fatalf("no result: %s", line)
		}
		results = append(results, result)
	}
	if len(results) != len(calls) {
		t.Fatalf("want %d answers, got %d", len(calls), len(results))
	}
	// Each call is a one-step plan through `execute`: the step holds the function's result, or its
	// refusal's words as {"error": ...}; failed says whether the step failed.
	var step = func(index int) map[string]any {
		return results[index]["structuredContent"].(map[string]any)["steps"].(map[string]any)["only"].(map[string]any)
	}
	var content = func(index int) map[string]any {
		if step(index)["status"] != "done" {
			return map[string]any{"error": step(index)["error"]}
		}
		return step(index)["result"].(map[string]any)
	}
	var failed = func(index int) bool { return step(index)["status"] != "done" }
	if content(0)["profile"] != nil || failed(0) {
		t.Errorf("profile_get with none: %v", results[0])
	}
	if !failed(1) || !strings.Contains(content(1)["error"].(string), "no profile") {
		t.Errorf("session_start with no start and no profile: %v", results[1])
	}
	if profileOf(t, content(2))["character_id"] != id || profileOf(t, content(3))["character_id"] != id || content(3)["character"].(map[string]any)["name"] != "Tam" {
		t.Errorf("profile_select then profile_get: %v %v", results[2], results[3])
	}
	if failed(4) || content(4)["actor"].(map[string]any)["level"] != float64(3) {
		t.Errorf("session_start from the profile: %v", results[4])
	}
	if content(6)["profile"] != nil {
		t.Errorf("profile_get after profile_clear: %v", results[6])
	}
}

// TestTheProfileShapeIsInTheContract is common.json#/definitions/profile, the one shape both apps keep.
func TestTheProfileShapeIsInTheContract(t *testing.T) {
	content, err := fs.ReadFile(contract.Files, "common.json")
	if err != nil {
		t.Fatal(err)
	}
	var common struct {
		Definitions map[string]json.RawMessage `json:"definitions"`
	}
	if err := json.Unmarshal(content, &common); err != nil {
		t.Fatal(err)
	}
	raw, ok := common.Definitions["profile"]
	if !ok {
		t.Fatal("common.json has no profile definition")
	}
	var profile struct {
		Required             []string       `json:"required"`
		Properties           map[string]any `json:"properties"`
		AdditionalProperties *bool          `json:"additionalProperties"`
	}
	if err := json.Unmarshal(raw, &profile); err != nil {
		t.Fatal(err)
	}
	slices.Sort(profile.Required)
	if !slices.Equal(profile.Required, []string{"character_id", "selected_at"}) || len(profile.Properties) != 2 || profile.AdditionalProperties == nil || *profile.AdditionalProperties {
		t.Errorf("profile: %+v", profile)
	}
}
