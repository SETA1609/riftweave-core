// Package attack runs one attack action by loadout (docs/core/combat.md#attacks-by-loadout):
// the attack, the jab, the full attack, or the circle cut. The loadout's row of
// attack_sequences/core.json gives the AP and the strikes; perks add strikes or soften the
// penalties through modifier targets; each strike is its own roll through package combat.
package attack

import (
	"encoding/json"
	"fmt"
	"math"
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

type planned struct {
	hand    data.Hand
	attack  int64
	foe     int64
	free    bool
	carried bool
}

// soften is a negative strike value after mainhand_penalty or offhand_penalty, never past 0.
func soften(value, softening int64) int64 {
	if value < 0 {
		return min(value+softening, 0)
	}
	return value
}

// plan is the action's strikes in order, as hand and attack value, and the AP it spends.
func plan(ruleset *data.Ruleset, input *Input, row *data.AttackSequence, flags []string, on func(string) (int64, error)) ([]planned, int64, error) {
	var sequences *data.AttackSequences = &ruleset.AttackSequences
	mainSoft, err := on("mainhand_penalty")
	if err != nil {
		return nil, 0, err
	}
	offSoft, err := on("offhand_penalty")
	if err != nil {
		return nil, 0, err
	}
	var softening map[data.Hand]int64 = map[data.Hand]int64{data.HandMain: mainSoft, data.HandOff: offSoft}
	var table []planned = make([]planned, 0, len(row.Strikes))
	for _, strike := range row.Strikes {
		table = append(table, planned{hand: strike.Hand, attack: soften(strike.Attack, softening[strike.Hand])})
	}
	switch input.Action {
	case data.ActionAttack, data.ActionJab:
		var cost int64 = row.AP
		if input.Action == data.ActionJab {
			if row.Jab == nil {
				return nil, 0, fmt.Errorf("a jab needs a weapon in the off hand (%s has none)", row.Key)
			}
			table, cost = []planned{{hand: data.HandOff, attack: soften(row.Jab.Attack, offSoft)}}, row.Jab.AP
		}
		if input.AP != nil && *input.AP < cost {
			return nil, 0, fmt.Errorf("%s needs %d AP", input.Action, cost)
		}
		return table, cost, nil
	}
	var need int64 = row.AP + sequences.FullAttack.MinExtraAP
	if input.AP == nil || *input.AP < need {
		return nil, 0, fmt.Errorf("%s needs %d AP", input.Action, need)
	}
	if input.Action == data.ActionCircleCut {
		if !slices.Contains(flags, data.PropertyCanCircleCut) {
			return nil, 0, &data.MissingInputError{Subject: "circle_cut", Needs: "a perk that grants can_circle_cut"}
		}
		if !slices.Contains(sequences.CircleCut.Main, input.Loadout.Main) {
			return nil, 0, &data.MissingInputError{Subject: "circle_cut", Needs: either(sequences.CircleCut.Main)}
		}
		var strikes []planned = make([]planned, len(input.Foes))
		for index := range strikes {
			strikes[index] = planned{hand: data.HandMain, attack: sequences.CircleCut.Attack}
		}
		return strikes, *input.AP, nil
	}
	extra, err := on("full_attack_strikes")
	if err != nil {
		return nil, 0, err
	}
	var count int64 = max(min(extra, int64(len(sequences.FullAttack.ExtraMainAttacks))), 0)
	for _, value := range sequences.FullAttack.ExtraMainAttacks[:count] {
		table = append(table, planned{hand: data.HandMain, attack: value})
	}
	offExtra, err := on("full_attack_off_strikes")
	if err != nil {
		return nil, 0, err
	}
	for _, strike := range table {
		if strike.hand == data.HandOff {
			if offExtra >= 1 {
				table = append(table, planned{hand: data.HandOff, attack: strike.attack + sequences.FullAttack.ExtraOffAttack})
			}
			break
		}
	}
	if slices.Contains(flags, data.PropertyOffHandParry) {
		// Espada y Daga: the off-hand weapon parries instead of striking in a full attack.
		table = slices.DeleteFunc(table, func(strike planned) bool { return strike.hand == data.HandOff })
	}
	return table, *input.AP, nil
}

// planWithManeuver is the plan, then the attack_sequence maneuver it is made as, if any.
func planWithManeuver(ruleset *data.Ruleset, input *Input, row *data.AttackSequence, flags []string, on func(string) (int64, error)) ([]planned, int64, error) {
	strikes, actionPoints, err := plan(ruleset, input, row, flags, on)
	if err != nil {
		return nil, 0, err
	}
	return withManeuver(ruleset, input, strikes, actionPoints)
}

// withManeuver is the attack made as an attack_sequence maneuver (Split Nock,
// docs/core/actions.md#ranged-maneuvers): its strikes of the main hand, each at its attack, for
// the attack's AP plus its own. Without a maneuver the plan stands.
func withManeuver(ruleset *data.Ruleset, input *Input, strikes []planned, cost int64) ([]planned, int64, error) {
	if input.Maneuver == "" {
		return strikes, cost, nil
	}
	maneuver, err := ruleset.Maneuvers.Require("maneuver", input.Maneuver)
	if err != nil {
		return nil, 0, err
	}
	if err := ruleset.CheckManeuver(maneuver, data.ManeuverAttackSequence, data.AtRankOne(input.Attacker.Perks), input.Attacker.Maneuvers); err != nil {
		return nil, 0, err
	}
	if input.Action != data.ActionAttack {
		return nil, 0, fmt.Errorf("a maneuver is made with the attack action")
	}
	if len(maneuver.Loadouts) > 0 && !slices.Contains(maneuver.Loadouts, input.Loadout.Main) {
		return nil, 0, &data.MissingInputError{Subject: maneuver.Key, Needs: either(maneuver.Loadouts)}
	}
	for _, property := range maneuver.WeaponProperties {
		if !slices.Contains(input.Attacker.WeaponProperties, property) {
			return nil, 0, &data.MissingInputError{Subject: maneuver.Key, Needs: "a " + property + " weapon"}
		}
	}
	if maneuver.RangeBand != "" && input.RangeBand != maneuver.RangeBand {
		return nil, 0, fmt.Errorf("%s is made at %s range", maneuver.Key, maneuver.RangeBand)
	}
	var actionPoints int64 = max(cost+maneuver.AP, 1)
	if input.AP != nil && *input.AP < actionPoints {
		return nil, 0, fmt.Errorf("%s needs %d AP", maneuver.Key, actionPoints)
	}
	if maneuver.SpendsAll && input.AP != nil {
		actionPoints = *input.AP
	}
	if maneuver.Area != nil {
		// Every creature in the zone (each foe given) takes at least one strike.
		for foe := range input.Foes {
			if !slices.Contains(input.Targets, int64(foe)) {
				return nil, 0, fmt.Errorf("%s strikes every creature in the zone", maneuver.Key)
			}
		}
	}
	var made []planned = make([]planned, max(maneuver.Strikes, 1))
	for index := range made {
		made[index] = planned{hand: data.HandMain, attack: maneuver.Attack}
	}
	return made, actionPoints, nil
}

// either names the main hands as "a two_handed main hand or ...".
func either(mains []string) string {
	var text string
	for index, main := range mains {
		if index > 0 {
			text += " or "
		}
		text += "a " + main + " main hand"
	}
	return text
}

// Run is the `attack_sequence` command.
func Run(ruleset *data.Ruleset, input Input) (Result, error) {
	switch input.Action {
	case ActionOpportunity:
		return runOpportunity(ruleset, input)
	case data.ActionAttack, data.ActionJab, data.ActionFullAttack, data.ActionCircleCut:
	default:
		return Result{}, &data.NotDefinedError{Kind: "action", Key: string(input.Action)}
	}
	var row *data.AttackSequence = ruleset.AttackSequences.Covering(input.Loadout.Main, input.Loadout.Off)
	if row == nil {
		return Result{}, &data.NoSequenceError{Loadout: input.Loadout}
	}
	var flags []string = modifier.Flags(input.Attacker.Modifiers, 0, nil)
	var apply *modifier.Applier = modifier.On(input.Attacker.Modifiers, ruleset.Origins)
	var on func(string) (int64, error) = func(target string) (int64, error) {
		value := apply.To(target, 0)
		return value, apply.Err()
	}
	// Boss Strike: from its jab tier a jab with a shield is a bash, and from its attack tier
	// the attack strikes with the shield too, as the row of a light off-hand weapon.
	var bash = &ruleset.AttackSequences.ShieldBash
	tier, err := on("boss_strike")
	if err != nil {
		return Result{}, err
	}
	var needed int64 = bash.Tiers.Attack
	if input.Action == data.ActionJab {
		needed = bash.Tiers.Jab
	}
	var bashing bool = slices.Contains(bash.Off, input.Loadout.Off) && tier >= needed && input.Action != data.ActionCircleCut
	if bashing {
		if input.Attacker.ShieldDR == nil {
			return Result{}, &data.MissingInputError{Subject: "a shield bash", Needs: "shield_dr"}
		}
		// The bash rolls on the Shields skill, never silently on the main-hand weapon's.
		if input.Attacker.OffSkill == nil {
			return Result{}, &data.MissingInputError{Subject: "a shield bash", Needs: "off_skill"}
		}
		var asLight data.Loadout = input.Loadout
		asLight.Off = bash.AsOff
		if row = ruleset.AttackSequences.Covering(asLight.Main, asLight.Off); row == nil {
			return Result{}, &data.NoSequenceError{Loadout: asLight}
		}
		if input.Action == data.ActionJab && input.AfterBlock && tier >= bash.Tiers.AfterBlock && row.Jab != nil {
			var cheap data.AttackSequence = *row
			var jab data.Jab = *row.Jab
			jab.AP = bash.AfterBlockAP
			cheap.Jab = &jab
			row = &cheap
		}
	}
	strikes, actionPoints, err := planWithManeuver(ruleset, &input, row, flags, on)
	if err != nil {
		return Result{}, err
	}
	// Ranged loadouts (GD_S17_05): a hand of a ranged kind strikes at range, and a melee strike
	// reaches only a foe in reach.
	var ranged map[data.Hand]bool = map[data.Hand]bool{
		data.HandMain: slices.Contains(ruleset.AttackSequences.RangedHands, input.Loadout.Main),
		data.HandOff:  slices.Contains(ruleset.AttackSequences.RangedHands, input.Loadout.Off),
	}
	var foes []combat.Defender = make([]combat.Defender, len(input.Foes))
	var inReach []bool = make([]bool, len(input.Foes))
	for index, encoded := range input.Foes {
		var reach struct {
			InReach *bool `json:"in_reach"`
		}
		if err := json.Unmarshal(encoded, &foes[index]); err != nil {
			return Result{}, fmt.Errorf("foe %d: %w", index, err)
		}
		if err := json.Unmarshal(encoded, &reach); err != nil {
			return Result{}, fmt.Errorf("foe %d: %w", index, err)
		}
		inReach[index] = reach.InReach == nil || *reach.InReach
	}
	var aims []int64
	switch input.Action {
	case data.ActionFullAttack:
		aims = make([]int64, len(strikes))
	case data.ActionCircleCut:
		var near []planned
		for index := range foes {
			if inReach[index] {
				aims, near = append(aims, int64(index)), append(near, strikes[index])
			}
		}
		strikes = near
	default:
		aims = input.Targets
		if aims == nil {
			aims = make([]int64, len(strikes))
		}
		if len(aims) != len(strikes) {
			return Result{}, fmt.Errorf("targets names %d foes for %d strikes", len(aims), len(strikes))
		}
	}
	for index, aim := range aims {
		if aim < 0 || aim >= int64(len(foes)) {
			return Result{}, fmt.Errorf("target %d is not a foe in reach", aim)
		}
		if foes[aim].HitPoints == 0 {
			return Result{}, fmt.Errorf("foe %d is already down", aim)
		}
		if !ranged[strikes[index].hand] && !inReach[aim] {
			return Result{}, fmt.Errorf("foe %d is out of reach for a melee strike", aim)
		}
	}
	// Ammunition per hand: a counted ranged hand spends a round a strike, and a loading one
	// reloads first; in a full attack the reload spends the budget over the attack AP.
	var counted HandRounds
	if input.Ammunition != nil {
		for _, hand := range []data.Hand{data.HandMain, data.HandOff} {
			if given := *input.Ammunition.of(hand); given != nil && ranged[hand] {
				var copied combat.Ammunition = *given
				*counted.of(hand) = &copied
			}
		}
	}
	var loading map[data.Hand]bool = map[data.Hand]bool{
		data.HandMain: slices.Contains(input.Attacker.WeaponProperties, data.PropertyLoading),
		data.HandOff:  slices.Contains(input.Attacker.OffWeaponProperties, data.PropertyLoading),
	}
	reloadAction, err := ruleset.Actions.Actions.Require("action", "reload")
	if err != nil {
		return Result{}, err
	}
	reloadAdd, err := on("reload")
	if err != nil {
		return Result{}, err
	}
	var reloadCost func(data.Hand) int64 = func(hand data.Hand) int64 {
		var other string = input.Loadout.Main
		if hand == data.HandMain {
			other = input.Loadout.Off
		}
		var extra int64
		if !slices.Contains(emptyHands, other) {
			extra = ruleset.AttackSequences.FullAttack.OneHandedReloadExtra
		}
		return max(reloadAction.Cost+reloadAdd, 0) + extra
	}
	var budget int64
	if input.Action == data.ActionFullAttack {
		budget = actionPoints - row.AP
	}
	var reloads, stopped int64
	var hitPoints []int64 = make([]int64, len(foes))
	for index := range foes {
		hitPoints[index] = foes[index].HitPoints
	}
	// reachable is a standing foe the hand may strike: any in range for a ranged hand, one in
	// reach for a melee hand.
	var reachable func(data.Hand, int) bool = func(hand data.Hand, foe int) bool {
		return hitPoints[foe] > 0 && (ranged[hand] || inReach[foe])
	}
	// A circle cut strikes each foe once, so nothing carries.
	var carries int64
	switch {
	case input.Action == data.ActionCircleCut:
	case slices.Contains(flags, string(data.ActionReapingArc)):
		carries = math.MaxInt64
	case slices.Contains(flags, data.PropertyCarryThrough):
		carries = 1
	}
	for index := range strikes {
		strikes[index].foe = aims[index]
	}
	var queue []planned = strikes
	// A fighting stance's attack terms: attack_roll on every strike, attack_single_opponent
	// with one foe in reach, attack_after_parry on the first main-hand strike after a parry,
	// and unarmed_damage on an empty main hand.
	var stanceAttack []modifier.Modifier = modifier.Target(input.Attacker.Modifiers, "attack_roll")
	if len(foes) == 1 {
		stanceAttack = append(stanceAttack, modifier.Target(input.Attacker.Modifiers, "attack_single_opponent")...)
	}
	var afterParry []modifier.Modifier
	if input.AfterParry {
		afterParry = modifier.Target(input.Attacker.Modifiers, "attack_after_parry")
	}
	var unarmed int64
	if input.Loadout.Main == string(data.HandEmpty) {
		if unarmed, err = on("unarmed_damage"); err != nil {
			return Result{}, err
		}
	}
	var asAttackRoll func([]modifier.Modifier) []modifier.Modifier = func(mods []modifier.Modifier) []modifier.Modifier {
		var renamed []modifier.Modifier = make([]modifier.Modifier, len(mods))
		for index, mod := range mods {
			renamed[index] = mod
			renamed[index].Target = "attack_roll"
		}
		return renamed
	}
	var rolls []Roll = input.Rolls
	var struckByMain map[int64]bool = map[int64]bool{}
	var scissorLeft bool = input.Action == data.ActionFullAttack && slices.Contains(flags, data.PropertyScissorCut)
	var result Result = Result{Action: input.Action, Sequence: row.Key, AP: actionPoints, Strikes: []StrikeResult{}, HP: hitPoints}
	result.Zone = zoneOf(ruleset, input.Maneuver)
	for index := 0; index < len(queue); index++ {
		var strike *planned = &queue[index]
		var carried bool = strike.carried
		if hitPoints[strike.foe] == 0 {
			var standing int64 = -1
			for foe := range hitPoints {
				if reachable(strike.hand, foe) {
					standing = int64(foe)
					break
				}
			}
			if carries == 0 || standing < 0 {
				result.Lost++
				continue
			}
			carries--
			carried = true
			if input.Action == data.ActionFullAttack {
				for later := index; later < len(queue); later++ {
					queue[later].foe = standing
				}
			}
			strike.foe = standing
		}
		if rounds := *counted.of(strike.hand); rounds != nil {
			var loaded bool = rounds.Loaded != nil && *rounds.Loaded
			if rounds.Rounds > 0 && loading[strike.hand] && !loaded && input.Action == data.ActionFullAttack && budget >= reloadCost(strike.hand) {
				budget -= reloadCost(strike.hand)
				reloads++
				loaded = true
			}
			if rounds.Rounds <= 0 || (loading[strike.hand] && !loaded) {
				if input.Action != data.ActionFullAttack {
					var why string = "must reload first"
					if rounds.Rounds <= 0 {
						why = "has no rounds left"
					}
					return Result{}, fmt.Errorf("the %s-hand weapon %s", strike.hand, why)
				}
				stopped = int64(len(queue) - index)
				break
			}
			rounds.Rounds--
			if loading[strike.hand] {
				var spent bool
				rounds.Loaded = &spent
			}
		}
		if len(rolls) == 0 {
			return Result{}, fmt.Errorf("the %s needs a roll for strike %d", input.Action, len(result.Strikes)+1)
		}
		var roll Roll = rolls[0]
		rolls = rolls[1:]
		var foe int64 = strike.foe
		// A shield has no weapon dice, so a bash is never the Scissor Cut strike.
		var scissor bool = scissorLeft && strike.hand == data.HandOff && struckByMain[foe] && !bashing
		var damage Damage = input.Damage
		var skill int64 = input.Attacker.Skill
		var properties []string = input.Attacker.WeaponProperties
		var effects []data.AppliedEffect = input.Attacker.WeaponEffects
		if strike.hand == data.HandOff {
			if input.OffDamage != nil {
				damage = *input.OffDamage
			}
			if input.Attacker.OffSkill != nil {
				skill = *input.Attacker.OffSkill
			}
			properties, effects = input.Attacker.OffWeaponProperties, input.Attacker.OffWeaponEffects
		}
		var damageRoll int64 = roll.Damage + unarmed
		if scissor {
			damageRoll *= 2
		}
		var isBash bool = bashing && strike.hand == data.HandOff
		var perks []string = input.Attacker.Perks
		if isBash {
			// A shield has no weapon attribute, so no rider rides a bash (GD_S05_04).
			damage, damageRoll, perks = Damage{Type: bash.DamageType}, *input.Attacker.ShieldDR+roll.Damage, nil
		}
		var strikeModifiers []modifier.Modifier = slices.Clone(input.Modifiers)
		if strike.attack != 0 {
			strikeModifiers = append(strikeModifiers, modifier.Modifier{Target: "attack_roll", Operation: modifier.Add, Value: float64(strike.attack), Source: "strike:" + string(strike.hand)})
		}
		strikeModifiers = append(strikeModifiers, asAttackRoll(stanceAttack)...)
		if strike.hand == data.HandMain && len(afterParry) > 0 {
			strikeModifiers = append(strikeModifiers, asAttackRoll(afterParry)...)
			afterParry = nil
		}
		var defender combat.Defender = foes[foe]
		defender.HitPoints = hitPoints[foe]
		var strikeRange data.Range
		if ranged[strike.hand] {
			strikeRange = data.RangeRanged
		}
		outcome, err := combat.Run(ruleset, combat.Input{
			Range: strikeRange,
			Attacker: combat.Attacker{
				Skill: skill, Roll: roll.Attack, Attributes: input.Attacker.Attributes, Flags: input.Attacker.Flags,
				WeaponProperties: properties, WeaponEffects: effects, Perks: perks,
			},
			Defender:   defender,
			Damage:     combat.Damage{Roll: damageRoll, Type: damage.Type, Ability: damage.Ability},
			Modifiers:  strikeModifiers,
			Situations: input.Situations,
			Summoning:  input.Summoning,
		})
		if err != nil {
			return Result{}, err
		}
		var hit bool = outcome.Outcome == data.OutcomeHit
		if scissor && hit {
			scissorLeft = false
		} else if scissor {
			scissor = false
		}
		if hit && strike.hand == data.HandMain {
			struckByMain[foe] = true
		}
		var dropped bool = hitPoints[foe] > 0 && outcome.HitPoints == 0
		hitPoints[foe] = outcome.HitPoints
		result.Strikes = append(result.Strikes, StrikeResult{
			Hand: strike.hand, Foe: foe, Attack: strike.attack, Outcome: outcome.Outcome, Target: outcome.Target,
			Margin: outcome.Margin, Crit: outcome.Critical, Damage: outcome.Damage, HP: outcome.HitPoints,
			Carried: carried, Free: strike.free, Scissor: scissor && hit,
			Rider: outcome.Rider, Effects: outcome.Effects, Events: outcome.Events, Save: outcome.Save,
		})
		if len(effects) > 0 {
			var landed []json.RawMessage = []json.RawMessage{}
			if outcome.WeaponEffects != nil {
				landed = *outcome.WeaponEffects
			}
			result.Strikes[len(result.Strikes)-1].WeaponEffects = &landed
		}
		if isBash {
			var stagger int64
			if hit && tier >= bash.Tiers.Stagger {
				stagger = bash.StaggerAP
			}
			result.Strikes[len(result.Strikes)-1].Bash, result.Strikes[len(result.Strikes)-1].StaggerAP = true, &stagger
		}
		var anyReachable bool
		for other := range hitPoints {
			anyReachable = anyReachable || reachable(strike.hand, other)
		}
		if dropped && index == len(queue)-1 && carries > 0 && anyReachable {
			queue = append(queue, planned{hand: strike.hand, attack: strike.attack, foe: foe, free: true})
		}
		// Long Guard: a crit that leaves its foe standing carries as a drop would, to the first
		// other standing foe.
		var other int64 = -1
		for index := range hitPoints {
			if reachable(strike.hand, index) && int64(index) != foe {
				other = int64(index)
				break
			}
		}
		// In an attack, only a next strike aimed at the critted foe is carried; one the caller
		// aimed elsewhere keeps its foe, and the carry is not spent.
		var aimedElsewhere bool = input.Action != data.ActionFullAttack && index < len(queue)-1 && queue[index+1].foe != foe
		if outcome.Critical && !dropped && slices.Contains(flags, data.PropertyCarryOnCrit) && carries > 0 && other >= 0 && !aimedElsewhere {
			carries--
			switch {
			case index < len(queue)-1 && input.Action == data.ActionFullAttack:
				for later := index + 1; later < len(queue); later++ {
					queue[later].foe = other
				}
				queue[index+1].carried = true
			case index < len(queue)-1:
				queue[index+1].foe, queue[index+1].carried = other, true
			default:
				queue = append(queue, planned{hand: strike.hand, attack: strike.attack, foe: other, free: true, carried: true})
			}
		}
	}
	result.Stamina = actionPoints * ruleset.StaminaPerAP
	if input.Ammunition != nil {
		for _, hand := range []data.Hand{data.HandMain, data.HandOff} {
			if rounds := *counted.of(hand); rounds != nil && !loading[hand] {
				rounds.Loaded = nil
			} else if rounds != nil && rounds.Loaded == nil {
				var spent bool
				rounds.Loaded = &spent
			}
		}
		result.Ammunition, result.Reloads, result.Stopped = &counted, &reloads, &stopped
	}
	return result, nil
}

// zoneOf is the area a maneuver's strikes fall on (Arrow Storm), nil for none or no maneuver.
func zoneOf(ruleset *data.Ruleset, key string) *data.ManeuverArea {
	if made, known := ruleset.Maneuvers.Get(key); known {
		return made.Area
	}
	return nil
}
