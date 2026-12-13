package core

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/spellcraft"
)

// docs/backend/print.md#spell-cards (BE_S09_05): a spell prints as cards, nine to a page.

func authoredBolt(effects int) map[string]any {
	var applied []any
	for range effects {
		applied = append(applied, map[string]any{"effect": "core:effect/damage_fire", "magnitude": 8, "target": "ranged"})
	}
	return map[string]any{"key": "test_bolt", "label": "Test Bolt", "description": "A bolt made at the table.",
		"color": "red", "level": 1, "delivery": "single", "effects": applied}
}

func TestACoreAndAnAuthoredSpellCardPrintTheFormulasManaAndThreshold(t *testing.T) {
	opened := open(t)
	mana, threshold, _, err := spellcraft.Cost(opened.rules, []data.AppliedEffect{{Effect: "core:effect/damage_fire", Magnitude: 8, Target: "ranged"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, spell := range []any{"fire_bolt", authoredBolt(1)} {
		page := printPage(t, opened, map[string]any{"kind": "spell", "spell": spell})
		if got := printed(t, page, "stat", "mana"); got != mana {
			t.Errorf("%v: mana %d, want %d", spell, got, mana)
		}
		if got := printed(t, page, "stat", "threshold"); got != threshold {
			t.Errorf("%v: threshold %d, want %d", spell, got, threshold)
		}
		for _, want := range []string{`class="card"`, "red_magic", "dodge or block"} {
			if !strings.Contains(page, want) {
				t.Errorf("%v: the card lacks %q", spell, want)
			}
		}
	}
}

func TestAnInstantSpellCardNamesItsSave(t *testing.T) {
	page := printPage(t, open(t), map[string]any{"kind": "spell", "spell": "mind_spike"})
	if !strings.Contains(page, "save: WIL") {
		t.Errorf("the card names the save: %s", page)
	}
}

func TestSpellCardsPrintNineToAPage(t *testing.T) {
	opened := open(t)
	var spells []any
	for range 9 {
		spells = append(spells, "fire_bolt")
	}
	spells = append(spells, authoredBolt(1))
	page := printPage(t, opened, map[string]any{"kind": "spells", "spells": spells})
	if got := strings.Count(page, `class="card"`); got != 10 {
		t.Errorf("%d cards, want 10", got)
	}
	if got := strings.Count(page, `class="sheet"`); got != 2 {
		t.Errorf("%d pages, want 2", got)
	}
}

func TestALongSpellSpillsOntoASecondCard(t *testing.T) {
	page := printPage(t, open(t), map[string]any{"kind": "spell", "spell": authoredBolt(8)})
	if got := strings.Count(page, `class="card"`); got != 2 {
		t.Errorf("%d cards, want 2", got)
	}
	if got := strings.Count(page, `class="effect"`); got != 8 {
		t.Errorf("%d effect lines, want 8", got)
	}
}

func TestASpellWithProblemsDoesNotPrint(t *testing.T) {
	broken := authoredBolt(1)
	broken["effects"] = []any{map[string]any{"effect": "core:effect/no_such_effect", "magnitude": 8, "target": "ranged"}}
	for _, input := range []map[string]any{
		{"kind": "spell", "spell": broken},
		{"kind": "spells", "spells": []any{"fire_bolt", broken}},
	} {
		body, _ := json.Marshal(input)
		if out, err := open(t).Run("print", body); err == nil || !strings.Contains(err.Error(), "no_such_effect") {
			t.Errorf("a spell with problems is refused with them: %v: %.200s", err, out)
		}
	}
}
