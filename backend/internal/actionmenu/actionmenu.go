// Package actionmenu is the `action_menu` command (docs/core/actions.md#the-action-menu): what an
// actor can do on its turn and what each costs. It decides nothing; picking an entry is the
// caller's next command. The Python twin is run_action_menu in ruleset/scripts/kernel_reference.py.
package actionmenu

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
	"github.com/SETA1609/riftweave-core/backend/internal/spellcraft"
)

// Kind is what an entry is; the menu lists the kinds in this order.
type Kind string

const (
	KindAction   Kind = "action"
	KindAttack   Kind = "attack"
	KindManeuver Kind = "maneuver"
	KindStance   Kind = "stance"
	KindSpell    Kind = "spell"
	KindOrder    Kind = "order"
)

var kinds = []Kind{KindAction, KindAttack, KindManeuver, KindStance, KindSpell, KindOrder}

// Why is the reason an entry cannot be taken now.
type Why string

const (
	WhyLoadout   Why = "loadout"
	WhyCondition Why = "condition"
	WhyNoSummon  Why = "no_summon"
	WhyAP        Why = "ap"
	WhyMana      Why = "mana"
	WhyStamina   Why = "stamina"
)

// The action keys the menu treats apart, the flag and grant it reads, and the hands and ranges.
const (
	keyAttack      = "attack"
	keyJab         = "jab"
	keyFullAttack  = "full_attack"
	keyCircleCut   = "circle_cut"
	keyCast        = "cast"
	keyCommand     = "command"
	keyBlock       = "block"
	keyStandUp     = "stand_up"
	flagProne      = "prone"
	grantCircleCut = "can_circle_cut"
	rangeMelee     = "melee"
	rangeRanged    = "ranged"
	prefixManeuver = "core:maneuver/"
	prefixStance   = "core:stance/"
	prefixFeature  = "core:feature/"
)

// excluded are the action rows the action kind leaves out: the attacks, cast, and command are
// listed as their own kinds.
var excluded = []string{keyAttack, keyJab, keyFullAttack, keyCircleCut, keyCast, keyCommand}

// blockOffHands are the off hands a block needs.
var blockOffHands = []string{"shield", "buckler"}

// HeldPerk is a perk the actor holds: a ref at rank 1, or { perk, rank }.
type HeldPerk struct {
	Perk string `json:"perk"`
	Rank int64  `json:"rank"`
}

// UnmarshalJSON reads a ref or { perk, rank }; a missing rank is 1.
func (held *HeldPerk) UnmarshalJSON(encoded []byte) error {
	var ref string
	if json.Unmarshal(encoded, &ref) == nil {
		*held = HeldPerk{Perk: ref, Rank: 1}
		return nil
	}
	type plain HeldPerk
	var object plain = plain{Rank: 1}
	if err := json.Unmarshal(encoded, &object); err != nil {
		return err
	}
	*held = HeldPerk(object)
	return nil
}

// Loadout is what the hands hold, with the main-hand weapon's properties a maneuver may need.
type Loadout struct {
	Main             string   `json:"main"`
	Off              string   `json:"off"`
	MainSkill        string   `json:"main_skill"`
	OffSkill         string   `json:"off_skill"`
	WeaponProperties []string `json:"weapon_properties"`
}

// Input is the `action_menu` command's input.
type Input struct {
	Actor struct {
		Attributes actor.Attributes `json:"attributes"`
		Perks      []HeldPerk       `json:"perks"`
		Spells     []string         `json:"spells"`
		Flags      []string         `json:"flags"`
	} `json:"actor"`
	Loadout   Loadout             `json:"loadout"`
	AP        int64               `json:"ap"`
	Stamina   *int64              `json:"stamina"`
	Mana      *int64              `json:"mana"`
	Summons   int64               `json:"summons"`
	TurnStart bool                `json:"turn_start"`
	Modifiers []modifier.Modifier `json:"modifiers"`
}

// Entry is one thing the actor can do, its cost, and whether it can now.
type Entry struct {
	Key       string `json:"key"`
	Kind      Kind   `json:"kind"`
	AP        int64  `json:"ap"`
	Stamina   int64  `json:"stamina"`
	Mana      *int64 `json:"mana,omitempty"`
	Attack    *int64 `json:"attack,omitempty"`
	Available bool   `json:"available"`
	Why       Why    `json:"why,omitempty"`
}

