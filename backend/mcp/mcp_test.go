package mcp

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/files"
	"github.com/SETA1609/riftweave-core/backend/cmd/riftweave/monsters"
	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/internal/registry"
)

// The MCP server is checked against the same vectors as the core and the agent CLI
// (docs/backend/mcp.md#checks).

const repo = "../.."

var (
	dataDirectory = filepath.Join(repo, "ruleset", "data")
	schemaPath    = filepath.Join(repo, "ruleset", "schemas", "schema.json")
)

func server(t *testing.T, dev bool) (*Server, *core.Core) {
	t.Helper()
	opened, err := core.Open(dataDirectory)
	if err != nil {
		t.Fatal(err)
	}
	if dev {
		opened.EnableDev()
	}
	served, err := New(opened.Run, schemaPath, dev)
	if err != nil {
		t.Fatal(err)
	}
	return served, opened
}

// call sends one request and returns the decoded response.
func call(t *testing.T, served *Server, method string, params any) map[string]any {
	t.Helper()
	request, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	var response map[string]any
	if err := json.Unmarshal(served.Handle(request), &response); err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	return response
}

// rawTool calls one listed tool with tools/call and returns its structured result and whether it is
// an error.
func rawTool(t *testing.T, served *Server, name string, arguments any) (any, bool) {
	t.Helper()
	response := call(t, served, "tools/call", map[string]any{"name": name, "arguments": arguments})
	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatalf("%s: no result in %v", name, response)
	}
	content := result["content"].([]any)[0].(map[string]any)
	var text any
	if err := json.Unmarshal([]byte(content["text"].(string)), &text); err != nil {
		t.Fatalf("%s: text is not JSON: %v", name, err)
	}
	if !reflect.DeepEqual(text, result["structuredContent"]) {
		t.Fatalf("%s: text %v and structuredContent %v differ", name, text, result["structuredContent"])
	}
	isError, _ := result["isError"].(bool)
	return text, isError
}

// tool runs one function the way an agent does (BE_S32_10): a one-step plan through `execute`.
// It returns the step's result and false, or, when the step failed or the plan was refused,
// {"error": words} and true. `search` and `execute` themselves are called directly.
func tool(t *testing.T, served *Server, name string, arguments any) (any, bool) {
	t.Helper()
	if name == "search" || name == "execute" {
		return rawTool(t, served, name, arguments)
	}
	if arguments == nil {
		arguments = map[string]any{}
	}
	out, refused := rawTool(t, served, "execute", map[string]any{
		"steps":  []any{map[string]any{"id": "only", "call": name, "input": arguments}},
		"return": []string{"only"},
	})
	if refused {
		return out, true
	}
	step := out.(map[string]any)["steps"].(map[string]any)["only"].(map[string]any)
	if step["status"] == "done" {
		return step["result"], false
	}
	return map[string]any{"error": step["error"]}, true
}

// listedNames is the names tools/list shows.
func listedNames(t *testing.T, served *Server) []string {
	t.Helper()
	var names []string
	for _, entry := range call(t, served, "tools/list", map[string]any{})["result"].(map[string]any)["tools"].([]any) {
		names = append(names, entry.(map[string]any)["name"].(string))
	}
	return names
}

// hasFunction is whether `search` finds a function of exactly this name.
func hasFunction(t *testing.T, served *Server, name string) bool {
	t.Helper()
	found, isError := rawTool(t, served, "search", map[string]any{"pattern": name, "limit": 50, "detail": "names"})
	if isError {
		t.Fatalf("search %q: %v", name, found)
	}
	for _, match := range found.(map[string]any)["matches"].([]any) {
		if match.(map[string]any)["name"] == name {
			return true
		}
	}
	return false
}

