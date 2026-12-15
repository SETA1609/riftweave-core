package casting

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/combat"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
	"github.com/SETA1609/riftweave-core/backend/internal/resolution"
	"github.com/SETA1609/riftweave-core/backend/internal/spellcraft"
)

// castRules are the checks and steps Run goes through, in order (docs/core/casting.md). Each
// takes the cast's state and returns the first error (BE_S24_08).
var castRules = []func(*castState) error{
	known,
	summoning,
	colorSkill,
	instantSave,
	minionCount,
	startResult,
	apCost,
	prevention,
	manaCost,
	reagents,
	castRoll,
	castEffects,
	saveRoll,
	damageTarget,
	concentration,
	minionsJoin,
	summonLimit,
	dispel,
}

// known looks up the spell and each standing spell.
func known(st *castState) error {
	spell, err := st.ruleset.Spells.Require("spell", st.input.Spell)
	if err != nil {
		return err
	}
	st.spell = spell
	st.standing = make([]*data.Spell, 0, len(st.input.Standing))
	for _, key := range st.input.Standing {
		row, err := st.ruleset.Spells.Require("spell", key)
		if err != nil {
			return err
		}
		st.standing = append(st.standing, row)
	}
	return nil
}

// summoning holds a while_summoning modifier only while a summon is out (docs/core/casting.md#the-bonded-summoner).
func summoning(st *castState) error {
	st.input.Modifiers = modifier.Summoning(st.input.Modifiers, len(st.input.Caster.Summons) > 0)
	return nil
}

// colorSkill reads the caster's <color>_magic skill, which the spell's color governs.
func colorSkill(st *castState) error {
	st.skill = st.spell.Color + "_magic"
	value, ok := st.input.Caster.Skills[st.skill]
	if !ok {
		return &data.MissingInputError{Subject: "casting " + st.spell.Key, Needs: st.skill}
	}
	st.skillValue = value
	return nil
}

// instantSave needs the target's roll when an instant spell has a target.
func instantSave(st *castState) error {
	if st.spell.Delivery == string(data.DeliveryInstant) && st.input.Target != nil && st.input.Target.Roll == nil {
		return &data.MissingInputError{Subject: "an instant spell's save", Needs: "the target's roll"}
	}
	return nil
}

// minionCount sets the minions a minion spell summons: its number, or its dice's rolled total
// (docs/core/casting.md#minions). It stays -1 for a spell that summons no minions.
func minionCount(st *castState) error {
	st.minions = -1
	summon := st.spell.Summon
	if summon == nil || !summon.Minion {
		return nil
	}
	low, high, err := summon.Count.Range()
	if err != nil {
		return err
	}
	st.minions = low
	if summon.Count.Dice == "" {
		return nil
	}
	if st.input.CountRoll == nil {
		return &data.MissingInputError{Subject: "a minion count of " + summon.Count.Dice, Needs: "count_roll"}
	}
	if *st.input.CountRoll < low || *st.input.CountRoll > high {
		return fmt.Errorf("count_roll %d is not a roll of %s", *st.input.CountRoll, summon.Count.Dice)
	}
	st.minions = *st.input.CountRoll
	return nil
}

// startResult opens the result with the caster's mana, summons, and minions, and the target's hp.
func startResult(st *castState) error {
	caster := &st.input.Caster
	st.result = Result{
		Mana:          caster.Mana,
		Consumed:      []string{},
		Effects:       []json.RawMessage{},
		Concentration: caster.Concentration,
		Dispelled:     []string{},
		Summons:       append([]string{}, caster.Summons...),
		Dismissed:     []string{},
		Minions:       append([]string{}, caster.Minions...),
		Damage:        []Packet{},
	}
	if st.input.Target != nil && st.input.Target.HitPoints != nil {
		hp := *st.input.Target.HitPoints
		st.result.HitPoints = &hp
	}
	return nil
}

// apCost sets the cast's AP by the spell's level after the modifiers, and its stamina.
func apCost(st *castState) error {
	ap, err := spellcraft.CastAP(st.ruleset, st.spell.Level, st.input.Modifiers)
	if err != nil {
		return err
	}
	st.result.AP = ap
	st.result.Stamina = ap * st.ruleset.StaminaPerAP
	return nil
}

// prevention ends the cast when a held flag prevents casting.
func prevention(st *castState) error {
	for _, flag := range st.input.Caster.Flags {
		if slices.Contains(st.ruleset.Casting.PreventedBy, flag) {
			st.result.Outcome = outcomePrevented
			st.done = true
			return nil
		}
	}
	return nil
}