// EndTurn is the AP held and the guard it gives if the turn ends now.
type EndTurn struct {
	Held  int64 `json:"held"`
	Guard int64 `json:"guard"`
}

// Result is the menu.
type Result struct {
	Entries []Entry `json:"entries"`
	EndTurn EndTurn `json:"end_turn"`
}

// gate is one reason an entry may be out, and whether it applies.
type gate struct {
	why    Why
	failed bool
}

// menu is the input with the rows it is built from.
type menu struct {
	ruleset          *data.Ruleset
	input            *Input
	sequence         *data.AttackSequence
	modifiers        []modifier.Modifier
	maneuvers        []*data.Maneuver
	stances          []*data.StanceRow
	spells           []*data.Spell
	grantsCircleCut  bool
	commands         bool
	flags            []string
	positionByAction map[string]int
}

// Run is the `action_menu` command.
func Run(ruleset *data.Ruleset, input Input) (Result, error) {
	var loadout data.Loadout = data.Loadout{Main: input.Loadout.Main, Off: input.Loadout.Off, MainSkill: input.Loadout.MainSkill, OffSkill: input.Loadout.OffSkill}
	var sequence *data.AttackSequence = ruleset.AttackSequences.Covering(loadout.Main, loadout.Off)
	if sequence == nil {
		return Result{}, &data.NoSequenceError{Loadout: loadout}
	}
	built, err := build(ruleset, &input, sequence)
	if err != nil {
		return Result{}, err
	}
	var entries []Entry = []Entry{}
	for _, kind := range kinds {
		more, err := built.entries(kind)
		if err != nil {
			return Result{}, err
		}
		entries = append(entries, more...)
	}
	slices.SortStableFunc(entries, func(first, second Entry) int {
		return cmp.Or(
			cmp.Compare(slices.Index(kinds, first.Kind), slices.Index(kinds, second.Kind)),
			cmp.Compare(built.position(first.Key), built.position(second.Key)),
			cmp.Compare(first.Key, second.Key),
		)
	})
	return Result{Entries: entries, EndTurn: EndTurn{Held: input.AP, Guard: input.AP * ruleset.Actions.Pool.GuardPerAP}}, nil
}

// build reads the actor's perks and spells and the rows the menu needs; an undefined one is an error.
func build(ruleset *data.Ruleset, input *Input, sequence *data.AttackSequence) (*menu, error) {
	var built *menu = &menu{ruleset: ruleset, input: input, sequence: sequence, flags: input.Actor.Flags, positionByAction: map[string]int{}}
	for index, row := range ruleset.Actions.Actions.Rows() {
		built.positionByAction[row.Key] = index
	}
	var maneuverKeys, stanceKeys []string
	for _, held := range input.Actor.Perks {
		key, isCore := strings.CutPrefix(held.Perk, prefixFeature)
		var feature *data.Feature
		if isCore {
			feature, _ = ruleset.Features.Get(key)
		}
		if feature == nil {
			return nil, fmt.Errorf("perk %q is not defined", held.Perk)
		}
		encoded, err := json.Marshal(feature.EmitAt(held.Rank))
		if err != nil {
			return nil, err
		}
		var emitted []modifier.Modifier
		if err := json.Unmarshal(encoded, &emitted); err != nil {
			return nil, err
		}
		built.modifiers = append(built.modifiers, emitted...)
		for _, ref := range feature.Unlocks {
			opensAt, named := feature.UnlocksAtRank[ref]
			if !named {
				opensAt = 1
			}
			if held.Rank < opensAt {
				continue
			}
			if key, ok := strings.CutPrefix(ref, prefixManeuver); ok && !slices.Contains(maneuverKeys, key) {
				maneuverKeys = append(maneuverKeys, key)
			}
			if key, ok := strings.CutPrefix(ref, prefixStance); ok && !slices.Contains(stanceKeys, key) {
				stanceKeys = append(stanceKeys, key)
			}
		}
		built.commands = built.commands || feature.Command != nil
	}
	built.modifiers = append(built.modifiers, input.Modifiers...)
	built.grantsCircleCut = slices.Contains(modifier.Flags(built.modifiers, 0, nil), grantCircleCut)
	slices.Sort(maneuverKeys)
	for _, key := range maneuverKeys {
		row, ok := ruleset.Maneuvers.Get(key)
		if !ok {
			return nil, fmt.Errorf("maneuver %q is not defined", key)
		}
		built.maneuvers = append(built.maneuvers, row)
	}
	slices.Sort(stanceKeys)
	for _, key := range stanceKeys {
		var index int = slices.IndexFunc(ruleset.Stances.Rows, func(row data.StanceRow) bool { return row.Key == key })
		if index < 0 {
			return nil, fmt.Errorf("stance %q is not defined", key)
		}
		built.stances = append(built.stances, &ruleset.Stances.Rows[index])
	}
	for _, ref := range input.Actor.Spells {
		var key string = ref[strings.LastIndex(ref, "/")+1:]
		row, ok := ruleset.Spells.Get(key)
		if !ok {
			return nil, fmt.Errorf("spell %q is not defined", key)
		}
		built.spells = append(built.spells, row)
	}
	slices.SortFunc(built.spells, func(first, second *data.Spell) int { return cmp.Compare(first.Key, second.Key) })
	return built, nil
}

