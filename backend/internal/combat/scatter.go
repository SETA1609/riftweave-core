package combat

import (
	"errors"
	"slices"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
)

// The scatter weapon's property, the flag that lets a shot choose one target, and the modifier
// target that lengthens the cone (docs/core/combat.md#scatter-weapons, GD_S17_08).
const (
	propertyScatter = "scatter"
	flagTightChoke  = "tight_choke"
	targetCone      = "scatter_cone_length"
	singleDelivery  = data.DeliverySingle
)

// runScatter is a scatter weapon's shot: an area attack along a cone, one creature at a time. The
// checks run in the order of kernel_reference.with_scatter.
func runScatter(ruleset *data.Ruleset, input Input) (Result, error) {
	var choke, distance int64 = 0, input.ConeDistance
	var wantsChoke bool = input.Choke
	// The cone's own modifiers are read here, not by the attack roll.
	var own []modifier.Modifier = slices.DeleteFunc(slices.Clone(input.Modifiers), func(m modifier.Modifier) bool {
		return m.Target == targetCone || m.Target == flagTightChoke
	})
	var extra func(*Result)
	if wantsChoke {
		if !slices.Contains(modifier.Flags(input.Modifiers, 0, nil), flagTightChoke) {
			return Result{}, errors.New("choke needs the tight_choke flag")
		}
		choke = 1
		input.Delivery = singleDelivery
		extra = func(result *Result) { result.DiceBonus = &choke }
	} else {
		if input.Delivery != "" && input.Delivery != areaDelivery {
			return Result{}, errors.New("a scatter weapon is an area attack")
		}
		var apply *modifier.Applier = modifier.On(input.Modifiers, ruleset.Origins)
		added := apply.To(targetCone, 0)
		if err := apply.Err(); err != nil {
			return Result{}, err
		}
		var length int64 = ruleset.Pipeline.ScatterCone + int64(added)
		if distance > length {
			return Result{Outcome: outside, HitPoints: input.Defender.HitPoints, Cone: &length}, nil
		}
		input.Delivery = areaDelivery
		extra = func(result *Result) { result.Cone = &length }
	}
	input.ConeDistance, input.Choke, input.Modifiers = 0, false, own
	result, err := fire(ruleset, input)
	if err != nil {
		return Result{}, err
	}
	extra(&result)
	return result, nil
}
