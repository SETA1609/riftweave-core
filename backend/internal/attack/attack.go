// Package attack runs one attack action by loadout (docs/core/combat.md#attacks-by-loadout):
// the attack, the jab, the full attack, or the circle cut. The loadout's row of
// attack_sequences/core.json gives the AP and the strikes; perks add strikes or soften the
// penalties through modifier targets; each strike is its own roll through package combat.
package attack

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/combat"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/formula"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
)

// Attacker is who makes the strikes.
type Attacker struct {
	Skill int64 `json:"skill"`
	// OffSkill is the off-hand weapon skill; nil reads the main-hand skill.
	OffSkill   *int64           `json:"off_skill"`
	Attributes actor.Attributes `json:"attributes"`
	Flags      []string         `json:"flags"`
	// WeaponProperties and WeaponEffects are the main-hand weapon's, as in combat.
	WeaponProperties []string             `json:"weapon_properties"`
	WeaponEffects    []data.AppliedEffect `json:"weapon_effects"`
	// OffWeaponProperties and OffWeaponEffects are the off-hand weapon's; left out, it has
	// none (an off-hand weapon never borrows the main hand's bane or binding).
	OffWeaponProperties []string             `json:"off_weapon_properties"`
	OffWeaponEffects    []data.AppliedEffect `json:"off_weapon_effects"`
	// ShieldDR is the carried shield's DR, which a Boss Strike bash adds to its damage roll.
	ShieldDR *int64 `json:"shield_dr"`
	// Perks are the attacker's perk refs, which every strike reads for a rider, as in combat.
	Perks []string `json:"perks"`
	// Maneuvers are the maneuvers a monster's sheet lists, as in combat.
	Maneuvers []string `json:"maneuvers"`
	// Modifiers are the attacker's perks and fighting stance: adds on full_attack_strikes,
	// full_attack_off_strikes, mainhand_penalty, offhand_penalty, attack_roll,
	// attack_single_opponent, attack_after_parry, and unarmed_damage, and the carry, circle
	// cut, off_hand_parries, and carry_on_crit grants.
	Modifiers []modifier.Modifier `json:"modifiers"`
}

// Damage is a hand's damage type and the attribute that modifies it.
type Damage struct {
	Type    string `json:"type"`
	Ability string `json:"ability"`
}

// Roll is one strike's attack and damage roll.
type Roll struct {
	Attack int64 `json:"attack"`
	Damage int64 `json:"damage"`
}

// The opportunity attack (docs/core/combat.md#opportunity-attacks), and why one did not fire.
const (
	ActionOpportunity = "opportunity"
	// actionAttack is the action an opportunity attack runs: the loadout's attack.
	actionAttack = data.ActionAttack

	ReasonDisengaged     = "disengaged"
	ReasonNoReactionLeft = "no_reaction_left"

	// reactionsFromAGI is the flag that makes the AGI modifier the most reactions between two turns,
	// and reactionsPerRound the modifier target that adds to it (Phalanx).
	reactionsFromAGI  = "reactions_from_agi"
	reactionsPerRound = "reactions_per_round"
)

// Input is the `attack_sequence` command's input.
type Input struct {
	Action    data.Action         `json:"action"`
	Loadout   data.Loadout        `json:"loadout"`
	AP        *int64              `json:"ap"`
	Attacker  Attacker            `json:"attacker"`
	Foes      []json.RawMessage   `json:"foes"`
	Damage    Damage              `json:"damage"`
	OffDamage *Damage             `json:"off_damage"`
	Rolls     []Roll              `json:"rolls"`
	Targets   []int64             `json:"targets"`
	Modifiers []modifier.Modifier `json:"modifiers"`
	// Situations and Summoning go to every strike, as in combat (flanking, beside_summon, ...).
	Situations []string `json:"situations"`
	Summoning  bool     `json:"summoning"`
	// AfterParry is Espada y Daga's opening: the attacker parried a hit since their last strike.
	AfterParry bool `json:"after_parry"`
	// AfterBlock is Boss Strike's last tier: the attacker just blocked a hit in their band.
	AfterBlock bool `json:"after_block"`
	// Disengaged is a foe that left reach with Disengage, and ReactionsUsed the reactions the
	// attacker already used since its last turn; both read only by an opportunity attack (GD_S19_04).
	Disengaged    bool  `json:"disengaged"`
	ReactionsUsed int64 `json:"reactions_used"`
	// Ammunition is the rounds each ranged hand carries; a hand left out is not counted
	// (docs/core/combat.md#ranged-loadouts, GD_S17_05).
	Ammunition *HandRounds `json:"ammunition"`
	// Maneuver is an attack_sequence maneuver made with the attack action (Split Nock, GD_S17_06).
	Maneuver string `json:"maneuver"`
	// RangeBand is the band the attack is made at, read by a maneuver that names one (Arrow Storm).
	RangeBand string `json:"range_band"`
}

