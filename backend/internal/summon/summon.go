// Package summon holds the record of a live summon or a minion (DE_S06_07,
// docs/core/casting.md#the-summon-record) and the check that a session's records are well formed.
// It holds no rule about casting: BE_S06_08 makes the records.
package summon

import (
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/stored"
)

// groupsFile is the ruleset file that defines the summon groups; groupRef prefixes a group's key.
const (
	groupsFile = "summons/core.json"
	groupRef   = "core:summon/"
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
	groups, err := readGroups(ruleset)
	if err != nil {
		return err
	}
	var known = make(map[string]bool, len(fighters))
	for _, each := range fighters {
		known[each] = true
	}
	for _, each := range records {
		if each.Owner == "" {
			return fmt.Errorf("summon %q: has no owner", each.ID)
		}
		variants, defined := groups[each.Group]
		if !defined {
			return fmt.Errorf("summon %q: group %q is not defined", each.ID, each.Group)
		}
		if !contains(variants, each.Monster) {
			return fmt.Errorf("summon %q: monster %q is not a variant of %q", each.ID, each.Monster, each.Group)
		}
		if !known[each.Owner] {
			return fmt.Errorf("summon %q: owner %q is not a fighter of this session", each.ID, each.Owner)
		}
	}
	return nil
}

// readGroups maps each summon group ref to the monster refs it lists, read from the ruleset data.
func readGroups(ruleset *data.Ruleset) (map[string][]string, error) {
	content, err := fs.ReadFile(ruleset.Files, groupsFile)
	if err != nil {
		return nil, err
	}
	var file struct {
		Summons []struct {
			Key      string   `json:"key"`
			Variants []string `json:"variants"`
		} `json:"summons"`
	}
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, err
	}
	var groups = make(map[string][]string, len(file.Summons))
	for _, row := range file.Summons {
		groups[groupRef+row.Key] = row.Variants
	}
	return groups, nil
}

func contains(values []string, want string) bool {
	for _, each := range values {
		if each == want {
			return true
		}
	}
	return false
}