func TestInitializeAndPing(t *testing.T) {
	served, _ := server(t, false)
	result := call(t, served, "initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "test", "version": "0"}})["result"].(map[string]any)
	if result["protocolVersion"] != "2025-06-18" {
		t.Fatalf("protocolVersion %v", result["protocolVersion"])
	}
	if _, ok := result["capabilities"].(map[string]any)["tools"]; !ok {
		t.Fatal("no tools capability")
	}
	if served.Handle([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)) != nil {
		t.Fatal("a notification has no answer")
	}
	if pong := call(t, served, "ping", nil); !reflect.DeepEqual(pong["result"], map[string]any{}) {
		t.Fatalf("ping %v", pong)
	}
}

func TestJSONRPCErrors(t *testing.T) {
	served, _ := server(t, false)
	for _, check := range []struct {
		line string
		code float64
	}{
		{`not json`, -32700},
		{`{"jsonrpc":"2.0","id":1,"method":"no/such"}`, -32601},
		{`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"derived","arguments":[]}}`, -32602},
	} {
		var response map[string]any
		if err := json.Unmarshal(served.Handle([]byte(check.line)), &response); err != nil {
			t.Fatal(err)
		}
		if code := response["error"].(map[string]any)["code"]; code != check.code {
			t.Fatalf("%s: code %v, want %v", check.line, code, check.code)
		}
	}
}

func TestEveryContractCommandIsAToolWithAStandaloneSchema(t *testing.T) {
	served, _ := server(t, false)
	for _, command := range core.Commands() {
		if command == "dev" {
			continue
		}
		if !hasFunction(t, served, command) && command != "execute" && command != "search" {
			t.Errorf("no function for %s", command)
		}
	}
	for _, entry := range call(t, served, "tools/list", map[string]any{})["result"].(map[string]any)["tools"].([]any) {
		var schema map[string]any = entry.(map[string]any)["inputSchema"].(map[string]any)
		if schema["type"] != "object" {
			t.Errorf("%v: inputSchema type %v", entry.(map[string]any)["name"], schema["type"])
		}
		defs, _ := schema["$defs"].(map[string]any)
		var walk func(node any)
		walk = func(node any) {
			switch value := node.(type) {
			case map[string]any:
				if reference, ok := value["$ref"].(string); ok {
					name, local := strings.CutPrefix(reference, "#/$defs/")
					if _, found := defs[name]; !local || !found {
						t.Errorf("%v: $ref %q does not stand alone", entry.(map[string]any)["name"], reference)
					}
				}
				for _, child := range value {
					walk(child)
				}
			case []any:
				for _, child := range value {
					walk(child)
				}
			}
		}
		walk(schema)
	}
}

func TestEveryVectorThroughTools(t *testing.T) {
	served, opened := server(t, false)
	files, err := filepath.Glob(filepath.Join(repo, "ruleset", "tests", "vectors", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no vector files: %v", err)
	}
	var count int
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var vectors []map[string]any
		if err := json.Unmarshal(content, &vectors); err != nil {
			var single map[string]any
			if json.Unmarshal(content, &single) != nil {
				t.Fatalf("%s: %v", file, err)
			}
			vectors = []map[string]any{single}
		}
		var stem string = strings.TrimSuffix(filepath.Base(file), ".json")
		for _, vector := range vectors {
			function, ok := vector["function"].(string)
			if !ok {
				function = stem
			}
			var input map[string]any = map[string]any{}
			for key, value := range vector {
				if key != "name" && key != "function" && key != "expect" {
					input[key] = value
				}
			}
			body, _ := json.Marshal(input)
			want, coreErr := opened.Run(function, body)
			if coreErr != nil && !errors.Is(coreErr, core.ErrRule) {
				t.Fatalf("%s %v: core: %v", stem, vector["name"], coreErr)
			}
			got, isError := tool(t, served, function, input)
			var wanted any
			_ = json.Unmarshal(want, &wanted)
			if coreErr != nil {
				// A refusal comes through `execute` as a failed step holding the refusal's words.
				if _, words := got.(map[string]any)["error"].(string); !isError || !words {
					t.Errorf("%s %v: core refuses with %s, execute gave %v (error %v)", stem, vector["name"], want, got, isError)
				}
				count++
				continue
			}
			if !reflect.DeepEqual(got, wanted) || isError {
				t.Errorf("%s %v: tool %v (error %v), core %s", stem, vector["name"], got, isError, want)
			}
			count++
		}
	}
	t.Logf("%d vectors through execute", count)
}

func storedActor(t *testing.T) map[string]any {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repo, "ruleset", "tests", "vectors", "stored_actor.json"))
	if err != nil {
		t.Fatal(err)
	}
	var vectors []map[string]any
	if err := json.Unmarshal(content, &vectors); err != nil {
		t.Fatal(err)
	}
	return vectors[0]["actor"].(map[string]any)
}

