// Package rest applies one rest occasion (docs/core/rest.md): each resource is refilled,
// partly refilled, or left alone, and timed conditions are cleared. The occasions and their
// fractions are rows in the data.
package rest

import (
	"maps"
	"slices"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/condition"
	"github.com/SETA1609/riftweave-core/backend/internal/consume"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/derived"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
)

// Condition is an active condition and how long it lasts.
type Condition struct {
	Key      string `json:"key"`
	Duration string `json:"duration"`
}

// resourcePools are the pools a recovery row can refill, by resource name, on the result being built.
var resourcePools = map[string]func(result *Result) *int64{
	string(data.PoolHP):      func(result *Result) *int64 { return &result.HitPoints },
	string(data.PoolMP):      func(result *Result) *int64 { return &result.ManaPoints },
	string(data.PoolStamina): func(result *Result) *int64 { return &result.Stamina },
	string(data.PoolAP):      func(result *Result) *int64 { return &result.ActionPoints },
}

// restoreModes refill a pool to its limit (full) or by a fraction of it (fraction), by mode name.
var restoreModes = map[string]func(value *int64, limit, numerator, denominator int64){
	data.ModeFull: func(value *int64, limit, _, _ int64) { *value = limit },
	data.ModeFraction: func(value *int64, limit, numerator, denominator int64) {
		*value = min(limit, *value+limit*numerator/denominator)
	},
}

// heldOrder is the keys of the held conditions, then the listed ones, each once, in the order they came.
func heldOrder(input Input) []string {
	var keys []string = slices.AppendSeq([]string{}, slices.Values(slices.Sorted(maps.Keys(input.Held))))
	for _, listed := range input.Conditions {
		if !slices.Contains(keys, listed.Key) {
			keys = append(keys, listed.Key)
		}
	}
	return keys
}

// clearDurations drops every held condition whose duration is one of those a rest clears.
func clearDurations(lasting map[string]condition.Held, durations []string) {
	maps.DeleteFunc(lasting, func(_ string, kept condition.Held) bool { return slices.Contains(durations, kept.Duration) })
}

// Resources are the numbers a rest changes. Toxicity is nil when the input names none.
type Resources struct {
	Toxicity     *int64 `json:"toxicity,omitempty"`
	HitPoints    int64  `json:"hp"`
	ManaPoints   int64  `json:"mp"`
	Stamina      int64  `json:"stamina"`
	ActionPoints int64  `json:"ap"`
}

// Input is the `rest` command's input.
type Input struct {
	Occasion  string              `json:"occasion"`
	Actor     actor.Actor         `json:"actor"`
	Modifiers []modifier.Modifier `json:"modifiers"`
	Current   Resources           `json:"current"`
	Maximum   struct {
		Stamina int64 `json:"stamina"`
	} `json:"max"`
	// Held is what each held condition lasts; Conditions overrides it per key (docs/core/rest.md#how-long-a-condition-lasts).
	Held       map[string]condition.Held `json:"held"`
	Conditions []Condition               `json:"conditions"`
	Running    Running                   `json:"running"`
	Meal       string                    `json:"meal"` // a food eaten during the rest (docs/core/rest.md#food-at-rest)
}

// Running is the effects running on the actor, as `consume` returns them.
type Running struct {
	Ticks     []consume.Tick `json:"ticks"`
	Modifiers []consume.Held `json:"modifiers"`
}

// Result is the resources after the rest, the conditions left, the running effects after the
// occasion's food row and the meal, and a meal refused because it is not food.
type Result struct {
	Resources
	Conditions []string                  `json:"conditions"`
	Held       map[string]condition.Held `json:"held"`
	Running    Running                   `json:"running"`
	Refused    []string                  `json:"refused"`
}

// foodOrigin is the origin of every food effect; the `food` row clears it.
const foodOrigin = "core:origin/food"

func notFood(origin string) func(consume.Tick) bool {
	return func(tick consume.Tick) bool { return tick.Origin == origin }
}

func notFoodHeld(origin string) func(consume.Held) bool {
	return func(held consume.Held) bool { return held.Origin == origin }
}

