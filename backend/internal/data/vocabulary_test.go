package data

import "testing"

// BE_S24_13: the combat words are named types with constants whose values are the JSON words.
func TestTheCombatVocabulariesAreNamedTypesWithTheJSONWords(t *testing.T) {
	var words = map[string]string{
		string(ActionAttack): "attack", string(ActionFullAttack): "full_attack", string(ActionJab): "jab",
		string(ActionCircleCut): "circle_cut", string(ActionReapingArc): "reaping_arc",
		string(HandMain): "main", string(HandOff): "off", string(HandEmpty): "empty",
		string(DeliverySingle): "single", string(DeliveryArea): "area", string(DeliveryInstant): "instant",
		string(StanceNone): "none", string(StanceDodge): "dodge", string(StanceBlock): "block", string(StanceBulwark): "bulwark",
		string(OutcomeHit): "hit", string(OutcomeMiss): "miss", string(OutcomeCrit): "crit", string(OutcomeFumble): "fumble", string(OutcomeOutside): "outside",
		string(RangeMelee): "melee", string(RangeRanged): "ranged",
	}
	for constant, word := range words {
		if constant != word {
			t.Errorf("constant %q, want %q", constant, word)
		}
	}
	var _ Action = ActionAttack
	var _ Hand = HandMain
	var _ Delivery = DeliverySingle
	var _ Stance = StanceNone
	var _ Outcome = OutcomeHit
	var _ Range = RangeMelee
}
