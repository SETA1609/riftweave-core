package combat

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/formula"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
	"github.com/SETA1609/riftweave-core/backend/internal/resolution"
)

// strikeState is what the stages of one strike share: the input (its modifiers rewritten by the
// first stage), the lookups the stages make, and what they produce. stop ends the walk without
// an error, as a miss or a block returns early.
type strikeState struct {
	ruleset         *data.Ruleset
	input           Input
	damageType      *data.DamageType
	delivery        data.Delivery
	attackModifiers []modifier.Modifier
	calledShot      *data.CalledShot
	maneuver        *data.Maneuver
	rider           *data.Maneuver
	sequence        *data.AttackSequence
	evasionRate     int64
	blockRate       int64
	attack          resolution.Result
	result          Result
	perkFlags       []string
	apply           *modifier.Applier
	margin          int64
	window          int64
	amount          int64
	pierce          int64
	stop            bool
}

// strikeStages is the stages `strike` walks, each a named function, in order (BE_S24_05).
var strikeStages = []func(*strikeState) error{
	summoningModifiers,
	damageTypeOf,
	deliveryOf,
	situations,
	maneuvers,
	sequenceOf,
	maneuverAttack,
	stances,
	defenseBands,
	toHit,
	resultOf,
	placeholders,
	maneuverPoints,
	riderFields,
	missCheck,
	defenseRead,
	damageRoll,
	banes,
	critDamage,
	areaEvade,
	armorReduction,
	resistance,
	calledShotRiders,
	maneuverOutcome,
	riderOutcome,
	weaponEffects,
}

// summoningModifiers resolves the attacker's while_summoning modifiers once (docs/core/modifier.md).
func summoningModifiers(state *strikeState) error {
	state.input.Modifiers = modifier.Summoning(state.input.Modifiers, state.input.Summoning || slices.Contains(state.input.Situations, besideSummon))
	return nil
}

// damageTypeOf looks up the damage type the attack deals.
func damageTypeOf(state *strikeState) error {
	damageType, err := state.ruleset.DamageTypes.Require("damage type", state.input.Damage.Type)
	state.damageType = damageType
	return err
}

// deliveryOf defaults the delivery to single and rejects one the ruleset does not know.
func deliveryOf(state *strikeState) error {
	delivery := state.input.Delivery
	if delivery == "" {
		delivery = data.DeliverySingle
	}
	if delivery != data.DeliverySingle && delivery != data.DeliveryArea && delivery != data.DeliveryInstant {
		return &data.NotDefinedError{Kind: "delivery", Key: string(delivery)}
	}
	state.delivery = delivery
	return nil
}

// situations reads the situation modifiers and the called shot.
func situations(state *strikeState) error {
	var err error
	state.attackModifiers, state.calledShot, err = situationModifiers(state.ruleset, &state.input, state.delivery)
	return err
}

// maneuvers reads the maneuver and the rider, and checks that a maneuver attempt has the weapon's attribute.
func maneuvers(state *strikeState) error {
	maneuver, err := maneuverOf(state.ruleset, &state.input)
	if err != nil {
		return err
	}
	rider, err := riderOf(state.ruleset, &state.input, maneuver)
	if err != nil {
		return err
	}
	state.maneuver, state.rider = maneuver, rider
	// A maneuver attempt (a save bonus row, or a rider) saves against the weapon's attribute.
	if (rider != nil || (maneuver != nil && maneuver.SaveBonus != nil)) && state.input.Damage.Ability == "" {
		return fmt.Errorf("a maneuver attempt needs the weapon's attribute (damage.ability)")
	}
	return nil
}

// sequenceOf finds the attack sequence the loadout covers.
func sequenceOf(state *strikeState) error {
	if state.input.Loadout == nil {
		return nil
	}
	state.sequence = state.ruleset.AttackSequences.Covering(state.input.Loadout.Main, state.input.Loadout.Off)
	if state.sequence == nil {
		return &data.NoSequenceError{Loadout: *state.input.Loadout}
	}
	return nil
}

// maneuverAttack adds the maneuver's attack bonus and the heavy-after-move penalty to the attack.
func maneuverAttack(state *strikeState) error {
	if state.maneuver != nil && state.maneuver.Attack != 0 {
		state.attackModifiers = append(state.attackModifiers, modifier.Modifier{
			Target:    "attack_roll",
			Operation: modifier.Add,
			Value:     float64(state.maneuver.Attack),
			Source:    "maneuver:" + state.maneuver.Key,
		})
	}
	// The longbow stands and hits hard: a heavy ranged weapon shot after a move takes the penalty (GD_S17_07).
	state.attackModifiers = append(state.attackModifiers, movedHeavy(&state.input, &state.ruleset.Pipeline)...)
	return nil
}

