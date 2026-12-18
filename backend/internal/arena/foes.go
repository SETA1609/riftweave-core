package arena

import (
	"errors"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

var errFoesNotBuilt = errors.New("building foes from monsters is not implemented")

// buildFoes makes one Combatant per foe, per count, from the monster rows and the commands that
// already answer each field (docs/backend/sessions.md#building-the-fighters, BE_S08_36). Each is
// on the foes side. Foes made from one entry get Rolls that put the lower number first. start joins
// them to the combatants as given.
func buildFoes(ruleset *data.Ruleset, foes []Foe) ([]Combatant, error) {
	return nil, errFoesNotBuilt
}