func TestASessionPersistsAcrossCallsAndSavesAsTheSessionCommandDoes(t *testing.T) {
	served, opened := server(t, false)
	if _, isError := tool(t, served, "session_save", map[string]any{}); !isError {
		t.Fatal("session_save with no session held must be an error")
	}
	actor := storedActor(t)
	steps := []map[string]any{
		{"command": "derived", "input": map[string]any{}},
		{"command": "rest", "input": map[string]any{"occasion": "long_rest"}},
	}
	if _, isError := tool(t, served, "session_start", map[string]any{"start": actor}); isError {
		t.Fatal("session_start failed")
	}
	for _, step := range steps {
		result, isError := tool(t, served, "session_step", map[string]any{"step": step})
		if isError {
			t.Fatalf("session_step %v: %v", step["command"], result)
		}
		if _, ok := result.(map[string]any)["actor"]; !ok {
			t.Fatalf("session_step returns no actor: %v", result)
		}
	}
	saved, _ := tool(t, served, "session_save", map[string]any{})

	// The same run through the session command, as the agent CLI makes it.
	body, _ := json.Marshal(map[string]any{"operation": "start", "start": actor})
	output, err := opened.Run("session", body)
	if err != nil {
		t.Fatal(err)
	}
	var held map[string]any
	_ = json.Unmarshal(output, &held)
	for _, step := range steps {
		body, _ := json.Marshal(map[string]any{"operation": "step", "session": held["session"], "step": step})
		output, err := opened.Run("session", body)
		if err != nil {
			t.Fatal(err)
		}
		_ = json.Unmarshal(output, &held)
	}
	if !reflect.DeepEqual(saved, held["session"]) {
		t.Fatalf("saved %v, session command %v", saved, held["session"])
	}

	replayed, _ := tool(t, served, "session_replay", map[string]any{})
	if replayed.(map[string]any)["matches"] != true {
		t.Fatalf("replay %v", replayed)
	}
	fresh, _ := server(t, false)
	if _, isError := tool(t, fresh, "session_load", map[string]any{"session": saved}); isError {
		t.Fatal("session_load failed")
	}
	if again, _ := tool(t, fresh, "session_save", map[string]any{}); !reflect.DeepEqual(again, saved) {
		t.Fatal("a loaded session saves to the JSON it was loaded from")
	}
}

func TestDevToolsOnlyWithDev(t *testing.T) {
	plain, _ := server(t, false)
	for _, name := range []string{"dev", "session_dev"} {
		if hasFunction(t, plain, name) {
			t.Errorf("%s is listed without --dev", name)
		}
	}
	if _, isError := tool(t, plain, "session_dev", map[string]any{}); !isError {
		t.Error("calling session_dev without --dev is refused: it is not a function")
	}
	dev, _ := server(t, true)
	for _, name := range []string{"dev", "session_dev"} {
		if !hasFunction(t, dev, name) {
			t.Errorf("%s is not listed with --dev", name)
		}
	}
	if _, isError := tool(t, dev, "session_start", map[string]any{"start": storedActor(t)}); isError {
		t.Fatal("session_start failed")
	}
	result, isError := tool(t, dev, "session_dev", map[string]any{"operation": "level", "set": 5})
	if isError {
		t.Fatalf("session_dev: %v", result)
	}
	if level := result.(map[string]any)["actor"].(map[string]any)["level"]; level != float64(5) {
		t.Fatalf("level %v after a dev level 5", level)
	}
}

// fakeProfiles is a profile store holding one character's actor (BE_S25_04).
type fakeProfiles struct{ actor json.RawMessage }

func (fake fakeProfiles) Get() (json.RawMessage, error) {
	return json.RawMessage(`{"profile":{"character_id":"c","selected_at":"2026-11-29T00:00:00Z"}}`), nil
}
func (fake fakeProfiles) Select(id string) (json.RawMessage, error) {
	return json.RawMessage(`{"profile":{"character_id":"` + id + `","selected_at":"2026-11-29T00:00:00Z"}}`), nil
}
func (fake fakeProfiles) Clear() (json.RawMessage, error) {
	return json.RawMessage(`{"profile":null}`), nil
}
func (fake fakeProfiles) Actor() (json.RawMessage, error) { return fake.actor, nil }

