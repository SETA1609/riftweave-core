// Package arena is the `arena` command (docs/backend/sessions.md#the-arena, BE_S08_32): a fight
// played one turn at a time over the encounter tracker, the action menu, and attack_sequence. It
// adds no rule. It holds each fighter's pool and HP, draws every roll from a seed, and writes each
// turn's AP into a ledger. The Python twin is run_arena in ruleset/scripts/kernel_reference.py.
package arena

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/actionmenu"
	"github.com/SETA1609/riftweave-core/backend/internal/attack"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/encounter"
)

// Operation is what an arena call does.
type Operation string

// The operations.
const (
	OperationStart   Operation = "start"
	OperationAct     Operation = "act"
	OperationTurnEnd Operation = "turn_end"
)

// Side is who a fighter fights for.
type Side string

// The sides.
const (
	SideParty Side = "party"
	SideFoes  Side = "foes"
)

// Control is who picks a fighter's entries.
type Control string

// The controls.
const (
	ControlManual Control = "manual"
	ControlAuto   Control = "auto"
)

// Verdict is how a turn's AP ended.
type Verdict string

// The verdicts.
const (
	VerdictSpent  Verdict = "spent"
	VerdictHeld   Verdict = "held"
	VerdictPassed Verdict = "passed"
)

// Winner is who won, or a draw at the round limit.
type Winner string

// DrawWinner is the result of a fight that outlasts MaxRounds.
const DrawWinner Winner = "draw"

// The generator and the limits, as in the Python twin.
const (
	gamma        uint64 = 0x9E3779B97F4A7C15
	mixOne       uint64 = 0xBF58476D1CE4E5B9
	mixTwo       uint64 = 0x94D049BB133111EB
	MaxRounds           = 50
	strikesDrawn        = 8
	attackSides         = 100
)

// Combatant is a fighter as the start gives it.
type Combatant struct {
	ID         string          `json:"id"`
	Side       Side            `json:"side"`
	Control    Control         `json:"control"`
	Initiative int64           `json:"initiative"`
	Agility    int64           `json:"agi"`
	Luck       int64           `json:"lck"`
	AP         int64           `json:"ap"`
	HP         int64           `json:"hp"`
	Menu       json.RawMessage `json:"menu"`
	Attacker   json.RawMessage `json:"attacker"`
	Damage     json.RawMessage `json:"damage"`
	Dice       string          `json:"dice"`
	Defender   json.RawMessage `json:"defender"`
	// Owner and Kind are set on a summon or a minion: the fighter that cast it, and which it is
	// (DE_S06_07). A fighter that is neither leaves both out.
	Owner string `json:"owner,omitempty"`
	Kind  string `json:"kind,omitempty"`
	// Rolls break a tie the encounter would refuse: the builder gives identical foes made from one
	// entry rolls that put the lower number first. Never read from a caller (BE_S08_36).
	Rolls []int64 `json:"-"`
}

// Foe is a foe the arena builds from a monster: `core:monster/<key>`, how many (default 1), and
// who picks its entries (default manual).
type Foe struct {
	Monster string  `json:"monster"`
	Count   int64   `json:"count"`
	Control Control `json:"control"`
}

// Fighter is a combatant inside a running fight.
type Fighter struct {
	ID       string          `json:"id"`
	Side     Side            `json:"side"`
	Control  Control         `json:"control"`
	HP       int64           `json:"hp"`
	HPMax    int64           `json:"hp_max"`
	AP       int64           `json:"ap"`
	Menu     json.RawMessage `json:"menu"`
	Attacker json.RawMessage `json:"attacker"`
	Damage   json.RawMessage `json:"damage"`
	Dice     string          `json:"dice"`
	Defender json.RawMessage `json:"defender"`
	// Owner and Kind carry over from the combatant (DE_S06_07).
	Owner string `json:"owner,omitempty"`
	Kind  string `json:"kind,omitempty"`
}

// Action is one entry taken in a turn.
type Action struct {
	Entry string `json:"entry"`
	AP    int64  `json:"ap"`
}

// Turn is the turn open now.
type Turn struct {
	ID      string   `json:"id"`
	APStart int64    `json:"ap_start"`
	AP      int64    `json:"ap"`
	Actions []Action `json:"actions"`
}

