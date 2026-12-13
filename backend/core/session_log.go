package core

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/encounter"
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

// The session commands a log entry reads, by name, and the words an entry carries.
const (
	logCombat         = "combat"
	logResolution     = "resolution"
	logCasting        = "casting"
	logEncounter      = "encounter"
	logOutcomeSuccess = "success"
	logOutcomeFailure = "failure"
	logOutcomeStart   = "start"
	logOutcomeEnd     = "end"
	logMessageStep    = "log.step"
	logFieldSkill     = "skill"
	logFieldSpell     = "spell"
)

// logKinds is every kind a filter may name.
var logKinds = []LogKind{LogAttack, LogCheck, LogCast, LogTurn, LogStep}

// logReader reads one step and its result as an entry, before the step's position and command
// are set. before is the fight as it was before the step.
type logReader func(step SessionStep, input, result map[string]any, before encounter.State) LogEntry

// logReaders is the one table of how each command reads as an entry; a command not listed reads
// as a plain step.
var logReaders = map[string]logReader{
	logCombat:     readCombatLog,
	logResolution: readCheckLog,
	logCasting:    readCastLog,
	logEncounter:  readEncounterLog,
}

// sessionLog replays the session's log from its start and reads each step and its result as an
// entry, then applies the filter (nil keeps every entry). A session with no steps has no entries
// (an empty list, never nil).
func sessionLog(ruleset *data.Ruleset, session Session, filter *LogFilter) ([]LogEntry, error) {
	if filter != nil && filter.Kind != "" && !slices.Contains(logKinds, filter.Kind) {
		return nil, fmt.Errorf("%w: log kind %q is not defined", ErrInput, filter.Kind)
	}
	start, err := copyActor(session.Start)
	if err != nil {
		return nil, err
	}
	replay := Session{Actor: start}
	entries := []LogEntry{}
	for index, step := range session.Log {
		var before encounter.State
		if replay.Encounter != nil {
			before = *replay.Encounter
		}
		output, err := applySessionStep(ruleset, &replay, step)
		if err != nil {
			return nil, err
		}
		var input, result map[string]any
		if err := json.Unmarshal(step.Input, &input); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(output, &result); err != nil {
			return nil, err
		}
		reader, known := logReaders[step.Command]
		if !known {
			reader = readStepLog
		}
		entry := reader(step, input, result, before)
		entry.Step = index
		entry.Command = step.Command
		entries = append(entries, entry)
	}
	return filterLog(entries, filter), nil
}

// filterLog keeps the entries that match the filter's actor and kind, then the last n of them.
func filterLog(entries []LogEntry, filter *LogFilter) []LogEntry {
	if filter == nil {
		return entries
	}
	kept := []LogEntry{}
	for _, entry := range entries {
		if filter.Actor != "" && entry.Actor != filter.Actor {
			continue
		}
		if filter.Kind != "" && entry.Kind != filter.Kind {
			continue
		}
		kept = append(kept, entry)
	}
	if filter.Last > 0 && len(kept) > filter.Last {
		kept = kept[len(kept)-filter.Last:]
	}
	return kept
}

func readCombatLog(step SessionStep, input, result map[string]any, _ encounter.State) LogEntry {
	actor := LogActorSelf
	if step.As == sideDefender {
		actor = LogActorOpponent
	}
	outcome, _ := result["outcome"].(string)
	entry := LogEntry{
		Actor:   actor,
		Kind:    LogAttack,
		Roll:    integerAt(input, "attacker", "roll"),
		Target:  integerAt(result, "target"),
		Outcome: outcome,
		Message: "log.attack." + outcome,
		Values:  map[string]any{},
	}
	copyFields(entry.Values, result, "damage", "hp", "crit")
	return entry
}

func readCheckLog(_ SessionStep, input, result map[string]any, _ encounter.State) LogEntry {
	outcome := logOutcomeFailure
	if success, _ := result["success"].(bool); success {
		outcome = logOutcomeSuccess
	}
	entry := LogEntry{
		Actor:   LogActorSelf,
		Kind:    LogCheck,
		Roll:    integerAt(input, "roll"),
		Target:  integerAt(result, "target"),
		Outcome: outcome,
		Message: "log.check." + outcome,
		Values:  map[string]any{},
	}
	if skill, named := input[logFieldSkill].(string); named {
		entry.Values[logFieldSkill] = skill
	}
	if margin := integerAt(result, "margin"); margin != nil {
		entry.Values["margin"] = *margin
	}
	return entry
}

func readCastLog(_ SessionStep, input, result map[string]any, _ encounter.State) LogEntry {
	outcome, _ := result["outcome"].(string)
	entry := LogEntry{
		Actor:   LogActorSelf,
		Kind:    LogCast,
		Roll:    integerAt(input, "roll"),
		Target:  integerAt(result, "check", "target"),
		Outcome: outcome,
		Message: "log.cast." + outcome,
		Values:  map[string]any{},
	}
	copyFields(entry.Values, input, logFieldSpell)
	copyFields(entry.Values, result, "mana")
	return entry
}

func readEncounterLog(_ SessionStep, input, result map[string]any, before encounter.State) LogEntry {
	entry := LogEntry{Kind: LogTurn, Values: map[string]any{}}
	if round := integerAt(result, "encounter", "round"); round != nil {
		entry.Values["round"] = *round
	}
	if current, named := result["current"].(map[string]any); named {
		entry.Values["current"] = current["id"]
	}
	operation, _ := input["operation"].(string)
	switch encounter.Operation(operation) {
	case encounter.OperationStart:
		entry.Actor, entry.Outcome = LogActorGM, logOutcomeStart
	case encounter.OperationTurnEnd:
		entry.Actor, entry.Outcome = combatantAt(before), logOutcomeEnd
	}
	entry.Message = "log.turn." + entry.Outcome
	return entry
}

func readStepLog(_ SessionStep, _, _ map[string]any, _ encounter.State) LogEntry {
	return LogEntry{Actor: LogActorSelf, Kind: LogStep, Message: logMessageStep, Values: map[string]any{}}
}

// combatantAt is whose turn it is in a fight, or no one when there is no fight.
func combatantAt(state encounter.State) string {
	if state.Turn < 0 || state.Turn >= int64(len(state.Order)) {
		return ""
	}
	return state.Order[state.Turn]
}

// integerAt reads the number at a path of object keys, as an integer, or nil when it is not a
// number.
func integerAt(object map[string]any, path ...string) *int64 {
	for _, key := range path[:len(path)-1] {
		inner, ok := object[key].(map[string]any)
		if !ok {
			return nil
		}
		object = inner
	}
	amount, ok := object[path[len(path)-1]].(float64)
	if !ok {
		return nil
	}
	whole := int64(amount)
	return &whole
}

// copyFields copies each key present in from into values, a whole number as an integer.
func copyFields(values, from map[string]any, keys ...string) {
	for _, key := range keys {
		value, present := from[key]
		if !present {
			continue
		}
		if amount, number := value.(float64); number && amount == math.Trunc(amount) {
			values[key] = int64(amount)
			continue
		}
		values[key] = value
	}
}
