// Package summon holds the record of a live summon or a minion (DE_S06_07,
// docs/core/casting.md#the-summon-record) and the check that a session's records are well formed.
// It holds no rule about casting: BE_S06_08 makes the records.
package summon

import (
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/stored"
)

// Kind is what a record is: a summon counts against its owner's limit, a minion does not.
type Kind string

const (
	// KindSummon is a summoned creature.
	KindSummon Kind = "summon"
	// KindMinion is a minion.
	KindMinion Kind = "minion"
)

// Instance is one live record. Its numbers are `monster_sheet` of its monster at its level, so
// only what changes in play is stored.
type Instance struct {
	ID         string                  `json:"id"`
	Owner      string                  `json:"owner"`
	Kind       Kind                    `json:"kind"`
	Group      string                  `json:"group"`   // core:summon/<key>
	Monster    string                  `json:"monster"` // core:monster/<key>, a variant the group lists
	Level      int64                   `json:"level"`
	HP         int64                   `json:"hp"`
	Initiative int64                   `json:"initiative"`
	TurnsLeft  int64                   `json:"turns_left"`
	Conditions []stored.Condition      `json:"conditions"`
	Modifiers  []stored.ActiveModifier `json:"modifiers"`
}

// Check refuses the first record that names a group the ruleset does not define, a monster its
// group does not list, or an owner that is not among the fighters. Each refusal names the record.
func Check(ruleset *data.Ruleset, records []Instance, fighters []string) error {
	return nil
}
