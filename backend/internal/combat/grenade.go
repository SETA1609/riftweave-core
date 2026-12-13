package combat

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
)

// grenadeType is the item type of a grenade, and areaDelivery the only delivery it has.
const (
	grenadeType  = "grenade"
	areaDelivery = data.DeliveryArea
	outside      = data.OutcomeOutside
)

// The flag that lets thrown damage perks add to a grenade, and the modifier target they add on
// (Lobbing Arm, GD_S17_09).
const (
	flagLobbingArm     = "lobbing_arm"
	targetThrownDamage = "throwing_weapons_damage"
)

// throwGrenade is a grenade thrown as an area attack (docs/core/combat.md#grenades): its own dice
// and damage type with no ability added, nothing past its radius, and its riders on a hit that is
// not evaded. The checks run in the order of kernel_reference.throw_grenade.
func throwGrenade(ruleset *data.Ruleset, input Input) (Result, error) {
	item, found := ruleset.Items[input.Grenade]
	if !found || item.Type != grenadeType || item.Consumable == nil {
		return Result{}, fmt.Errorf("%s is not a grenade", input.Grenade)
	}
	if input.Maneuver != "" || input.CalledShot != "" || input.Ammunition != nil {
		return Result{}, errors.New("a grenade is thrown without a maneuver, a called shot, or ammunition")
	}
	if input.Delivery != "" && input.Delivery != areaDelivery {
		return Result{}, errors.New("a grenade is an area attack")
	}
	if input.Damage.Ability != "" {
		return Result{}, errors.New("a grenade's damage adds no ability")
	}
	var dealt *data.GrenadeDamage = item.Consumable.Damage
	if dealt == nil {
		return Result{}, fmt.Errorf("the %s deals no damage: it is no attack", item.Label)
	}
	low, high, err := diceSpan(dealt.Dice)
	if err != nil {
		return Result{}, fmt.Errorf("%s: %w", input.Grenade, err)
	}
	if input.Damage.Roll < low || input.Damage.Roll > high {
		return Result{}, fmt.Errorf("the %s rolls %s: %d is outside %d to %d", item.Label, dealt.Dice, input.Damage.Roll, low, high)
	}
	if input.Damage.Type != "" && input.Damage.Type != dealt.Type {
		return Result{}, fmt.Errorf("the %s deals %s damage, not %s", item.Label, dealt.Type, input.Damage.Type)
	}
	var none []json.RawMessage = []json.RawMessage{}
	if input.BurstDistance > item.Consumable.Radius {
		return Result{Outcome: outside, HitPoints: input.Defender.HitPoints, Effects: &none}, nil
	}
	lobbed, err := lobbedDamage(ruleset, input.Modifiers)
	if err != nil {
		return Result{}, err
	}
	// The thrown damage perks act on the damage here, not on the attack roll.
	input.Modifiers = slices.DeleteFunc(slices.Clone(input.Modifiers), func(m modifier.Modifier) bool {
		return m.Target == flagLobbingArm || m.Target == targetThrownDamage
	})
	input.Grenade, input.BurstDistance = "", 0
	input.Delivery, input.Damage.Type = areaDelivery, dealt.Type
	input.Damage.Roll += lobbed
	result, err := strike(ruleset, input)
	if err != nil {
		return Result{}, err
	}
	result.Effects = &none
	if result.Outcome == data.OutcomeHit && !result.Evaded {
		var riders []json.RawMessage = make([]json.RawMessage, 0, len(item.Consumable.Effects))
		for _, applied := range item.Consumable.Effects {
			encoded, err := json.Marshal(appliedEffectJSON(applied))
			if err != nil {
				return Result{}, err
			}
			riders = append(riders, encoded)
		}
		result.Effects = &riders
	}
	return result, nil
}

// lobbedDamage is Lobbing Arm (GD_S17_09): with the flag, the actor's thrown damage perks add to
// every grenade's damage, the one place a grenade's fixed damage moves.
func lobbedDamage(ruleset *data.Ruleset, modifiers []modifier.Modifier) (int64, error) {
	if !slices.Contains(modifier.Flags(modifiers, 0, nil), flagLobbingArm) {
		return 0, nil
	}
	var apply *modifier.Applier = modifier.On(modifiers, ruleset.Origins)
	thrown := apply.To(targetThrownDamage, 0)
	return thrown, apply.Err()
}

// appliedEffectJSON writes a consumable's applied effect as the data file has it.
func appliedEffectJSON(applied data.ConsumableEffect) map[string]any {
	var row map[string]any = map[string]any{"effect": applied.Effect}
	if applied.Parameter != "" {
		row["parameter"] = applied.Parameter
	}
	if applied.Magnitude != nil {
		row["magnitude"] = *applied.Magnitude
	}
	if applied.Duration != 0 {
		row["duration"] = applied.Duration
	}
	if applied.Origin != "" {
		row["origin"] = applied.Origin
	}
	return row
}

// diceSpan is the lowest and highest total of dice such as 2d6.
func diceSpan(dice string) (int64, int64, error) {
	count, sides, found := strings.Cut(dice, "d")
	n, errCount := strconv.ParseInt(count, 10, 64)
	s, errSides := strconv.ParseInt(sides, 10, 64)
	if !found || errCount != nil || errSides != nil || n < 1 || s < 1 {
		return 0, 0, fmt.Errorf("dice %q are not NdS", dice)
	}
	return n, n * s, nil
}
