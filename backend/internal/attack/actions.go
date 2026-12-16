package attack

// BE_S24_04: the per-action table. actionTable maps each action `Run` serves (the attack, the jab,
// the full attack, the circle cut, and the opportunity attack) to the rules that differ between
// them: how its strikes aim, whether a drop carries, whether a reload fits inside, whether Scissor
// Cut applies. `Run` looks the action up once and no other function compares an action.

import "github.com/SETA1609/riftweave-core/backend/internal/data"

// strikeShape is how an action's strikes are planned (plan in plan.go).
type strikeShape uint8

const (
	// shapeOne is the attack or the jab: the loadout's strikes, or its off-hand jab, at the row's AP.
	shapeOne strikeShape = iota
	// shapeFull is the full attack: the attack's strikes plus the extra ones, over the spare AP.
	shapeFull
	// shapeCircle is the circle cut: one strike at each foe in reach.
	shapeCircle
)

// aimMode is how an action's strikes name the foes they hit (aimStrikes in sequence.go).
type aimMode uint8

const (
	// aimTargets is the caller's targets, one foe per strike.
	aimTargets aimMode = iota
	// aimFirst is the full attack's strikes, which all start at the first foe.
	aimFirst
	// aimInReach is the circle cut: one strike at each foe in reach.
	aimInReach
)

// actionRules is what one action does differently from the others.
type actionRules struct {
	// opportunity marks the opportunity attack, which runs the attack through runOpportunity.
	opportunity bool
	shape       strikeShape
	aim         aimMode
	// jab is the off-hand jab: the strike is the off hand's alone, and a shield bash reads the jab tier.
	jab bool
	// maneuver is whether an attack_sequence maneuver may be made with the action (the attack only).
	maneuver bool
	// bashes is whether a shield bash may be made (the circle cut never bashes).
	bashes bool
	// carries is whether a drop or a crit carries to a foe still standing (the circle cut never does).
	carries bool
	// aimHolds is whether a strike aimed at another foe keeps it, so a carry is not spent on it.
	aimHolds bool
	// spareAP is whether the budget is the AP the strikes leave over the row's AP.
	spareAP bool
	// reloadInside is whether a loading hand reloads inside the spare AP.
	reloadInside bool
	// ammoStops is whether an empty or unloaded hand ends the sequence instead of failing it.
	ammoStops bool
	// carryRetargets is whether a carry moves every later strike to the new foe.
	carryRetargets bool
	// scissorCut is whether Scissor Cut applies to the off hand's strikes.
	scissorCut bool
}

// actionTable is the rules of each action, keyed by the action's string.
var actionTable = map[string]actionRules{
	ActionOpportunity: {opportunity: true},
	string(data.ActionAttack): {
		shape: shapeOne, aim: aimTargets, maneuver: true, bashes: true, carries: true, aimHolds: true,
	},
	string(data.ActionJab): {
		shape: shapeOne, aim: aimTargets, jab: true, bashes: true, carries: true, aimHolds: true,
	},
	string(data.ActionFullAttack): {
		shape: shapeFull, aim: aimFirst, bashes: true, carries: true, spareAP: true, reloadInside: true,
		ammoStops: true, carryRetargets: true, scissorCut: true,
	},
	string(data.ActionCircleCut): {
		shape: shapeCircle, aim: aimInReach, aimHolds: true,
	},
}
