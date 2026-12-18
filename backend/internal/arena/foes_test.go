package arena

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// BE_S08_36: the arena builds its foes from a monster ref. The worked fighters are
// ruleset/tests/fixtures/arena_fighters.json, whose numbers scripts/test_arena_fighters.py recomputes.
const (
	fixturePath = "../../../ruleset/tests/fixtures/arena_fighters.json"
	bandit      = "core:monster/bandit"
)

type fixtureCase struct {
	Side     string            `json:"side"`
	Fighters []json.RawMessage `json:"fighters"`
}

func fixtureCases(t *testing.T) []fixtureCase {
	t.Helper()
	raw, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Cases []fixtureCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	return file.Cases
}

func loadRules(t *testing.T) *data.Ruleset {
	t.Helper()
	ruleset, err := data.Load(os.DirFS("../../../ruleset/data"))
	if err != nil {
		t.Fatal(err)
	}
	return ruleset
}

// plain is a combatant as the caller sends it, read back from the JSON it marshals to.
func plain(t *testing.T, value any) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestTwoBanditsAreBuiltAsTheFixtureHasThem(t *testing.T) {
	var expected []json.RawMessage
	for _, each := range fixtureCases(t) {
		if each.Side == string(SideFoes) {
			expected = each.Fighters
		}
	}
	built, err := buildFoes(loadRules(t), []Foe{{Monster: bandit, Count: 2, Control: ControlAuto}})
	if err != nil {
		t.Fatal(err)
	}
	if len(built) != len(expected) {
		t.Fatalf("built %d foes, the fixture has %d", len(built), len(expected))
	}
	for index, each := range built {
		var want map[string]any
		if err := json.Unmarshal(expected[index], &want); err != nil {
			t.Fatal(err)
		}
		if got := plain(t, each); !reflect.DeepEqual(got, want) {
			t.Errorf("foe %d:\n got %v\nwant %v", index, got, want)
		}
	}
}

func TestStartWithFoesPutsTheLowerNumberFirst(t *testing.T) {
	var party Combatant
	if err := json.Unmarshal(fixtureCases(t)[0].Fighters[0], &party); err != nil {
		t.Fatal(err)
	}
	started, err := Run(loadRules(t), Input{Operation: OperationStart, Seed: 7, Combatants: []Combatant{party},
		Foes: []Foe{{Monster: bandit, Count: 2, Control: ControlAuto}}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Mara", "bandit-1", "bandit-2"}; !slices.Equal(started.Arena.Encounter.Order, want) {
		t.Fatalf("order %v, want %v", started.Arena.Encounter.Order, want)
	}
	if started.Current == nil || started.Current.ID != "Mara" {
		t.Fatalf("current %+v", started.Current)
	}
}

func TestAnUnknownMonsterIsRefusedByName(t *testing.T) {
	_, err := buildFoes(loadRules(t), []Foe{{Monster: "core:monster/nope"}})
	if err == nil || !strings.Contains(err.Error(), `unknown monster "core:monster/nope"`) {
		t.Fatalf("error %v", err)
	}
}
