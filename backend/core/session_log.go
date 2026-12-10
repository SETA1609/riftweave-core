package core

import (
	"errors"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// The game log (BE_S30_01, docs/backend/sessions.md#the-game-log): each step of a session read as
// an entry a person reads, from the step and its result. The session stores no result, so the log
// replays the steps from the start; it adds no state.

// LogKind is what an entry tells.
type LogKind string

const (
	LogAttack LogKind = "attack" // a combat step
	LogCheck  LogKind = "check"  // a resolution step: a skill check
	LogCast   LogKind = "cast"   // a casting step
	LogTurn   LogKind = "turn"   // an encounter step: a fight starts, or a turn ends
	LogStep   LogKind = "step"   // any other step
)

// Who acted, besides an encounter's combatant ids.
const (
	LogActorSelf     = "actor"    // the session's own actor
	LogActorOpponent = "opponent" // the other side of a combat step played as defender
	LogActorGM       = "gm"       // an encounter's start
)

// LogEntry is one step as a person reads it (common.json#/definitions/log_entry). Message is the
// locale key of its words, log.<kind>.<outcome> or log.step; Values are what the words fill in.
type LogEntry struct {
	Step    int            `json:"step"`
	Actor   string         `json:"actor"`
	Kind    LogKind        `json:"kind"`
	Command string         `json:"command"`
	Message string         `json:"message"`
	Roll    *int64         `json:"roll,omitempty"`
	Target  *int64         `json:"target,omitempty"`
	Outcome string         `json:"outcome,omitempty"`
	Values  map[string]any `json:"values"`
}

// LogFilter keeps the entries that match every field given; Last keeps the last n after the rest.
type LogFilter struct {
	Actor string  `json:"actor,omitempty"`
	Kind  LogKind `json:"kind,omitempty"`
	Last  int     `json:"last,omitempty"`
}

// sessionLog replays the session's log from its start and reads each step and its result as an
// entry, then applies the filter (nil keeps every entry). A session with no steps has no entries
// (an empty list, never nil).
func sessionLog(ruleset *data.Ruleset, session Session, filter *LogFilter) ([]LogEntry, error) {
	return nil, errors.New("not implemented: sessionLog")
}