// stances checks the defender's stance and the inputs that stance and a parry need.
func stances(state *strikeState) error {
	defender := &state.input.Defender
	if defender.Stance != "" && defender.Stance != data.StanceDodge && defender.Stance != data.StanceBlock {
		return &data.NotDefinedError{Kind: "stance", Key: string(defender.Stance)}
	}
	if defender.Stance == data.StanceBlock && (defender.ShieldDamageReduction == nil || defender.ShieldsSkill == nil) {
		return &data.MissingInputError{Subject: "a block", Needs: "shield_dr and shields_skill"}
	}
	if slices.Contains(modifier.Flags(defender.Modifiers, 0, nil), data.PropertyParry) && defender.WeaponSkill == nil {
		return &data.MissingInputError{Subject: "a parry", Needs: "weapon_skill"}
	}
	return nil
}

// defenseBands reads the evasion and block rates the defender's stance gives.
func defenseBands(state *strikeState) error {
	var err error
	state.evasionRate, state.blockRate, err = bands(state.ruleset, &state.input.Defender, state.damageType.Physical, state.delivery)
	return err
}

// toHit stacks the attack's bonus and rolls the attack. A situation's adds target joins the
// attack only through its row (situationModifiers).
func toHit(state *strikeState) error {
	var adds map[string]bool = map[string]bool{}
	for _, row := range state.ruleset.Situations.Rows() {
		if row.Adds != "" {
			adds[row.Adds] = true
		}
	}
	var own []modifier.Modifier = slices.DeleteFunc(slices.Clone(state.input.Modifiers), func(m modifier.Modifier) bool { return adds[m.Target] })
	bonus, err := resolution.Bonus(state.ruleset.Origins, slices.Concat(own, state.attackModifiers))
	if err != nil {
		return err
	}
	var attackerLuck int64 = state.input.Attacker.Attributes.Get(actor.Luck)
	state.attack = resolution.Check(&state.ruleset.Resolution, state.input.Attacker.Skill, attackerLuck, bonus, state.input.Attacker.Roll)
	return nil
}

// resultOf sets the attack's own fields on the result: the roll, the crit, the bands, and a parrying stance's band.
func resultOf(state *strikeState) error {
	defender := &state.input.Defender
	state.result = Result{
		Target:      state.attack.Target,
		Margin:      state.attack.Margin,
		Critical:    rolledCrit(&state.input, state.attack) || widenedCrit(state.ruleset, &state.input, state.maneuver, state.attack),
		EvasionRate: state.evasionRate,
		BlockRate:   state.blockRate,
	}
	if state.delivery != data.DeliveryInstant && state.damageType.Physical && slices.Contains(modifier.Flags(defender.Modifiers, 0, nil), data.PropertyParry) {
		state.result.ParryRate = formula.FloorDivide(*defender.WeaponSkill, state.ruleset.Stances.Rules.ParryBandDivisor)
	}
	return nil
}

// placeholders leaves the called shot's riders and the weapon effects empty until a hit fills them.
func placeholders(state *strikeState) error {
	if state.calledShot != nil {
		var noRiders []data.Rider = []data.Rider{}
		state.result.Riders = &noRiders
	}
	if state.input.Attacker.WeaponEffects != nil {
		var none []json.RawMessage = []json.RawMessage{}
		state.result.WeaponEffects = &none
	}
	return nil
}

// maneuverPoints is what a maneuver costs in AP and stamina.
func maneuverPoints(state *strikeState) error {
	if state.maneuver == nil {
		return nil
	}
	action, err := state.ruleset.Actions.Actions.Require("action", state.maneuver.Modifies)
	if err != nil {
		return err
	}
	cost, err := maneuverCost(state.ruleset, state.maneuver, action, state.sequence)
	if err != nil {
		return err
	}
	var actionPoints int64 = max(cost+state.maneuver.AP, 1)
	var stamina int64 = actionPoints * state.ruleset.StaminaPerAP
	var noEffects []json.RawMessage = []json.RawMessage{}
	state.result.AP, state.result.Stamina, state.result.Effects = &actionPoints, &stamina, &noEffects
	return nil
}

// riderFields marks a held rider on the attack, and the events the carried maneuver or rider lists.
func riderFields(state *strikeState) error {
	if state.rider != nil {
		var noEffects []json.RawMessage = []json.RawMessage{}
		state.result.Rider, state.result.Effects = state.rider.Key, &noEffects
	}
	if state.maneuver != nil || state.rider != nil {
		var noEvents []string = []string{}
		state.result.Events = &noEvents
	}
	return nil
}

