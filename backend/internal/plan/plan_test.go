package plan

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/contract"
)

// BE_S32_08: the plan format's checks, run on the fixtures of ruleset/tests/fixtures/plans.

var fixtures = filepath.Join("..", "..", "..", "ruleset", "tests", "fixtures", "plans")

// accepts is the fake input check the fixtures use: the input is an object whose fields are among the
// function's properties and include its required ones.
func accepts(properties map[string]bool, required []string) func(json.RawMessage) error {
	return func(input json.RawMessage) error {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(input, &fields); err != nil {
			return fmt.Errorf("not an object")
		}
		for _, name := range required {
			if _, ok := fields[name]; !ok {
				return fmt.Errorf("missing field %q", name)
			}
		}
		for name := range fields {
			if !properties[name] {
				return fmt.Errorf("unknown field %q", name)
			}
		}
		return nil
	}
}

// functions is every contract command (none mutates here) and three of the MCP server's tools that do.
func functions(t *testing.T) map[string]Function {
	t.Helper()
	var table = map[string]Function{}
	files, err := fs.Glob(contract.Files, "*.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		content, _ := fs.ReadFile(contract.Files, file)
		var command struct {
			Name   string `json:"name"`
			Schema struct {
				Properties map[string]json.RawMessage `json:"properties"`
				Required   []string                   `json:"required"`
			} `json:"input_schema"`
		}
		if json.Unmarshal(content, &command) != nil || command.Name == "" || command.Schema.Properties == nil {
			continue
		}
		var properties = map[string]bool{}
		for name := range command.Schema.Properties {
			properties[name] = true
		}
		table[command.Name] = Function{Accepts: accepts(properties, command.Schema.Required)}
	}
	table["arena_start"] = Function{Mutates: true, Accepts: accepts(map[string]bool{"seed": true, "combatants": true, "control": true}, []string{"seed", "combatants"})}
	table["arena_act"] = Function{Mutates: true, Accepts: accepts(map[string]bool{"entry": true}, []string{"entry"})}
	table["session_start"] = Function{Mutates: true, Accepts: accepts(map[string]bool{"start": true}, []string{"start"})}
	return table
}

func fixtureFiles(t *testing.T, kind string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(fixtures, kind, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no %s fixtures: %v", kind, err)
	}
	return files
}

func TestEveryGoodPlanValidatesAndGivesItsWaves(t *testing.T) {
	var known = functions(t)
	for _, file := range fixtureFiles(t, "good") {
		t.Run(filepath.Base(file), func(t *testing.T) {
			content, _ := os.ReadFile(file)
			var fixture struct {
				Plan  json.RawMessage `json:"plan"`
				Waves Waves           `json:"waves"`
			}
			if err := json.Unmarshal(content, &fixture); err != nil {
				t.Fatal(err)
			}
			_, waves, err := Validate(fixture.Plan, known)
			if err != nil {
				t.Fatal(err)
			}
			if fmt.Sprint(waves) != fmt.Sprint(fixture.Waves) {
				t.Errorf("waves %v, want %v", waves, fixture.Waves)
			}
		})
	}
}

func TestEveryBadPlanIsRefusedWithItsWords(t *testing.T) {
	var known = functions(t)
	for _, file := range fixtureFiles(t, "bad") {
		t.Run(filepath.Base(file), func(t *testing.T) {
			content, _ := os.ReadFile(file)
			var fixture struct {
				Plan  json.RawMessage `json:"plan"`
				Error string          `json:"error"`
			}
			if err := json.Unmarshal(content, &fixture); err != nil {
				t.Fatal(err)
			}
			_, waves, err := Validate(fixture.Plan, known)
			if err == nil || !strings.Contains(err.Error(), fixture.Error) {
				t.Errorf("error %v, want it to contain %q", err, fixture.Error)
			}
			if waves != nil {
				t.Errorf("a refused plan has waves %v", waves)
			}
		})
	}
}

func TestParseKeepsTheDefaultsAndTheOrder(t *testing.T) {
	plan, err := Parse([]byte(`{"steps":[{"id":"a","call":"derived"},{"id":"g","mode":"sequence","steps":[{"id":"b","call":"derived","needs":["a"]}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if plan.OnError != OnErrorContinue || plan.DryRun || len(plan.Steps) != 2 || plan.Steps[1].Mode != ModeSequence || plan.Steps[1].Steps[0].Needs[0] != "a" {
		t.Errorf("plan %+v", plan)
	}
	if string(plan.Steps[0].Input) != "{}" {
		t.Errorf("a step with no input has %q, want {}", plan.Steps[0].Input)
	}
}

func TestACheckNeverCallsAnythingAndTheWavesAreInPlanOrder(t *testing.T) {
	var called bool
	var known = map[string]Function{"f": {Accepts: func(json.RawMessage) error { called = true; return nil }}}
	_, waves, err := Validate([]byte(`{"steps":[{"id":"c","call":"f"},{"id":"a","call":"f"},{"id":"b","call":"f","needs":["a","c"]}]}`), known)
	if err != nil || !slices.Equal(waves[0], []string{"c", "a"}) || !slices.Equal(waves[1], []string{"b"}) {
		t.Errorf("waves %v, %v", waves, err)
	}
	if !called {
		t.Error("the input check was not run")
	}
}

func TestAStepWithARefIsCheckedAsAnObjectOnly(t *testing.T) {
	var checked int
	var known = map[string]Function{"f": {Accepts: func(json.RawMessage) error { checked++; return fmt.Errorf("never fits") }}}
	_, _, err := Validate([]byte(`{"steps":[{"id":"a","call":"f","input":{"x":{"$ref":"b.result.y"}},"needs":[]},{"id":"b","call":"f","input":{"y":1}}]}`), known)
	if err == nil || !strings.Contains(err.Error(), `step "b": input: never fits`) || checked != 1 {
		t.Errorf("error %v, checked %d: only the step with no $ref is checked against the function", err, checked)
	}
}