// position is an entry key's place in actions/core.json; a key not there sorts after them all.
func (built *menu) position(key string) int {
	if index, ok := built.positionByAction[key]; ok {
		return index
	}
	return len(built.positionByAction)
}

// entries are one kind's entries.
func (built *menu) entries(kind Kind) ([]Entry, error) {
	switch kind {
	case KindAction:
		return built.actionEntries()
	case KindAttack:
		return built.attackEntries()
	case KindManeuver:
		return built.maneuverEntries()
	case KindStance:
		return built.stanceEntries(), nil
	case KindSpell:
		return built.spellEntries()
	case KindOrder:
		return built.orderEntries()
	}
	return nil, fmt.Errorf("no entries of kind %q", kind)
}

// costed is an entry's AP: its base after the modifiers on its own key, never below 0.
func (built *menu) costed(key string, base int64) (int64, error) {
	var apply *modifier.Applier = modifier.On(built.modifiers, built.ruleset.Origins)
	value := apply.To(key, base)
	if err := apply.Err(); err != nil {
		return 0, err
	}
	return max(value, 0), nil
}

// entry is one entry: the gates first, in order, then the AP left, the mana given (a spell),
// and the stamina given. The first that applies is the why.
func (built *menu) entry(key string, kind Kind, ap int64, gates []gate, spellMana *int64) Entry {
	var stamina int64 = ap * built.ruleset.StaminaPerAP
	gates = append(gates, gate{WhyAP, ap > built.input.AP})
	if spellMana != nil {
		gates = append(gates, gate{WhyMana, built.input.Mana != nil && *spellMana > *built.input.Mana})
	}
	if built.input.Stamina != nil {
		gates = append(gates, gate{WhyStamina, stamina > *built.input.Stamina})
	}
	var result Entry = Entry{Key: key, Kind: kind, AP: ap, Stamina: stamina, Mana: spellMana, Available: true}
	for _, current := range gates {
		if current.failed {
			result.Available, result.Why = false, current.why
			break
		}
	}
	return result
}

// actionGates are the gates an action row has besides its cost.
func (built *menu) actionGates(key string) []gate {
	switch key {
	case keyBlock:
		return []gate{{WhyLoadout, !slices.Contains(blockOffHands, built.input.Loadout.Off)}}
	case keyStandUp:
		return []gate{{WhyCondition, !slices.Contains(built.flags, flagProne)}}
	}
	return nil
}

func (built *menu) actionEntries() ([]Entry, error) {
	var entries []Entry
	for _, row := range built.ruleset.Actions.Actions.Rows() {
		if slices.Contains(excluded, row.Key) {
			continue
		}
		// aimed is the attack's AP plus its own (adds_to: attack).
		var base int64 = row.Cost
		if row.AddsTo == keyAttack {
			base = built.sequence.AP + row.Cost
		}
		ap, err := built.costed(row.Key, base)
		if err != nil {
			return nil, err
		}
		entries = append(entries, built.entry(row.Key, KindAction, ap, built.actionGates(row.Key), nil))
	}
	return entries, nil
}