// TestTheProfileToolsOnlyWithAProfileStore: without one (the HTTP server's core) there is no
// profile, and session_start needs its start; with one, session_start may leave it out.
func TestTheProfileToolsOnlyWithAProfileStore(t *testing.T) {
	plain, _ := server(t, false)
	for _, name := range ProfileTools {
		if hasFunction(t, plain, name) {
			t.Errorf("%s is listed with no profile store", name)
		}
	}
	served, _ := server(t, false)
	actor, _ := json.Marshal(storedActor(t))
	served.UseProfiles(fakeProfiles{actor: actor})
	for _, name := range ProfileTools {
		if !hasFunction(t, served, name) {
			t.Errorf("%s is not listed with a profile store", name)
		}
	}
	selected, isError := tool(t, served, "profile_select", map[string]any{"character_id": "abc"})
	if isError || selected.(map[string]any)["profile"].(map[string]any)["character_id"] != "abc" {
		t.Errorf("profile_select: %v", selected)
	}
	started, isError := tool(t, served, "session_start", map[string]any{})
	if isError || started.(map[string]any)["actor"] == nil {
		t.Fatalf("session_start from the profile: %v", started)
	}
}

func TestThePrintToolRefusesAndPrintsACustomMonster(t *testing.T) {
	served, _ := server(t, false)
	row := map[string]any{"key": "gate_captain", "base": "core:creature_type/humanoid",
		"overrides": map[string]any{"label": "Gate Captain", "description": "Holds the north gate.", "level": 8}}
	page, isError := tool(t, served, "print", map[string]any{"kind": "monster", "custom": row})
	if isError || !strings.Contains(page.(map[string]any)["html"].(string), "Gate Captain") {
		t.Fatalf("print: %v %v", isError, page)
	}
	row["base"] = "core:creature_type/no_such_type"
	if refused, isError := tool(t, served, "print", map[string]any{"kind": "monster", "custom": row}); !isError {
		t.Errorf("a monster with problems is refused: %v", refused)
	}
}

// An agent plays a turn through the action menu (BE_S08_15): the menu at 5 AP, an attack that
// spends the loadout's attack AP, then the menu at the AP left, where the full attack is out for ap.
func TestTheActionMenuWalksATurn(t *testing.T) {
	served, _ := server(t, false)
	var loadout = map[string]any{"main": "one_handed", "off": "empty", "main_skill": "core:skill/blades"}
	var actor = map[string]any{"attributes": map[string]any{"agi": 5}, "perks": []any{}, "spells": []any{}, "flags": []any{}}
	entry := func(menu any, key string) map[string]any {
		t.Helper()
		for _, raw := range menu.(map[string]any)["entries"].([]any) {
			if row := raw.(map[string]any); row["key"] == key {
				return row
			}
		}
		t.Fatalf("no %s entry in %v", key, menu)
		return nil
	}
	menu, isError := tool(t, served, "action_menu", map[string]any{"actor": actor, "loadout": loadout, "ap": 5, "turn_start": true})
	if isError {
		t.Fatalf("action_menu: %v", menu)
	}
	if full := entry(menu, "full_attack"); full["available"] != true {
		t.Fatalf("at 5 AP the full attack is available: %v", full)
	}
	var attackAP float64 = entry(menu, "attack")["ap"].(float64)
	struck, isError := tool(t, served, "attack_sequence", map[string]any{
		"action": "attack", "loadout": loadout, "ap": 5,
		"attacker": map[string]any{"skill": 60, "attributes": map[string]any{"lck": 0}},
		"foes":     []any{map[string]any{"evasion_skill": 20, "armor_dr": 2, "hp": 30}},
		"damage":   map[string]any{"type": "slashing"}, "rolls": []any{map[string]any{"attack": 30, "damage": 6}},
	})
	if isError {
		t.Fatalf("attack_sequence: %v", struck)
	}
	var spent float64 = struck.(map[string]any)["ap"].(float64)
	if spent != attackAP {
		t.Fatalf("the attack spent %v AP, the menu said %v", spent, attackAP)
	}
	menu, isError = tool(t, served, "action_menu", map[string]any{"actor": actor, "loadout": loadout, "ap": 5 - spent})
	if isError {
		t.Fatalf("action_menu: %v", menu)
	}
	if full := entry(menu, "full_attack"); full["available"] != false || full["why"] != "ap" {
		t.Fatalf("after the attack the full attack is out for ap: %v", full)
	}
	if held := menu.(map[string]any)["end_turn"].(map[string]any)["held"]; held != 5-spent {
		t.Fatalf("end_turn.held is %v, want %v", held, 5-spent)
	}
}

