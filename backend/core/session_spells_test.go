package core

import (
	"reflect"
	"testing"
)

// BE_S08_26: a research that teaches an effect is written to the actor, so it replays and
// exports; a list step gives each known spell the AP and mana a cast costs this actor.
func TestAResearchIsWrittenAndTheSpellListPricesACast(t *testing.T) {
	opened := open(t)
	var session map[string]any = sessionCall(t, opened, map[string]any{"operation": "start", "start": startingActor()})["session"].(map[string]any)

	session, _ = step(t, opened, session, "spellcraft", map[string]any{"operation": "learn", "spell": "fire_bolt"})
	session, researched := step(t, opened, session, "spellcraft", map[string]any{"operation": "research", "effect": "core:effect/damage_frost", "roll": 20})
	if researched["outcome"] != "learned" {
		t.Fatalf("red_magic 50 learns frost on a 20: %v", researched)
	}
	actor := session["actor"].(map[string]any)
	if !reflect.DeepEqual(actor["known_effects"], []any{"damage_fire", "damage_frost"}) {
		t.Errorf("the researched frost is written to the actor: %v", actor["known_effects"])
	}

	session, listed := step(t, opened, session, "spellcraft", map[string]any{"operation": "list"})
	spells, _ := listed["spells"].([]any)
	if len(spells) != 1 {
		t.Fatalf("one known spell listed: %v", listed)
	}
	entry := spells[0].(map[string]any)
	if entry["spell"] != "core:spell/fire_bolt" || entry["cast_threshold"] != float64(6) {
		t.Errorf("fire_bolt with its cast threshold 6: %v", entry)
	}
	if !reflect.DeepEqual(listed["known"], []any{"core:effect/damage_fire", "core:effect/damage_frost"}) {
		t.Errorf("the list carries the known effects: %v", listed["known"])
	}

	before := session["actor"].(map[string]any)["resources"].(map[string]any)["mp"].(float64)
	session, cast := step(t, opened, session, "casting", map[string]any{"spell": "fire_bolt", "roll": 1})
	after := session["actor"].(map[string]any)["resources"].(map[string]any)["mp"].(float64)
	if entry["ap"] != cast["ap"] || entry["mana"] != before-after {
		t.Errorf("the list's ap %v and mana %v are the cast's: ap %v, mana %v", entry["ap"], entry["mana"], cast["ap"], before-after)
	}

	answer := sessionCall(t, opened, map[string]any{"operation": "replay", "session": session})
	if answer["matches"] != true {
		t.Error("the session replays to the same actor, the research included")
	}
}