func (built *menu) attackEntries() ([]Entry, error) {
	jabRow, err := built.ruleset.Actions.Actions.Require("action", keyJab)
	if err != nil {
		return nil, err
	}
	var jab int64 = jabRow.Cost
	if built.sequence.Jab != nil {
		jab = built.sequence.Jab.AP
	}
	var full int64 = built.sequence.AP + built.ruleset.AttackSequences.FullAttack.MinExtraAP
	var specs = []struct {
		key   string
		base  int64
		gates []gate
	}{
		{keyAttack, built.sequence.AP, nil},
		{keyJab, jab, []gate{{WhyLoadout, built.sequence.Jab == nil}}},
		{keyFullAttack, full, nil},
	}
	if built.grantsCircleCut {
		specs = append(specs, struct {
			key   string
			base  int64
			gates []gate
		}{keyCircleCut, full, []gate{{WhyLoadout, !slices.Contains(built.ruleset.AttackSequences.CircleCut.Main, built.input.Loadout.Main)}}})
	}
	var entries []Entry
	for _, spec := range specs {
		ap, err := built.costed(spec.key, spec.base)
		if err != nil {
			return nil, err
		}
		entries = append(entries, built.entry(spec.key, KindAttack, ap, spec.gates, nil))
	}
	return entries, nil
}

func (built *menu) maneuverEntries() ([]Entry, error) {
	var attackRange string = rangeMelee
	if slices.Contains(built.ruleset.AttackSequences.RangedHands, built.input.Loadout.Main) {
		attackRange = rangeRanged
	}
	var entries []Entry
	for _, row := range built.maneuvers {
		var misfit bool = len(row.Ranges) > 0 && !slices.Contains(row.Ranges, attackRange)
		if len(row.WeaponProperties) > 0 && !slices.ContainsFunc(row.WeaponProperties, func(property string) bool {
			return slices.Contains(built.input.Loadout.WeaponProperties, property)
		}) {
			misfit = true
		}
		action, err := built.ruleset.Actions.Actions.Require("action", row.Modifies)
		if err != nil {
			return nil, err
		}
		// The cost of the action it modifies (the loadout's attack AP for an attack, the attack's
		// plus its own for aimed), plus the maneuver's own AP, at least 1.
		var base int64 = action.Cost
		switch {
		case row.Modifies == keyAttack:
			base = built.sequence.AP
		case action.AddsTo == keyAttack:
			base = built.sequence.AP + action.Cost
		}
		var entry Entry = built.entry(row.Key, KindManeuver, max(base+row.AP, 1), []gate{{WhyLoadout, misfit}}, nil)
		var attack int64 = row.Attack
		entry.Attack = &attack
		entries = append(entries, entry)
	}
	return entries, nil
}

func (built *menu) stanceEntries() []Entry {
	var rules = &built.ruleset.Stances.Rules
	var ap int64 = rules.MidTurnAP
	if built.input.TurnStart {
		ap = rules.TurnStartAP
	}
	var loadout data.Loadout = data.Loadout{Main: built.input.Loadout.Main, Off: built.input.Loadout.Off, MainSkill: built.input.Loadout.MainSkill, OffSkill: built.input.Loadout.OffSkill}
	var entries []Entry
	for _, row := range built.stances {
		entries = append(entries, built.entry(row.Key, KindStance, ap, []gate{{WhyLoadout, row.Misfit(loadout) != nil}}, nil))
	}
	return entries
}

func (built *menu) spellEntries() ([]Entry, error) {
	var entries []Entry
	for _, row := range built.spells {
		ap, err := spellcraft.CastAP(built.ruleset, row.Level, built.modifiers)
		if err != nil {
			return nil, err
		}
		mana, err := spellcraft.SpellMana(built.ruleset, row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, built.entry(row.Key, KindSpell, ap, nil, &mana))
	}
	return entries, nil
}

func (built *menu) orderEntries() ([]Entry, error) {
	if !built.commands {
		return nil, nil
	}
	row, err := built.ruleset.Actions.Actions.Require("action", keyCommand)
	if err != nil {
		return nil, err
	}
	ap, err := built.costed(keyCommand, row.Cost)
	if err != nil {
		return nil, err
	}
	return []Entry{built.entry(keyCommand, KindOrder, ap, []gate{{WhyNoSummon, built.input.Summons < 1}}, nil)}, nil
}