// manaCost computes the mana the spell costs, never stored (DE_S02_05), and ends the cast when
// the caster cannot pay it.
func manaCost(st *castState) error {
	mana, err := spellcraft.SpellMana(st.ruleset, st.spell)
	if err != nil {
		return err
	}
	paid, err := spellcraft.PaidCost(st.ruleset, mana, st.skillValue, st.input.Modifiers)
	if err != nil {
		return err
	}
	st.paid = paid
	if st.input.Caster.Mana < paid {
		st.result.Outcome = outcomeNoMana
		st.done = true
	}
	return nil
}

// reagents takes each reagent the spell needs from those carried, and pays the mana.
func reagents(st *castState) error {
	carried := slices.Clone(st.input.Caster.Reagents)
	for _, reagent := range st.spell.Cost.Reagents {
		index := slices.Index(carried, reagent)
		if index < 0 {
			st.result.Outcome = outcomeNoReagents
			st.done = true
			return nil
		}
		carried = slices.Delete(carried, index, index+1)
	}
	st.result.Mana = st.input.Caster.Mana - st.paid
	st.result.Consumed = append(st.result.Consumed, st.spell.Cost.Reagents...)
	return nil
}

// castRoll is the cast check; a failed check ends the cast.
func castRoll(st *castState) error {
	check, err := castCheck(st.ruleset, &st.input, st.skill, st.skillValue)
	if err != nil {
		return err
	}
	st.check = check
	st.result.Check = &st.check
	if !check.Success {
		st.result.Outcome = outcomeFailed
		st.done = true
	}
	return nil
}

// castEffects marks the cast as cast, lists the spell's effects, and conjures its bound weapon.
func castEffects(st *castState) error {
	st.result.Outcome = outcomeCast
	for _, applied := range st.spell.Effects {
		st.result.Effects = append(st.result.Effects, applied.Encoded)
	}
	bound, err := boundWeapon(st.ruleset, st.spell, &st.input)
	if err != nil {
		return err
	}
	st.result.BoundWeapon = bound
	return nil
}

// saveRoll is the defender's save against an instant spell with a target.
func saveRoll(st *castState) error {
	if st.spell.Delivery == string(data.DeliveryInstant) && st.input.Target != nil {
		return rollSave(st.ruleset, st.spell, st.input.Target, &st.result)
	}
	return nil
}

// damageTarget runs the cast's damage packets through combat when the target has hp.
func damageTarget(st *castState) error {
	if st.input.Target != nil && st.input.Target.HitPoints != nil {
		return applyDamage(st.ruleset, st.spell, &st.input, &st.check, &st.result)
	}
	return nil
}

// concentration holds the spell, and ends the one held before it when that is another spell.
func concentration(st *castState) error {
	if !st.spell.Concentration {
		return nil
	}
	held := st.input.Caster.Concentration
	key := st.spell.Key
	st.result.Concentration = &key
	if held != nil && *held != st.spell.Key {
		st.result.Ended = held
	}
	return nil
}

// minionsJoin adds the minions to the caster's minions, outside the summon limit.
func minionsJoin(st *castState) error {
	if st.minions < 0 {
		return nil
	}
	for range st.minions {
		st.result.Minions = append(st.result.Minions, st.spell.Summon.Group)
	}
	return nil
}

// summonLimit joins the summon as the newest; past the limit the oldest are dismissed
// (docs/core/casting.md#summons).
func summonLimit(st *castState) error {
	if st.spell.Summon == nil || st.minions >= 0 {
		return nil
	}
	summoned := []string{st.spell.Summon.Group}
	var apply *modifier.Applier = modifier.On(st.input.Modifiers, st.ruleset.Origins)
	limit := apply.To("summon_limit", st.ruleset.Casting.SummonLimit)
	if err := apply.Err(); err != nil {
		return err
	}
	summons := append(st.result.Summons, summoned...)
	past := max(len(summons)-int(limit), 0)
	st.result.Dismissed = append([]string{}, summons[:past]...)
	st.result.Summons = summons[past:]
	return nil
}

// dispel ends each standing spell of the level or below that the spell's dispel magnitude reaches.
func dispel(st *castState) error {
	for _, applied := range st.spell.Effects {
		if applied.Effect != dispelEffect {
			continue
		}
		for _, row := range st.standing {
			if float64(row.Level) <= applied.Magnitude && !slices.Contains(st.result.Dispelled, row.Key) {
				st.result.Dispelled = append(st.result.Dispelled, row.Key)
			}
		}
	}
	return nil
}

