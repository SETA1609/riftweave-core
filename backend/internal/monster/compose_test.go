package monster

import (
	"fmt"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/internal/datatest"
)

// BE_S02_11: a monster composes from a base in another file of the monsters collection.

func TestAMonsterComposesFromABaseInAnotherFile(t *testing.T) {
	row := map[string]any{"key": "elder_wolf_test", "base": "core:monster/wolf", "overrides": map[string]any{"level": float64(3)}}
	whole, problems := Compose(datatest.Ruleset(t), row, nil)
	if len(problems) != 0 || len(whole.Row) == 0 {
		t.Fatalf("whole: %v %v", problems, whole.Row)
	}
	split, problems := Compose(datatest.SplitMonsters(t), row, nil)
	if len(problems) != 0 || fmt.Sprint(split.Row) != fmt.Sprint(whole.Row) {
		t.Errorf("split: %v\n%v\nwant %v", problems, split.Row, whole.Row)
	}
}

func TestAMonsterComposesFromABaseTwoMonstersDeep(t *testing.T) {
	row := map[string]any{"key": "hound_test", "base": "core:monster/dire_wolf", "overrides": map[string]any{"level": float64(5)}}
	whole, problems := Compose(datatest.Ruleset(t), row, nil)
	if len(problems) != 0 {
		t.Fatalf("whole: %v", problems)
	}
	split, problems := Compose(datatest.SplitMonsters(t), row, nil)
	if len(problems) != 0 || fmt.Sprint(split.Row) != fmt.Sprint(whole.Row) {
		t.Errorf("split: %v\n%v\nwant %v", problems, split.Row, whole.Row)
	}
}
