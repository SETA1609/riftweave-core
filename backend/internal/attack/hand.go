package attack

// BE_S24_04: one hand of the attacker. A hand carries the other hand's kind in the loadout, whether
// its weapon is ranged, its weapon properties and effects, its skill, and its damage (the off hand's
// overrides already applied), so the hand checks of the old Run are its methods.

import (
	"slices"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// hand is one hand (main or off) of the attacker.
type hand struct {
	// other is the loadout's kind for the other hand: the reload of a one-handed weapon costs extra
	// when the other hand is not empty or two-handed.
	other      string
	ranged     bool
	properties []string
	effects    []data.AppliedEffect
	skill      int64
	damage     Damage
}

// isLoading is whether the hand's weapon has the loading property, so each shot needs a reload.
func (h *hand) isLoading() bool {
	return slices.Contains(h.properties, data.PropertyLoading)
}

// rangeOf is the range of a strike made with the hand: ranged for a ranged weapon, none otherwise.
func (h *hand) rangeOf() data.Range {
	var made data.Range
	if h.ranged {
		made = data.RangeRanged
	}
	return made
}

// reloadCost is a reload of the hand: base, plus the one-handed extra when the other hand is not empty.
func (h *hand) reloadCost(base, oneHandedExtra int64) int64 {
	var extra int64
	if !slices.Contains(emptyHands, h.other) {
		extra = oneHandedExtra
	}
	return base + extra
}

// reaches is whether a foe with hitPoints left and inReach (or any foe, for a ranged hand) can be
// struck by the hand.
func (h *hand) reaches(hitPoints int64, inReach bool) bool {
	return hitPoints > 0 && (h.ranged || inReach)
}