// boundWeapon is the weapon the spell conjures, or nil when it conjures none: the base it
// copies, the default material or the one the highest held perk unlocks, the default damage type or
// the coating's or enchantment's, and every held perk's on-hit effects.
func boundWeapon(ruleset *data.Ruleset, spell *data.Spell, input *Input) (*BoundWeapon, error) {
	var index int = slices.IndexFunc(spell.Effects, func(applied data.AppliedEffect) bool { return applied.Effect == boundWeaponEffect })
	if index < 0 {
		return nil, nil
	}
	var ref string = spell.Effects[index].Parameter
	item, ok := ruleset.Items[ref]
	if !ok || !item.IsWeapon {
		return nil, fmt.Errorf("%s is not a weapon", ref)
	}
	var rules data.BoundWeapon = ruleset.Casting.BoundWeapon
	var weapon BoundWeapon = BoundWeapon{
		Weapon: ref, Skill: item.WeaponSkill, Dice: item.Dice,
		Material: rules.Material, DamageType: rules.DamageType, Effects: []json.RawMessage{},
	}
	var effects []map[string]any
	// The material of the unlocking perk highest on the ladder (its prerequisite level), then the
	// higher weapon.attack, then the ref: never the order the caller lists perks in.
	var bestLevel, bestAttack int64 = -1, -1
	for _, perkRef := range input.Caster.Perks {
		perk, ok := ruleset.Features.Get(strings.TrimPrefix(perkRef, "core:feature/"))
		if !ok {
			continue
		}
		for _, unlocked := range perk.Unlocks {
			if !strings.HasPrefix(unlocked, materialPrefix) {
				continue
			}
			var level, attack int64 = perk.Prerequisite.Level, ruleset.MaterialAttack[unlocked]
			if level > bestLevel || (level == bestLevel && (attack > bestAttack || (attack == bestAttack && unlocked > weapon.Material))) {
				bestLevel, bestAttack, weapon.Material = level, attack, unlocked
			}
		}
		for _, applied := range perk.BoundWeaponEffects {
			var effect map[string]any
			if err := json.Unmarshal(applied.Encoded, &effect); err != nil {
				return nil, err
			}
			effects = append(effects, effect)
		}
	}
	weapon.Attack = ruleset.MaterialAttack[weapon.Material]
	for _, named := range []struct{ ref, channel string }{{input.Coating, "coating"}, {input.Enchantment, "enchantment"}} {
		if named.ref == "" {
			continue
		}
		effect, ok := ruleset.Effects.Get(named.ref)
		if !ok || !strings.HasPrefix(named.ref, damagePrefix) {
			return nil, fmt.Errorf("%s is not an elemental damage effect", named.ref)
		}
		if !slices.Contains(effect.Channels, named.channel) {
			var article string = "a"
			if strings.ContainsRune("aeiou", rune(named.channel[0])) {
				article = "an"
			}
			return nil, fmt.Errorf("%s is not %s %s", named.ref, article, named.channel)
		}
		weapon.DamageType = strings.TrimPrefix(named.ref, damagePrefix)
		weapon.Phase = nil
		if effect.Phase != "" {
			var phase string = effect.Phase
			weapon.Phase = &phase
		}
	}
	for _, effect := range effects {
		if _, named := effect["parameter"]; effect["effect"] == lingeringEffect && !named {
			effect["parameter"] = weapon.DamageType
		}
		encoded, err := json.Marshal(effect)
		if err != nil {
			return nil, err
		}
		weapon.Effects = append(weapon.Effects, encoded)
	}
	return &weapon, nil
}

// rollSave rolls the defender's save and leaves in result the effects that land.
func rollSave(ruleset *data.Ruleset, spell *data.Spell, target *Target, result *Result) error {
	var rules *data.CastingSave = &ruleset.Casting.Save
	var value int64
	if spell.Save.Skill != "" {
		value = target.Skills[spell.Save.Skill[strings.LastIndex(spell.Save.Skill, "/")+1:]]
	} else {
		ability, known := actor.ByKey(spell.Save.Attribute)
		if !known {
			return &data.NotDefinedError{Kind: "ability", Key: spell.Save.Attribute}
		}
		value = target.Attributes.Get(ability) * rules.AttributeMultiplier
	}
	var check resolution.Result = resolution.Check(&ruleset.Resolution, value, target.Attributes.Get(actor.Luck), 0, *target.Roll)
	var save Save = Save{Result: check, Outcome: outcomeFailed}
	result.Save = &save
	if !check.Success {
		return nil
	}
	if slices.Contains(check.Tags, data.TagCrit) || *check.Margin >= rules.FullMargin {
		save.Outcome = outcomeFull
		result.Effects = []json.RawMessage{}
		return nil
	}
	save.Outcome = outcomePartial
	for index, encoded := range result.Effects {
		var effect map[string]any
		if err := json.Unmarshal(encoded, &effect); err != nil {
			return err
		}
		for _, field := range []string{"magnitude", "duration"} {
			if amount, present := effect[field].(float64); present {
				effect[field] = max(1, int64(math.Floor(amount*float64(rules.PartialPercent)/100)))
			}
		}
		scaled, err := json.Marshal(effect)
		if err != nil {
			return err
		}
		result.Effects[index] = scaled
	}
	return nil
}

