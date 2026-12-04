package core

import (
	"encoding/json"
	"strings"
	"testing"
)

// docs/backend/print.md#custom-monsters-and-npcs (BE_S09_07): a GM's own monsters and NPCs print
// with computed numbers.

// gateCaptain is an elder humanoid of level 8, written as monsters/core.json writes a row.
func gateCaptain() map[string]any {
	return map[string]any{"key": "gate_captain", "base": "core:creature_type/humanoid", "templates": []any{"elder"},
		"overrides": map[string]any{"label": "Gate Captain", "description": "Holds the north gate.", "level": 8,
			"attacks": []any{map[string]any{"key": "sword", "weapon": "core:weapon/shortsword"}}}}
}

// packLeader is a dire wolf of the GM's own, built on the core wolf.
func packLeader() map[string]any {
	return map[string]any{"key": "pack_leader", "base": "core:monster/wolf", "templates": []any{"dire"},
		"overrides": map[string]any{"label": "Pack Leader", "level": 3}}
}

func TestACustomMonsterPrintsTheNumbersTheMonsterSheetGives(t *testing.T) {
	opened := open(t)
	for _, case_ := range []struct {
		row        map[string]any
		level      int
		attributes map[string]any
		perks      []any
		attack     string
		skill      string
	}{
		// Level 8 grows a humanoid's 4s to 6; elder adds to them (docs/modules/monsters.md).
		{gateCaptain(), 8, map[string]any{"str": 7, "end": 9, "agi": 7, "per": 7, "wil": 8},
			[]any{map[string]any{"perk": "core:feature/catch_breath"}}, "sword", "light_weapon"},
		{packLeader(), 3, map[string]any{"str": 7, "end": 5, "agi": 6, "per": 6, "wil": 2},
			[]any{map[string]any{"perk": "core:feature/low_sweep"}, map[string]any{"perk": "core:feature/hooking_blows"}, map[string]any{"perk": "core:feature/hardened_hide"}}, "bite", "unarmed"},
	} {
		skill := case_.skill
		if skill != "unarmed" {
			item := opened.rules.Items["core:weapon/shortsword"]
			skill = item.WeaponSkill
		}
		sheet := runJSON(t, opened, "monster_sheet", map[string]any{"monster": map[string]any{"attributes": case_.attributes, "level": case_.level, "perks": case_.perks},
			"read_skills": []any{"evasion", skill}})
		page := printPage(t, opened, map[string]any{"kind": "monster", "custom": case_.row})
		for key, want := range case_.attributes {
			if got := printed(t, page, "attribute", key); got != int64(want.(int)) {
				t.Errorf("%s: %s %d, want %v", case_.attack, key, got, want)
			}
		}
		skills := sheet["skills"].(map[string]any)
		if got := printed(t, page, "stat", "hp"); float64(got) != sheet["hp"].(float64) {
			t.Errorf("%s: hp %d, monster_sheet %v", case_.attack, got, sheet["hp"])
		}
		if got := printed(t, page, "stat", "evasion"); float64(got) != skills["evasion"].(float64) {
			t.Errorf("%s: evasion %d, monster_sheet %v", case_.attack, got, skills["evasion"])
		}
		if got := printed(t, page, "to-hit", case_.attack); float64(got) != skills[skill].(float64) {
			t.Errorf("%s: to-hit %d, monster_sheet %v", case_.attack, got, skills[skill])
		}
	}
}

func TestAnInvalidCustomMonsterIsRefusedWithItsProblems(t *testing.T) {
	broken := gateCaptain()
	broken["templates"] = []any{"fire", "frost"}
	unknown := gateCaptain()
	unknown["overrides"].(map[string]any)["perks"] = []any{map[string]any{"perk": "core:feature/no_such_perk"}}
	copied := packLeader()
	copied["overrides"].(map[string]any)["size"] = "medium"
	lost := packLeader()
	lost["base"] = "core:monster/no_such_monster"
	for says, row := range map[string]map[string]any{"element slot": broken, "no_such_perk": unknown, "equals what it inherits": copied, "no_such_monster": lost} {
		body, _ := json.Marshal(map[string]any{"kind": "monster", "custom": row})
		if out, err := open(t).Run("print", body); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("want a refusal saying %q: %v %.200s", says, err, out)
		}
	}
}

func TestAnNPCPrintsAsAShortBlock(t *testing.T) {
	opened := open(t)
	actor := equippedActor()
	actor["skills"] = map[string]any{"light_weapon": 40, "red_magic": 50}
	actor["spells"] = []any{"fire_bolt"}
	page := printPage(t, opened, map[string]any{"kind": "npc", "npcs": []any{
		map[string]any{"label": "Sergeant Oda", "actor": actor}, map[string]any{"label": "Recruit", "actor": startingActor()}}})
	sheet := printPage(t, opened, map[string]any{"kind": "sheet", "actor": actor})
	for _, stat := range []string{"hp", "ap"} {
		if got, want := printed(t, page, "stat", stat), printed(t, sheet, "stat", stat); got != want {
			t.Errorf("%s %d, the sheet prints %d", stat, got, want)
		}
	}
	if got, want := printed(t, page, "to-hit", "core:weapon/shortsword"), printed(t, sheet, "target", "light_weapon"); got != want {
		t.Errorf("to-hit %d, the sheet's target %d", got, want)
	}
	printed(t, page, "stat", "evasion")
	for _, want := range []string{"Sergeant Oda", "Recruit", "fire_bolt"} {
		if !strings.Contains(page, want) {
			t.Errorf("the block lacks %q", want)
		}
	}
}

func TestTheBestiaryListsTheGMsCustomMonsters(t *testing.T) {
	opened := open(t)
	viewed := runJSON(t, opened, "bestiary", map[string]any{"operation": "view", "monsters": []any{"core:monster/wolf"}, "custom": []any{gateCaptain()}})
	entries := viewed["entries"].([]any)
	if len(entries) != 2 || entries[1].(map[string]any)["monster"] != "custom:monster/gate_captain" || entries[1].(map[string]any)["label"] != "Gate Captain" {
		t.Fatalf("the custom monster is listed after the core one: %v", entries)
	}
	revealed := runJSON(t, opened, "bestiary", map[string]any{"operation": "reveal", "monster": "custom:monster/gate_captain", "level": "seen", "custom": []any{gateCaptain()}})
	hidden := runJSON(t, opened, "bestiary", map[string]any{"operation": "view", "monsters": []any{}, "custom": []any{gateCaptain()},
		"knowledge": revealed["knowledge"], "player": "ana", "players_see_only_known": true})
	if entries := hidden["entries"].([]any); len(entries) != 1 || entries[0].(map[string]any)["shows"] != "seen" {
		t.Errorf("a player sees a seen custom monster only as seen: %v", entries)
	}
}
