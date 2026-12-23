package attack

// BE_S24_04: the plan of an action's strikes, in order, and the AP it spends: the loadout's row for
// an attack or a jab, the extra strikes of a full attack, the foes of a circle cut, and the
// attack_sequence maneuver an attack may be made as (Split Nock). Each shape is one method.

import (
	"fmt"
	"slices"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// planned is one strike of the queue: its hand, its attack value, the foe it aims at, and whether
// it is a free strike (after a drop) or a carried one.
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

// softening is the mainhand and offhand penalties of the attacker's modifiers.
type softening struct {
	main, off int64
}

// of is the penalty that softens a strike of the hand.
func (penalties softening) of(kind data.Hand) int64 {
	switch kind {
	case data.HandMain:
		return penalties.main
	case data.HandOff:
		return penalties.off
	}
	return 0
}

// planAll is the plan, then the attack_sequence maneuver it is made as, if any.
func (s *sequence) planAll() ([]planned, int64, error) {
	strikes, actionPoints, err := s.plan()
	if err != nil {
		return nil, 0, err
	}
	return s.withManeuver(strikes, actionPoints)
}

// plan is the action's strikes in order, as hand and attack value, and the AP it spends.
func (s *sequence) plan() ([]planned, int64, error) {
	mainSoft, err := s.on(targetMainhandPenalty)
	if err != nil {
		return nil, 0, err
	}
	offSoft, err := s.on(targetOffhandPenalty)
	if err != nil {
		return nil, 0, err
	}
	penalties := softening{main: mainSoft, off: offSoft}
	table := make([]planned, 0, len(s.row.Strikes))
	for _, strike := range s.row.Strikes {
		table = append(table, planned{hand: strike.Hand, attack: soften(strike.Attack, penalties.of(strike.Hand))})
	}
	switch s.rules.shape {
	case shapeOne:
		return s.single(table, offSoft)
	case shapeCircle:
		return s.circleStrikes()
	}
	return s.fullStrikes(table)
}

// checkFullAP is an error when the input's AP does not cover the row's AP and the full attack's
// minimum extra AP.
func (s *sequence) checkFullAP() error {
	var need int64 = s.row.AP + s.ruleset.AttackSequences.FullAttack.MinExtraAP
	if s.input.AP == nil || *s.input.AP < need {
		return fmt.Errorf("%s needs %d AP", s.input.Action, need)
	}
	return nil
}

// single is the attack's or the jab's strikes: the row's strikes, or the off-hand jab alone.
func (s *sequence) single(table []planned, offSoft int64) ([]planned, int64, error) {
	var cost int64 = s.row.AP
	if s.rules.jab {
		if s.row.Jab == nil {
			return nil, 0, fmt.Errorf("a jab needs a weapon in the off hand (%s has none)", s.row.Key)
		}
		table, cost = []planned{{hand: data.HandOff, attack: soften(s.row.Jab.Attack, offSoft)}}, s.row.Jab.AP
	}
	if s.input.AP != nil && *s.input.AP < cost {
		return nil, 0, fmt.Errorf("%s needs %d AP", s.input.Action, cost)
	}
	return table, cost, nil
}

// fullStrikes is the full attack's strikes: the row's, then the extra main-hand strikes that
// full_attack_strikes adds, and the extra off-hand strike, unless Espada y Daga's off hand parries.
func (s *sequence) fullStrikes(table []planned) ([]planned, int64, error) {
	if err := s.checkFullAP(); err != nil {
		return nil, 0, err
	}
	sequences := &s.ruleset.AttackSequences
	extra, err := s.on(targetFullAttackStrikes)
	if err != nil {
		return nil, 0, err
	}
	var count int64 = max(min(extra, int64(len(sequences.FullAttack.ExtraMainAttacks))), 0)
	for _, value := range sequences.FullAttack.ExtraMainAttacks[:count] {
		table = append(table, planned{hand: data.HandMain, attack: value})
	}
	offExtra, err := s.on(targetFullAttackOffStrikes)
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
	if slices.Contains(s.flags, data.PropertyOffHandParry) {
		// Espada y Daga: the off-hand weapon parries instead of striking in a full attack.
		table = slices.DeleteFunc(table, func(strike planned) bool { return strike.hand == data.HandOff })
	}
	return table, *s.input.AP, nil
}

// circleStrikes is the circle cut's strikes: one main-hand strike for each foe, which needs the
// can_circle_cut property and a main hand the circle cut covers.
func (s *sequence) circleStrikes() ([]planned, int64, error) {
	if err := s.checkFullAP(); err != nil {
		return nil, 0, err
	}
	if !slices.Contains(s.flags, data.PropertyCanCircleCut) {
		return nil, 0, &data.MissingInputError{Subject: "circle_cut", Needs: "a perk that grants can_circle_cut"}
	}
	circle := &s.ruleset.AttackSequences.CircleCut
	if !slices.Contains(circle.Main, s.input.Loadout.Main) {
		return nil, 0, &data.MissingInputError{Subject: "circle_cut", Needs: either(circle.Main)}
	}
	strikes := make([]planned, len(s.input.Foes))
	for index := range strikes {
		strikes[index] = planned{hand: data.HandMain, attack: circle.Attack}
	}
	return strikes, *s.input.AP, nil
}

// withManeuver is the attack made as an attack_sequence maneuver (Split Nock,
// docs/core/actions.md#ranged-maneuvers): its strikes of the main hand, each at its attack, for
// the attack's AP plus its own. Without a maneuver the plan stands.
func (s *sequence) withManeuver(strikes []planned, cost int64) ([]planned, int64, error) {
	input := s.input
	if input.Maneuver == "" {
		return strikes, cost, nil
	}
	maneuver, err := s.ruleset.Maneuvers.Require("maneuver", input.Maneuver)
	if err != nil {
		return nil, 0, err
	}
	if err := s.ruleset.CheckManeuver(maneuver, data.ManeuverAttackSequence, data.AtRankOne(input.Attacker.Perks), input.Attacker.Maneuvers); err != nil {
		return nil, 0, err
	}
	if !s.rules.maneuver {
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