// Ledger is one finished turn's AP.
type Ledger struct {
	Round   int64    `json:"round"`
	ID      string   `json:"id"`
	APStart int64    `json:"ap_start"`
	Actions []Action `json:"actions"`
	APEnd   int64    `json:"ap_end"`
	Verdict Verdict  `json:"verdict"`
}

// State is the fight.
type State struct {
	Seed       int64           `json:"seed"`
	Draws      int64           `json:"draws"`
	Encounter  encounter.State `json:"encounter"`
	Combatants []Fighter       `json:"combatants"`
	Turn       Turn            `json:"turn"`
	Ledger     []Ledger        `json:"ledger"`
	Winner     Winner          `json:"winner,omitempty"`
}

// Input is the `arena` command's input.
type Input struct {
	Operation  Operation   `json:"operation"`
	Seed       int64       `json:"seed"`
	Combatants []Combatant `json:"combatants"`
	// Foes are built from monsters and join the combatants as given (BE_S08_36).
	Foes  []Foe  `json:"foes"`
	Arena *State `json:"arena"`
	Entry string `json:"entry"`
	Pass  bool   `json:"pass"`
}

// Current is whose turn it is and the AP they have left.
type Current struct {
	ID string `json:"id"`
	AP int64  `json:"ap"`
}

// Done is what an act did.
type Done struct {
	Entry   string          `json:"entry"`
	AP      int64           `json:"ap"`
	Lost    int64           `json:"lost"`
	Strikes json.RawMessage `json:"strikes"`
}

// Result is the fight, whose turn it is, and what an act did.
type Result struct {
	Arena   State    `json:"arena"`
	Current *Current `json:"current,omitempty"`
	Action  *Done    `json:"action,omitempty"`
}

// Run is the `arena` command.
func Run(ruleset *data.Ruleset, input Input) (Result, error) {
	if input.Operation == OperationStart {
		return start(ruleset, input)
	}
	if input.Arena == nil {
		return Result{}, fmt.Errorf("%s needs the arena", input.Operation)
	}
	var state State = clone(*input.Arena)
	if state.Winner != "" {
		return Result{}, errors.New("the fight is over")
	}
	switch input.Operation {
	case OperationAct:
		done, err := act(ruleset, &state, input.Entry)
		if err != nil {
			return Result{}, err
		}
		var result Result = view(state)
		result.Action = &done
		return result, nil
	case OperationTurnEnd:
		if err := endTurn(ruleset, &state, input.Pass); err != nil {
			return Result{}, err
		}
		if err := playAuto(ruleset, &state); err != nil {
			return Result{}, err
		}
		return view(state), nil
	}
	return Result{}, fmt.Errorf("arena operation %q is not defined", input.Operation)
}

func clone(state State) State {
	var encoded, _ = json.Marshal(state)
	var copied State
	_ = json.Unmarshal(encoded, &copied)
	return copied
}

func view(state State) Result {
	var result Result = Result{Arena: state}
	if state.Winner == "" {
		result.Current = &Current{ID: state.Turn.ID, AP: state.Turn.AP}
	}
	return result
}

// draw is the roll after the draws so far, 1 to sides: SplitMix64 at the seed plus the draw count.
func draw(seed, draws, sides int64) int64 {
	var value uint64 = uint64(seed) + uint64(draws)*gamma
	value = (value ^ (value >> 30)) * mixOne
	value = (value ^ (value >> 27)) * mixTwo
	return 1 + int64((value^(value>>31))%uint64(sides))
}

// rolls are the attack and damage rolls of the most strikes one entry can make, drawn from the
// draws so far; only the strikes made are kept, by the draws they used.
func rolls(state State, dice string) ([]attack.Roll, error) {
	var count, sides int64
	var parts []string = strings.Split(dice, "d")
	if len(parts) != 2 {
		return nil, fmt.Errorf("dice %q is not NdS", dice)
	}
	count, _ = strconv.ParseInt(parts[0], 10, 64)
	sides, _ = strconv.ParseInt(parts[1], 10, 64)
	var drawn int64 = state.Draws
	var made []attack.Roll
	for range strikesDrawn {
		drawn++
		var roll attack.Roll = attack.Roll{Attack: draw(state.Seed, drawn, attackSides)}
		for range count {
			drawn++
			roll.Damage += draw(state.Seed, drawn, sides)
		}
		made = append(made, roll)
	}
	return made, nil
}