// Run is the `rest` command. The maximums are the derived stats, and stamina's comes in.
func Run(ruleset *data.Ruleset, input Input) (Result, error) {
	occasion, err := ruleset.Rest.Require("rest occasion", input.Occasion)
	if err != nil {
		return Result{}, err
	}
	stats, err := derived.Compute(ruleset, input.Actor, input.Modifiers)
	if err != nil {
		return Result{}, err
	}
	var maximumOf func(resource string) (int64, error) = func(resource string) (int64, error) {
		if resource == string(data.PoolStamina) {
			return input.Maximum.Stamina, nil
		}
		statIndex, ok := ruleset.Derived.Index(resource)
		if !ok {
			return 0, &data.NotDefinedError{Kind: "rest resource", Key: resource}
		}
		return stats[statIndex], nil
	}
	var result Result = Result{Resources: input.Current, Refused: []string{}}
	var lasting map[string]condition.Held = maps.Clone(input.Held)
	if lasting == nil {
		lasting = map[string]condition.Held{}
	}
	var order []string = heldOrder(input)
	for _, listed := range input.Conditions {
		lasting[listed.Key] = condition.Held{Duration: listed.Duration}
	}
	var clearFood bool
	for _, recovery := range occasion.Recovery {
		if recovery.Resource == data.KindFood {
			clearFood = recovery.Mode == data.ModeClear
			continue
		}
		if recovery.Resource == data.ResourceConditions {
			if recovery.Mode == data.ModeClear {
				clearDurations(lasting, recovery.Durations)
			}
			continue
		}
		if recovery.Resource == string(data.PoolToxicity) {
			// empty sets stored toxicity to 0 (docs/core/modifier.md#toxicity).
			if recovery.Mode == data.ModeEmpty && result.Toxicity != nil {
				var cleared int64
				result.Toxicity = &cleared
			}
			continue
		}
		pool, known := resourcePools[recovery.Resource]
		if !known {
			return Result{}, &data.NotDefinedError{Kind: "rest resource", Key: recovery.Resource}
		}
		resourceValue := pool(&result)
		limit, err := maximumOf(recovery.Resource)
		if err != nil {
			return Result{}, err
		}
		if restore, known := restoreModes[recovery.Mode]; known {
			restore(resourceValue, limit, recovery.Numerator, recovery.Denominator)
		}
	}
	result.Held = lasting
	result.Conditions = slices.DeleteFunc(order, func(key string) bool { _, kept := lasting[key]; return !kept })
	// Food at rest: the occasion's food row, then the meal by the consume rules.
	var ticks []consume.Tick = slices.Clone(input.Running.Ticks)
	var held []consume.Held = slices.Clone(input.Running.Modifiers)
	if clearFood {
		ticks = slices.DeleteFunc(ticks, notFood(foodOrigin))
		held = slices.DeleteFunc(held, notFoodHeld(foodOrigin))
	}
	if input.Meal != "" {
		item, known := ruleset.Items["core:consumable/"+input.Meal]
		if !known || item.Type != data.KindFood {
			result.Refused = append(result.Refused, input.Meal)
		} else {
			var maximum consume.Pools
			for _, pool := range []struct {
				name   string
				target *int64
			}{{string(data.PoolHP), &maximum.HitPoints}, {string(data.PoolMP), &maximum.ManaPoints}, {string(data.PoolStamina), &maximum.Stamina}} {
				limit, err := maximumOf(pool.name)
				if err != nil {
					return Result{}, err
				}
				*pool.target = limit
			}
			eaten, err := consume.Run(ruleset, consume.Input{
				Current: consume.Current{Pools: consume.Pools{HitPoints: result.HitPoints, ManaPoints: result.ManaPoints, Stamina: result.Stamina}},
				Maximum: consume.Maximum{Pools: maximum},
				Events:  []consume.Event{{Item: input.Meal}},
			})
			if err != nil {
				return Result{}, err
			}
			result.HitPoints, result.ManaPoints, result.Stamina = eaten.HitPoints, eaten.ManaPoints, eaten.Stamina
			ticks = append(slices.DeleteFunc(ticks, notFood(foodOrigin)), eaten.Ticks...)
			held = append(slices.DeleteFunc(held, notFoodHeld(foodOrigin)), eaten.Modifiers...)
		}
	}
	if ticks == nil {
		ticks = []consume.Tick{}
	}
	if held == nil {
		held = []consume.Held{}
	}
	result.Running = Running{Ticks: ticks, Modifiers: held}
	return result, nil
}