// StrikeResult is one strike made.
type StrikeResult struct {
	Hand    data.Hand    `json:"hand"`
	Foe     int64        `json:"foe"`
	Attack  int64        `json:"attack"`
	Outcome data.Outcome `json:"outcome"`
	Target  int64        `json:"target"`
	Margin  *int64       `json:"margin"`
	Crit    bool         `json:"crit"`
	Damage  int64        `json:"damage"`
	HP      int64        `json:"hp"`
	Carried bool         `json:"carried"`
	Free    bool         `json:"free"`
	Scissor bool         `json:"scissor"`
	// WeaponEffects are the effects that landed, listed only when the strike's hand has any.
	WeaponEffects *[]json.RawMessage `json:"weapon_effects,omitempty"`
	// Bash marks an off-hand strike made with the shield (Boss Strike), and StaggerAP is the AP
	// it costs the target. Both are left out on any other strike.
	Bash      bool   `json:"bash,omitempty"`
	StaggerAP *int64 `json:"stagger_ap,omitempty"`
	// Rider, Effects, Events, and Save are a rider perk's attempt on the strike, as in combat;
	// left out on a strike no rider rides.
	Rider   string             `json:"rider,omitempty"`
	Effects *[]json.RawMessage `json:"effects,omitempty"`
	Events  *[]string          `json:"events,omitempty"`
	Save    *combat.Save       `json:"save,omitempty"`
}

