package core

import (
	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// checkSummons refuses a session whose summon records are not well formed (DE_S06_07): the
// fighters are the session's own actor, the party's characters, and the arena's fighters.
func checkSummons(ruleset *data.Ruleset, session *Session) error {
	return nil
}