// missCheck ends the walk on a miss, with a fumble where the roll fumbled.
func missCheck(state *strikeState) error {
	if state.attack.Success {
		return nil
	}
	state.result.Outcome, state.result.HitPoints = data.OutcomeMiss, state.input.Defender.HitPoints
	if slices.Contains(state.attack.Tags, string(data.OutcomeFumble)) {
		state.result.Outcome = data.OutcomeFumble
	}
	state.stop = true
	return nil
}

// defenseRead reads the same roll in bands: the evasion band, then a block stance's band under it,
// then a parrying stance's band under that. A crit always hits. Riposte and Bulwark read the
// band's lowest rolls, as wide as the defender's crit window. A band that ends the attack sets stop.
func defenseRead(state *strikeState) error {
	defender := &state.input.Defender
	pipeline := &state.ruleset.Pipeline
	result := &state.result
	state.perkFlags = modifier.Flags(defender.Modifiers, 0, nil)
	state.apply = modifier.On(defender.Modifiers, state.ruleset.Origins)
	state.margin = *state.attack.Margin
	state.window = state.ruleset.Resolution.CriticalWindow + formula.FloorDivide(defender.Attributes.Get(actor.Luck), state.ruleset.Resolution.CriticalWindowPerTwoLuck)
	switch {
	case result.Critical:
	case state.margin < state.evasionRate:
		result.Evaded = true
		result.Counter = defender.Stance == data.StanceDodge && state.delivery == data.DeliverySingle && slices.Contains(state.perkFlags, data.PropertyRiposte) && state.margin >= state.evasionRate-state.window
		if state.delivery == data.DeliverySingle {
			result.Outcome, result.Damage, result.HitPoints = "evaded", 0, defender.HitPoints
			state.stop = true
		}
	case state.margin < state.evasionRate+state.blockRate && !state.damageType.Physical:
		tier := state.apply.To("spell_ward", 0)
		if err := state.apply.Err(); err != nil {
			return err
		}
		ward, err := pipeline.SpellWardPercent.Evaluate(nil, formula.Variable{Name: "end", Value: defender.Attributes.Get(actor.Endurance)}, formula.Variable{Name: "tier", Value: tier})
		if err != nil {
			return err
		}
		result.Warded, result.WardPercent = true, min(ward, pipeline.SpellWardMaxPercent)
	case state.margin < state.evasionRate+state.blockRate:
		result.Outcome, result.Blocked, result.Damage, result.HitPoints = "blocked", true, 0, defender.HitPoints
		if slices.Contains(state.perkFlags, data.PropertyBulwark) && state.margin >= state.evasionRate+state.blockRate-state.window {
			result.StaggerAP = pipeline.BulwarkStaggerAP
		}
		state.stop = true
	case state.margin < state.evasionRate+state.blockRate+result.ParryRate:
		result.Outcome, result.Blocked, result.Parried, result.Damage, result.HitPoints = "blocked", true, true, 0, defender.HitPoints
		state.stop = true
	}
	return nil
}

// damageRoll is the hit's damage before the defender: the roll, the attribute, and the called shot and maneuver multipliers.
func damageRoll(state *strikeState) error {
	state.result.Outcome = "hit"
	state.amount = state.input.Damage.Roll
	if state.input.Damage.Ability != "" {
		ability, known := actor.ByKey(state.input.Damage.Ability)
		if !known {
			return &data.NotDefinedError{Kind: "ability", Key: state.input.Damage.Ability}
		}
		attribute := state.input.Attacker.Attributes.Get(ability)
		bonus, err := state.ruleset.AttributeModifier.Evaluate(nil, formula.Variable{Name: "attribute", Value: attribute})
		if err != nil {
			return err
		}
		state.amount = max(state.amount+bonus, 0)
	}
	if state.calledShot != nil {
		state.amount = int64(math.Floor(float64(state.amount) * state.calledShot.DamageMultiplier))
	}
	if state.maneuver != nil && state.maneuver.DamageMultiplier != 0 {
		state.amount = int64(math.Floor(float64(state.amount) * state.maneuver.DamageMultiplier))
	}
	return nil
}

// banes adds the weapon's banes to the damage, and sets the armor pierce for the armor stage.
// (docs/core/combat.md#weapon-effects)
func banes(state *strikeState) error {
	defender := &state.input.Defender
	var pierce int64
	for _, applied := range state.input.Attacker.WeaponEffects {
		switch {
		case applied.Effect == baneEffect && applied.Parameter != "" && applied.Parameter == defender.CreatureType:
			state.amount += int64(applied.Magnitude)
		case applied.Effect == armorPierceEffect:
			pierce += int64(applied.Magnitude)
		}
	}
	state.pierce = min(pierce, 100)
	return nil
}

