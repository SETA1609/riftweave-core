package core

import (
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/summon"
)

// sessionActor is the name of the session's own actor as a summon's owner.
const sessionActor = "actor"

// checkSummons refuses a session whose summon records are not well formed (DE_S06_07): the
// fighters are the session's own actor, the party's characters, and the arena's fighters.
func checkSummons(ruleset *data.Ruleset, session *Session) error {
	if len(session.Summons) == 0 {
		return nil
	}
	var fighters = []string{sessionActor}
	for _, member := range session.Party {
		fighters = append(fighters, member.Character.ID, member.Character.Name)
	}
	if session.Arena != nil {
		for _, each := range session.Arena.Combatants {
			fighters = append(fighters, each.ID)
		}
	}
	return summon.Check(ruleset, session.Summons, fighters)
}