func fighter(state *State, id string) *Fighter {
	for index := range state.Combatants {
		if state.Combatants[index].ID == id {
			return &state.Combatants[index]
		}
	}
	return nil
}

func menu(ruleset *data.Ruleset, who Fighter, ap int64) (actionmenu.Result, error) {
	var input actionmenu.Input
	if err := json.Unmarshal(who.Menu, &input); err != nil {
		return actionmenu.Result{}, err
	}
	input.AP, input.TurnStart = ap, true
	return actionmenu.Run(ruleset, input)
}

func newTurn(state State, id string) Turn {
	var who *Fighter = fighter(&state, id)
	return Turn{ID: id, APStart: who.AP, AP: who.AP, Actions: []Action{}}
}

func start(ruleset *data.Ruleset, input Input) (Result, error) {
	built, err := buildFoes(ruleset, input.Foes)
	if err != nil {
		return Result{}, err
	}
	var all []Combatant = append(slices.Clone(input.Combatants), built...)
	var combatants []encounter.Combatant
	for _, each := range all {
		combatants = append(combatants, encounter.Combatant{ID: each.ID, Initiative: each.Initiative, Agility: each.Agility, Luck: each.Luck, Rolls: each.Rolls})
	}
	started, err := encounter.Run(ruleset, encounter.Input{Operation: encounter.OperationStart, Combatants: combatants})
	if err != nil {
		return Result{}, err
	}
	var state State = State{Seed: input.Seed, Encounter: started.Encounter, Ledger: []Ledger{}}
	for _, each := range all {
		var control Control = each.Control
		if control == "" {
			control = ControlManual
		}
		state.Combatants = append(state.Combatants, Fighter{ID: each.ID, Side: each.Side, Control: control, HP: each.HP, HPMax: each.HP,
			AP: each.AP, Menu: each.Menu, Attacker: each.Attacker, Damage: each.Damage, Dice: each.Dice, Defender: each.Defender,
			Owner: each.Owner, Kind: each.Kind})
	}
	state.Turn = newTurn(state, started.Current.ID)
	if err := playAuto(ruleset, &state); err != nil {
		return Result{}, err
	}
	return view(state), nil
}

func opponents(state *State, who Fighter) []*Fighter {
	var found []*Fighter
	for index := range state.Combatants {
		if state.Combatants[index].Side != who.Side && state.Combatants[index].HP > 0 {
			found = append(found, &state.Combatants[index])
		}
	}
	return found
}

// sideStanding is the side with a fighter up, when the other has none.
func checkWinner(state *State) {
	for _, side := range []Side{SideParty, SideFoes} {
		var standing bool
		for _, each := range state.Combatants {
			if each.Side != side && each.HP > 0 {
				standing = true
			}
		}
		if !standing {
			state.Winner = Winner(side)
			return
		}
	}
}