// A GM builds a monster past every player limit with the monster tools, saves it, lists it, and
// its stat block is monster_sheet's; a monster with problems is refused with them (BE_S20_03).
func TestTheMonsterToolsBuildSaveAndListACustomMonster(t *testing.T) {
	plain, _ := server(t, false)
	for _, name := range MonsterTools {
		if hasFunction(t, plain, name) {
			t.Errorf("%s is listed with no monster list", name)
		}
	}
	served, opened := server(t, false)
	served.UseMonsters(monsters.Tools{Library: monsters.Library{Directory: t.TempDir(), Core: opened, RulesVersion: core.RulesVersion,
		Checker: files.Checker{Run: opened.Run, Schemas: os.DirFS(filepath.Join(repo, "ruleset", "schemas"))}}})
	if made, isError := tool(t, served, "monster_new", map[string]any{"key": "pit_brute", "from": "core:creature_type/humanoid"}); isError {
		t.Fatalf("monster_new: %v", made)
	}
	row := map[string]any{"key": "pit_brute", "base": "core:creature_type/humanoid", "overrides": map[string]any{
		"label": "Pit Brute", "description": "Fights for coin in the pits.", "level": 6, "role": "boss",
		"attributes": map[string]any{"str": 14, "end": 13, "agi": 11},
		"perks":      []any{map[string]any{"perk": "core:feature/hardened_hide", "rank": 3}},
	}}
	saved, isError := tool(t, served, "monster_save", map[string]any{"monster": row})
	if isError {
		t.Fatalf("monster_save: %v", saved)
	}
	composed := saved.(map[string]any)["composed"].(map[string]any)
	block := saved.(map[string]any)["sheet"].(map[string]any)
	var read []any
	for key := range block["skills"].(map[string]any) {
		read = append(read, key)
	}
	sheet, isError := tool(t, served, "monster_sheet", map[string]any{"monster": map[string]any{
		"attributes": composed["attributes"], "skills": composed["skills"], "level": composed["level"],
		"role": composed["role"], "perks": composed["perks"], "maneuvers": composed["maneuvers"],
	}, "read_skills": read})
	if isError || !reflect.DeepEqual(sheet, block) {
		t.Fatalf("the stat block is %v, monster_sheet gives %v", block, sheet)
	}
	listed, _ := tool(t, served, "monster_list", map[string]any{})
	if entries := listed.(map[string]any)["monsters"].([]any); len(entries) != 1 || entries[0].(map[string]any)["key"] != "pit_brute" {
		t.Fatalf("monster_list: %v", listed)
	}
	row["overrides"].(map[string]any)["perks"] = []any{map[string]any{"perk": "core:feature/no_such_perk"}}
	if refused, isError := tool(t, served, "monster_save", map[string]any{"monster": row}); !isError || !strings.Contains(refused.(map[string]any)["error"].(string), "no_such_perk") {
		t.Fatalf("a monster with problems is refused with them: %v", refused)
	}
	exported, isError := tool(t, served, "monster_export", map[string]any{"key": "pit_brute"})
	if isError || exported.(map[string]any)["riftweave"] != "monster" {
		t.Fatalf("monster_export: %v", exported)
	}
}