// castCheck is step 5: the modifiers on the spell's skill, plus the armor penalty as one more
// add with source armor:<category>, through the resolution function.
func castCheck(ruleset *data.Ruleset, input *Input, skill string, skillValue int64) (resolution.Result, error) {
	var armor string = input.Caster.Armor
	if armor == "" {
		armor = "none"
	}
	penalty, ok := ruleset.Casting.ArmorPenalty[armor]
	if !ok {
		return resolution.Result{}, &data.NotDefinedError{Kind: "armor category", Key: armor}
	}
	var shield string = input.Caster.Shield
	if shield == "" {
		shield = "none"
	}
	shieldPenalty, ok := ruleset.Casting.ShieldPenalty[shield]
	if !ok {
		return resolution.Result{}, &data.NotDefinedError{Kind: "shield", Key: shield}
	}
	var modifiers []modifier.Modifier = modifier.Target(input.Modifiers, skill)
	// Mailed Casting multiplies each penalty, floored.
	var scale []modifier.Modifier = modifier.Target(input.Modifiers, "armor_cast_penalty")
	for _, worn := range []struct {
		source  string
		penalty int64
	}{{"armor:" + armor, penalty}, {"shield:" + shield, shieldPenalty}} {
		scaled, err := modifier.Value(worn.penalty, scale, ruleset.Origins, 0, nil)
		if err != nil {
			return resolution.Result{}, err
		}
		if scaled != 0 {
			modifiers = append(modifiers, modifier.Modifier{
				Target:    skill,
				Operation: modifier.Add,
				Value:     float64(scaled),
				Source:    worn.source,
			})
		}
	}
	bonus, err := resolution.Bonus(ruleset.Origins, modifiers)
	if err != nil {
		return resolution.Result{}, err
	}
	var luck int64 = input.Caster.Attributes.Get(actor.Luck)
	return resolution.Check(&ruleset.Resolution, skillValue, luck, bonus, input.Roll), nil
}

// applyDamage runs each damage packet through combat steps 2 to 8, the cast check standing in
// for the attack roll: the same target, roll, and LCK give the same margin and crit.
func applyDamage(ruleset *data.Ruleset, spell *data.Spell, input *Input, check *resolution.Result, result *Result) error {
	var target *Target = input.Target
	// Elemental Kinship: the live bonded_element_damage on a packet of an active summon's element.
	var apply *modifier.Applier = modifier.On(input.Modifiers, ruleset.Origins)
	bonded := apply.To("bonded_element_damage", 0)
	if err := apply.Err(); err != nil {
		return err
	}
	var elements []string
	for _, template := range input.Caster.SummonTemplates {
		if kind := ruleset.TemplateDamage[template]; kind != "" {
			elements = append(elements, kind)
		}
	}
	var delivery string = spell.Delivery
	if delivery == "" {
		delivery = "single"
	}
	for _, encoded := range result.Effects {
		var effect struct {
			Effect    string   `json:"effect"`
			Magnitude float64  `json:"magnitude"`
			Duration  *float64 `json:"duration"`
		}
		if err := json.Unmarshal(encoded, &effect); err != nil {
			return err
		}
		if !strings.HasPrefix(effect.Effect, damagePrefix) || (effect.Duration != nil && *effect.Duration > 1) {
			continue
		}
		var kind string = strings.TrimPrefix(effect.Effect, damagePrefix)
		if _, isType := ruleset.DamageTypes.Get(kind); !isType {
			continue
		}
		var amount int64 = int64(effect.Magnitude)
		if slices.Contains(elements, kind) {
			amount += bonded
		}
		hit, err := combat.Run(ruleset, combat.Input{
			Attacker: combat.Attacker{Skill: check.Target, Roll: input.Roll, Attributes: input.Caster.Attributes},
			Defender: combat.Defender{
				EvasionSkill:          target.EvasionSkill,
				Attributes:            target.Attributes,
				ArmorDamageReduction:  target.ArmorDamageReduction,
				HitPoints:             *result.HitPoints,
				Resist:                target.Resist,
				ShieldDamageReduction: target.ShieldDamageReduction,
				ShieldsSkill:          target.ShieldsSkill,
				Stance:                data.Stance(target.Stance),
				Flags:                 target.Flags,
				Modifiers:             target.Modifiers,
			},
			Damage:   combat.Damage{Roll: amount, Type: kind},
			Delivery: data.Delivery(delivery),
		})
		if err != nil {
			return err
		}
		*result.HitPoints = hit.HitPoints
		result.Damage = append(result.Damage, Packet{Effect: effect.Effect, Type: kind, Amount: amount, Damage: hit.Damage, Evaded: hit.Evaded, Blocked: hit.Blocked})
	}
	return nil
}
