package core

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Every core build, applied at levels 1, 5, and 10 to a human scout with athletics as the fourth
// tag skill, reaches its level with no stop (BE_S07_05's done-when). The numbers are the
// prototype's; the pools read each attribute after its own modifiers (docs/core/derived.md).
var everyCoreBuild = []struct {
	key     string
	hp      [3]int64
	unspent [3]int64
	perks   [3]int
}{
	{"shield_bearer", [3]int64{83, 114, 134}, [3]int64{0, 0, 0}, [3]int{4, 8, 10}},
	{"two_handed", [3]int64{83, 129, 164}, [3]int64{0, 0, 0}, [3]int{4, 7, 11}},
	{"fencer", [3]int64{75, 91, 126}, [3]int64{0, 0, 0}, [3]int{4, 8, 13}},
	{"blaster", [3]int64{75, 106, 126}, [3]int64{0, 0, 0}, [3]int{4, 7, 10}},
	{"summoner", [3]int64{75, 106, 126}, [3]int64{0, 0, 0}, [3]int{4, 6, 10}},
	{"support", [3]int64{59, 105, 125}, [3]int64{0, 0, 0}, [3]int{4, 6, 11}},
	{"magic_swordsman", [3]int64{75, 106, 126}, [3]int64{0, 0, 0}, [3]int{4, 7, 11}},
	{"archer", [3]int64{67, 83, 103}, [3]int64{0, 0, 0}, [3]int{4, 8, 13}},
	{"arbalist", [3]int64{83, 129, 149}, [3]int64{0, 0, 0}, [3]int{4, 7, 11}},
	{"gunslinger", [3]int64{67, 83, 103}, [3]int64{0, 0, 0}, [3]int{4, 8, 13}},
	{"arcane_trickster", [3]int64{59, 75, 95}, [3]int64{0, 0, 1}, [3]int{4, 6, 11}},
	{"ranger", [3]int64{83, 114, 164}, [3]int64{0, 0, 0}, [3]int{4, 8, 11}},
}

type appliedBuild struct {
	Actor struct {
		Level     int64            `json:"level"`
		BuildKey  string           `json:"build_key"`
		Perks     map[string]int64 `json:"perks"`
		Resources struct {
			HP int64 `json:"hp"`
		} `json:"resources"`
	} `json:"actor"`
	UnspentPoints int64           `json:"unspent_points"`
	Stopped       json.RawMessage `json:"stopped"`
}

func applyBuild(t *testing.T, opened *Core, key, race string, level int64) appliedBuild {
	t.Helper()
	input := fmt.Sprintf(`{"operation": "apply", "build": %q, "level": %d, "draft": {"name": "T", "sex": "male", "race": %q, "background": "core:background/scout", "tag_skills": ["core:skill/athletics"]}}`, key, level, race)
	out, err := opened.Run("build", []byte(input))
	if err != nil {
		t.Fatalf("%s at %d: %v", key, level, err)
	}
	var applied appliedBuild
	if err := json.Unmarshal(out, &applied); err != nil {
		t.Fatal(err)
	}
	return applied
}

func TestEveryCoreBuildAtOneFiveTen(t *testing.T) {
	opened := coreOnly(t)
	for _, build := range everyCoreBuild {
		for at, level := range []int64{1, 5, 10} {
			applied := applyBuild(t, opened, build.key, "core:race/human", level)
			if string(applied.Stopped) != "null" || applied.Actor.Level != level || applied.Actor.BuildKey != build.key {
				t.Errorf("%s at %d: level %d, build_key %q, stopped %s", build.key, level, applied.Actor.Level, applied.Actor.BuildKey, applied.Stopped)
			}
			if applied.Actor.Resources.HP != build.hp[at] || applied.UnspentPoints != build.unspent[at] || len(applied.Actor.Perks) != build.perks[at] {
				t.Errorf("%s at %d: hp %d, unspent %d, %d perks; want %d, %d, %d", build.key, level, applied.Actor.Resources.HP, applied.UnspentPoints, len(applied.Actor.Perks), build.hp[at], build.unspent[at], build.perks[at])
			}
		}
	}
}