// critDamage applies the crit's damage step when the hit crit.
func critDamage(state *strikeState) error {
	state.result.Critical = damageCrit(&state.input, state.result.Critical)
	if !state.result.Critical {
		return nil
	}
	var err error
	state.amount, err = state.ruleset.Pipeline.CriticalDamage.Evaluate(nil, formula.Variable{Name: "damage", Value: state.amount})
	return err
}

// areaEvade applies the area's damage step to an evaded area attack.
func areaEvade(state *strikeState) error {
	if !state.result.Evaded {
		return nil
	}
	var err error
	state.amount, err = state.ruleset.Pipeline.AreaEvadeDamage.Evaluate(nil, formula.Variable{Name: "damage", Value: state.amount})
	return err
}

// armorReduction takes the armor and shield damage reduction from a physical hit, the pierce first.
func armorReduction(state *strikeState) error {
	if !state.damageType.Physical {
		return nil
	}
	defender := &state.input.Defender
	pipeline := &state.ruleset.Pipeline
	apply := modifier.On(defender.Modifiers, state.ruleset.Origins)
	damageReduction := defender.ArmorDamageReduction
	if defender.ShieldDamageReduction != nil {
		shield := apply.To("shield_dr", *defender.ShieldDamageReduction)
		if err := apply.Err(); err != nil {
			return err
		}
		damageReduction += shield
	}
	if state.damageType.Pierce {
		var err error
		if damageReduction, err = pipeline.PierceDamageReduction.Evaluate(nil, formula.Variable{Name: "dr", Value: damageReduction}); err != nil {
			return err
		}
	}
	damageReduction -= damageReduction * state.pierce / 100
	state.amount = max(state.amount-damageReduction, 0)
	return nil
}

// resistance takes the defender's resist for the damage type, then Spell Ward, and sets the damage and hit points.
func resistance(state *strikeState) error {
	defender := &state.input.Defender
	state.amount = max(state.amount-defender.Resist[state.input.Damage.Type], 0)
	state.amount -= state.amount * state.result.WardPercent / 100
	state.result.Damage, state.result.HitPoints = state.amount, max(defender.HitPoints-state.amount, 0)
	return nil
}

// calledShotRiders lists the called shot's riders on a hit that was not evaded.
func calledShotRiders(state *strikeState) error {
	if state.calledShot != nil && !state.result.Evaded {
		var riders []data.Rider = append([]data.Rider{}, state.calledShot.Riders...)
		state.result.Riders = &riders
	}
	return nil
}

// maneuverOutcome lands a maneuver's effects and events on a hit, and sets its save.
func maneuverOutcome(state *strikeState) error {
	if state.maneuver == nil || state.result.Evaded {
		return nil
	}
	var effects []json.RawMessage = make([]json.RawMessage, 0, len(state.maneuver.Effects))
	for _, applied := range state.maneuver.Effects {
		effects = append(effects, applied.Encoded)
	}
	state.result.Effects = &effects
	var events []string = append([]string{}, state.maneuver.Events...)
	state.result.Events = &events
	if state.maneuver.SaveBonus != nil {
		state.result.Save = saveOf(&state.input, state.ruleset.Pipeline.ManeuverSaveMultiplier, *state.maneuver.SaveBonus)
	}
	return nil
}

// riderOutcome is a rider: the attack resolves as a plain one, then on a hit the maneuver's
// attempt follows, with no save bonus.
func riderOutcome(state *strikeState) error {
	if state.rider == nil || state.result.Evaded {
		return nil
	}
	var effects []json.RawMessage = make([]json.RawMessage, 0, len(state.rider.Effects))
	for _, applied := range state.rider.Effects {
		effects = append(effects, applied.Encoded)
	}
	var events []string = append([]string{}, state.rider.Events...)
	state.result.Effects, state.result.Events, state.result.Save = &effects, &events, saveOf(&state.input, state.ruleset.Pipeline.ManeuverSaveMultiplier, 0)
	return nil
}

// weaponEffects lists the weapon effects that land on a hit that was not evaded.
func weaponEffects(state *strikeState) error {
	if state.input.Attacker.WeaponEffects == nil || state.result.Evaded {
		return nil
	}
	landed, err := landedWeaponEffects(state.input.Attacker.WeaponEffects, state.input.Damage.Type, &state.input.Defender)
	if err != nil {
		return err
	}
	state.result.WeaponEffects = &landed
	return nil
}