// An agent picks a custom monster's templates and its base through the tools, and monster_options
// lists the same choices the library does (BE_S20_12).
func TestTheMonsterToolsTakeTemplatesAndABaseAndListTheOptions(t *testing.T) {
	served, opened := server(t, false)
	served.UseMonsters(monsters.Tools{Library: monsters.Library{Directory: t.TempDir(), Core: opened, RulesVersion: core.RulesVersion,
		Checker: files.Checker{Run: opened.Run, Schemas: os.DirFS(filepath.Join(repo, "ruleset", "schemas"))}}})
	made, isError := tool(t, served, "monster_new", map[string]any{"key": "ember_wolf", "from": "core:monster/wolf",
		"templates": []any{"core:template/fire", "power=elder"}, "overrides": map[string]any{"label": "Ember Wolf"}})
	if isError {
		t.Fatalf("monster_new with templates: %v", made)
	}
	if sources := made.(map[string]any)["sources"].(map[string]any); sources["label"] != "overridden" || sources["resist"] != "templated" {
		t.Fatalf("where each field came from: %v", sources)
	}
	if _, isError := tool(t, served, "monster_new", map[string]any{"key": "alpha_ember", "from": "custom:monster/ember_wolf"}); isError {
		t.Fatal("a custom monster is a base")
	}
	options, isError := tool(t, served, "monster_options", map[string]any{"from": "custom:monster/ember_wolf"})
	if isError || options.(map[string]any)["filled"].(map[string]any)["element"] != "fire" {
		t.Fatalf("monster_options: %v", options)
	}
	if refused, isError := tool(t, served, "monster_new", map[string]any{"key": "two_fires", "from": "custom:monster/ember_wolf", "templates": []any{"element=frost"}}); !isError {
		t.Fatalf("a second element template is refused: %v", refused)
	}
}

// The GM grants a template in a session and takes it off again (BE_S20_08): the sheet changes while
// it is held and is the one before once it comes off; a player's take by the rules is refused.
func TestATemplateComesOnAndOffInASession(t *testing.T) {
	served, _ := server(t, false)
	if _, isError := tool(t, served, "session_start", map[string]any{"start": storedActor(t)}); isError {
		t.Fatal("session_start failed")
	}
	step := func(command string, input map[string]any) (map[string]any, bool) {
		t.Helper()
		result, isError := tool(t, served, "session_step", map[string]any{"step": map[string]any{"command": command, "input": input}})
		if isError {
			return nil, true
		}
		return result.(map[string]any), false
	}
	sheet := func() any {
		t.Helper()
		result, isError := step("derived", map[string]any{})
		if isError {
			t.Fatal("derived failed")
		}
		return result["result"]
	}
	const revenant = "core:template/revenant"
	var before any = sheet()
	if _, isError := step("character_template", map[string]any{"operation": "take", "template": revenant, "by": "player"}); !isError {
		t.Fatal("a player's take by the rules is refused")
	}
	taken, isError := step("character_template", map[string]any{"operation": "take", "template": revenant, "by": "gm"})
	if isError {
		t.Fatal("the GM's grant failed")
	}
	held, _ := taken["actor"].(map[string]any)["templates"].([]any)
	if len(held) != 1 || held[0].(map[string]any)["how"] != "granted" {
		t.Fatalf("the actor holds %v, want revenant granted", held)
	}
	if reflect.DeepEqual(sheet(), before) {
		t.Fatal("the sheet does not change while the template is held")
	}
	if _, isError := step("character_template", map[string]any{"operation": "remove", "template": revenant}); isError {
		t.Fatal("remove failed")
	}
	if after := sheet(); !reflect.DeepEqual(after, before) {
		t.Fatalf("after removing the template the sheet is %v, want %v", after, before)
	}
	if replayed, _ := tool(t, served, "session_replay", map[string]any{}); replayed.(map[string]any)["matches"] != true {
		t.Fatalf("replay %v", replayed)
	}
}

// BE_S32_03: tools/list shows the definitions the registry builds, the same value the page gets.
func TestToolsListIsTheRegistrysListedDefinitions(t *testing.T) {
	served, _ := server(t, false)
	shared, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	want, err := registry.Listed(shared)
	if err != nil {
		t.Fatal(err)
	}
	encodedWant, _ := json.Marshal(want)
	listed := call(t, served, "tools/list", map[string]any{})["result"].(map[string]any)["tools"]
	encodedGot, _ := json.Marshal(listed)
	var left, right any
	_ = json.Unmarshal(encodedWant, &left)
	_ = json.Unmarshal(encodedGot, &right)
	if !reflect.DeepEqual(left, right) {
		t.Errorf("tools/list\n got %s\nwant %s", encodedGot, encodedWant)
	}
}