// Result is the action's outcome.
type Result struct {
	Action   data.Action    `json:"action"`
	Sequence string         `json:"sequence"`
	AP       int64          `json:"ap"`
	Stamina  int64          `json:"stamina"`
	Strikes  []StrikeResult `json:"strikes"`
	HP       []int64        `json:"hp"`
	Lost     int64          `json:"lost"`
	// Zone is the area an attack_sequence maneuver's strikes fell on (Arrow Storm); left out otherwise.
	Zone *data.ManeuverArea `json:"zone,omitempty"`
	// Ammunition, Reloads, and Stopped come with the ammunition input: the rounds each counted
	// hand has left, the reloads a full attack made from its AP, and the strikes it did not make.
	Ammunition *HandRounds `json:"ammunition,omitempty"`
	Reloads    *int64      `json:"reloads,omitempty"`
	Stopped    *int64      `json:"stopped,omitempty"`
	// Fired and Reason are an opportunity attack's: whether it fired, and why not. Left out on an
	// attack on the actor's own turn.
	Fired  *bool  `json:"fired,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// reactionsMost is the reactions an actor has between two of its turns: reactions_per_round, or the
// AGI modifier (at least 1) with reactions_from_agi, then its reactions_per_round modifiers (Phalanx).
func reactionsMost(ruleset *data.Ruleset, attacker Attacker) (int64, error) {
	var most int64 = ruleset.Actions.Pool.ReactionsPerRound
	if slices.Contains(modifier.Flags(attacker.Modifiers, 0, nil), reactionsFromAGI) {
		agility, err := ruleset.AttributeModifier.Evaluate(nil, formula.Variable{Name: "attribute", Value: attacker.Attributes.Get(actor.Agility)})
		if err != nil {
			return 0, err
		}
		most = max(1, agility)
	}
	var apply *modifier.Applier = modifier.On(attacker.Modifiers, ruleset.Origins)
	value := apply.To(reactionsPerRound, most)
	if err := apply.Err(); err != nil {
		return 0, err
	}
	return value, nil
}

// runOpportunity is an opportunity attack: one melee attack of the loadout when a foe leaves reach
// without disengaging, a reaction at no AP. With no reaction left, or a foe that disengaged, it does
// not fire and nothing is spent.
// HandRounds is the rounds per hand of a ranged loadout.
type HandRounds struct {
	Main *combat.Ammunition `json:"main,omitempty"`
	Off  *combat.Ammunition `json:"off,omitempty"`
}

// of is the hand's rounds, nil when the hand is not counted.
func (rounds *HandRounds) of(hand data.Hand) **combat.Ammunition {
	if hand == data.HandOff {
		return &rounds.Off
	}
	return &rounds.Main
}

// ReasonRanged is an opportunity a ranged main hand does not make.
const ReasonRanged = "ranged"

// emptyHands are what an other hand holds when a reload is not one-handed.
var emptyHands = []string{string(data.HandEmpty), "two_handed"}

func runOpportunity(ruleset *data.Ruleset, input Input) (Result, error) {
	var row *data.AttackSequence = ruleset.AttackSequences.Covering(input.Loadout.Main, input.Loadout.Off)
	if row == nil {
		return Result{}, &data.NoSequenceError{Loadout: input.Loadout}
	}
	most, err := reactionsMost(ruleset, input.Attacker)
	if err != nil {
		return Result{}, err
	}
	var reason string
	if slices.Contains(ruleset.AttackSequences.RangedHands, input.Loadout.Main) {
		reason = ReasonRanged
	} else if input.Disengaged {
		reason = ReasonDisengaged
	} else if input.ReactionsUsed >= most {
		reason = ReasonNoReactionLeft
	}
	if reason != "" {
		var hp []int64 = make([]int64, len(input.Foes))
		for index, encoded := range input.Foes {
			var foe combat.Defender
			if err := json.Unmarshal(encoded, &foe); err != nil {
				return Result{}, fmt.Errorf("foe %d: %w", index, err)
			}
			hp[index] = foe.HitPoints
		}
		var fired bool
		return Result{Action: input.Action, Sequence: row.Key, Strikes: []StrikeResult{}, HP: hp, Fired: &fired, Reason: reason}, nil
	}
	var inner Input = input
	inner.Action, inner.AP, inner.Disengaged, inner.ReactionsUsed = actionAttack, nil, false, 0
	result, err := Run(ruleset, inner)
	if err != nil {
		return Result{}, err
	}
	var fired bool = true
	result.Action, result.AP, result.Stamina, result.Fired = input.Action, 0, 0, &fired
	return result, nil
}

// Run is the `attack_sequence` command: the set-up, then each strike of the queue in turn.
func Run(ruleset *data.Ruleset, input Input) (Result, error) {
	rules, known := actionTable[string(input.Action)]
	if !known {
		return Result{}, &data.NotDefinedError{Kind: "action", Key: string(input.Action)}
	}
	if rules.opportunity {
		return runOpportunity(ruleset, input)
	}
	var sq sequence
	sq.ruleset, sq.input, sq.rules = ruleset, input, rules
	if err := sq.begin(); err != nil {
		return Result{}, err
	}
	if err := sq.decodeFoes(); err != nil {
		return Result{}, err
	}
	if err := sq.aimStrikes(); err != nil {
		return Result{}, err
	}
	if err := sq.reloadSetUp(); err != nil {
		return Result{}, err
	}
	if err := sq.ready(); err != nil {
		return Result{}, err
	}
	for index := 0; index < len(sq.queue); index++ {
		stop, err := sq.step(index)
		if err != nil {
			return Result{}, err
		}
		if stop {
			break
		}
	}
	sq.finish()
	return sq.result, nil
}

// zoneOf is the area a maneuver's strikes fall on (Arrow Storm), nil for none or no maneuver.
func zoneOf(ruleset *data.Ruleset, key string) *data.ManeuverArea {
	if made, known := ruleset.Maneuvers.Get(key); known {
		return made.Area
	}
	return nil
}