func act(ruleset *data.Ruleset, state *State, key string) (Done, error) {
	var who Fighter = *fighter(state, state.Turn.ID)
	available, err := menu(ruleset, who, state.Turn.AP)
	if err != nil {
		return Done{}, err
	}
	var entry *actionmenu.Entry
	for index := range available.Entries {
		if available.Entries[index].Key == key {
			entry = &available.Entries[index]
		}
	}
	if entry == nil {
		return Done{}, fmt.Errorf("%q is not in the menu of %s", key, who.ID)
	}
	if !entry.Available {
		return Done{}, fmt.Errorf("%q is not available to %s: %s", key, who.ID, entry.Why)
	}
	if entry.Kind != actionmenu.KindAttack {
		return Done{}, fmt.Errorf("the arena resolves attacks; %q is a %s", key, entry.Kind)
	}
	var foes []*Fighter = opponents(state, who)
	var defenders []json.RawMessage
	for _, foe := range foes {
		var defender map[string]any
		if err := json.Unmarshal(foe.Defender, &defender); err != nil {
			return Done{}, err
		}
		defender["hp"] = foe.HP
		var encoded, _ = json.Marshal(defender)
		defenders = append(defenders, encoded)
	}
	made, err := rolls(*state, who.Dice)
	if err != nil {
		return Done{}, err
	}
	var menuInput struct {
		Loadout data.Loadout `json:"loadout"`
	}
	if err := json.Unmarshal(who.Menu, &menuInput); err != nil {
		return Done{}, err
	}
	var attacker attack.Attacker
	if err := json.Unmarshal(who.Attacker, &attacker); err != nil {
		return Done{}, err
	}
	var damage attack.Damage
	if err := json.Unmarshal(who.Damage, &damage); err != nil {
		return Done{}, err
	}
	var ap int64 = state.Turn.AP
	result, err := attack.Run(ruleset, attack.Input{Action: data.Action(key), Loadout: menuInput.Loadout, AP: &ap, Attacker: attacker, Foes: defenders, Damage: damage, Rolls: made})
	if err != nil {
		return Done{}, err
	}
	state.Draws += int64(len(result.Strikes)) * (1 + diceCount(who.Dice))
	for index, foe := range foes {
		foe.HP = result.HP[index]
	}
	state.Turn.Actions = append(state.Turn.Actions, Action{Entry: key, AP: result.AP})
	state.Turn.AP -= result.AP
	checkWinner(state)
	var strikes, _ = json.Marshal(result.Strikes)
	return Done{Entry: key, AP: result.AP, Lost: result.Lost, Strikes: strikes}, nil
}

func diceCount(dice string) int64 {
	var count, _ = strconv.ParseInt(strings.Split(dice, "d")[0], 10, 64)
	return count
}

func endTurn(ruleset *data.Ruleset, state *State, passing bool) error {
	var who Fighter = *fighter(state, state.Turn.ID)
	available, err := menu(ruleset, who, state.Turn.AP)
	if err != nil {
		return err
	}
	var left *actionmenu.Entry
	for index := range available.Entries {
		if entry := &available.Entries[index]; entry.Available && entry.AP > 0 {
			left = entry
			break
		}
	}
	var verdict Verdict
	switch {
	case left != nil && !passing:
		return fmt.Errorf("%s has %d AP and can still take %s (%d AP): end the turn with pass: true", who.ID, state.Turn.AP, left.Key, left.AP)
	case left != nil:
		verdict = VerdictPassed
	case state.Turn.AP > 0 && available.EndTurn.Held > 0:
		verdict = VerdictHeld
	default:
		verdict = VerdictSpent
	}
	state.Ledger = append(state.Ledger, Ledger{Round: state.Encounter.Round, ID: state.Turn.ID, APStart: state.Turn.APStart,
		Actions: state.Turn.Actions, APEnd: state.Turn.AP, Verdict: verdict})
	var next encounter.State = state.Encounter
	for {
		advanced, err := encounter.Run(ruleset, encounter.Input{Operation: encounter.OperationTurnEnd, Encounter: &next})
		if err != nil {
			return err
		}
		next = advanced.Encounter
		if fighter(state, next.Order[next.Turn]).HP > 0 {
			break
		}
	}
	state.Encounter = next
	if next.Round > MaxRounds {
		state.Winner = DrawWinner
		return nil
	}
	state.Turn = newTurn(*state, next.Order[next.Turn])
	return nil
}

// playAuto plays every auto fighter on turn: the first attack its AP covers until none is left,
// then it ends its turn, until a manual fighter is on turn or the fight is over.
func playAuto(ruleset *data.Ruleset, state *State) error {
	for state.Winner == "" && fighter(state, state.Turn.ID).Control == ControlAuto {
		var who Fighter = *fighter(state, state.Turn.ID)
		for state.Winner == "" {
			available, err := menu(ruleset, who, state.Turn.AP)
			if err != nil {
				return err
			}
			var pick string
			for _, entry := range available.Entries {
				if entry.Kind == actionmenu.KindAttack && entry.Available && entry.AP > 0 {
					pick = entry.Key
					break
				}
			}
			if pick == "" {
				break
			}
			if _, err := act(ruleset, state, pick); err != nil {
				break
			}
		}
		if state.Winner == "" {
			if err := endTurn(ruleset, state, true); err != nil {
				return err
			}
		}
	}
	return nil
}
