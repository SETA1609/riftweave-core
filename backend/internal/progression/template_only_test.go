package progression

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// BE_S20_17: take_perk refuses a perk only a template grants, as the Python reference does
// (GD_S20_16). The shared vectors in ruleset/tests/vectors/progression.json cover the same.
const highSheet = `{"attributes":{"str":10,"per":10,"end":10,"int":10,"wil":10,"agi":10,"cha":10,"lck":10},"level":30,"skills":{}}`

func loadRuleset(t *testing.T) *data.Ruleset {
	t.Helper()
	ruleset, err := data.Load(os.DirFS("../../../ruleset/data"))
	if err != nil {
		t.Fatal(err)
	}
	return ruleset
}

func sheet(t *testing.T) *actor.Actor {
	t.Helper()
	var result actor.Actor
	if err := json.Unmarshal([]byte(highSheet), &result); err != nil {
		t.Fatal(err)
	}
	return &result
}

func TestATemplateOnlyPerkIsRefusedAtALevelUp(t *testing.T) {
	ruleset := loadRuleset(t)
	taken, unmetEntries, err := TakePerk(ruleset, sheet(t), map[string]int64{}, "phylactery")
	if err != nil {
		t.Fatal(err)
	}
	if taken || len(unmetEntries) != 1 || unmetEntries[0].Needs != NeedsTemplate {
		t.Fatalf("taken %v, unmet %+v", taken, unmetEntries)
	}
}
