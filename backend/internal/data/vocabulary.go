package data

import (
	"github.com/SETA1609/riftweave-core/backend/internal/formula"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
)

// Action is the attack action a loadout makes: the attack, the full attack, the jab, the circle cut,
// or the reaping arc. Its values are the words in ruleset/data/actions and attack_sequences.
type Action string

// The actions an attack_sequence can make.
const (
	ActionAttack     Action = "attack"
	ActionFullAttack Action = "full_attack"
	ActionJab        Action = "jab"
	ActionCircleCut  Action = "circle_cut"
	ActionReapingArc Action = "reaping_arc"
)

// Hand names a hand of an actor: the main hand, the off hand, or an empty hand.
type Hand string

// The hands.
const (
	HandMain  Hand = "main"
	HandOff   Hand = "off"
	HandEmpty Hand = "empty"
)

// Delivery is how a spell or an attack reaches its targets.
type Delivery string

// The deliveries.
const (
	DeliverySingle  Delivery = "single"
	DeliveryArea    Delivery = "area"
	DeliveryInstant Delivery = "instant"
)

// Stance is the defender's declared stance: none, dodge, block, or the bulwark.
type Stance string

// The stances a defender declares in combat.
const (
	StanceNone    Stance = "none"
	StanceDodge   Stance = "dodge"
	StanceBlock   Stance = "block"
	StanceBulwark Stance = "bulwark"
)

// Outcome is the result of one roll: a hit, a miss, a critical hit, a fumble, or a strike that fell outside.
type Outcome string

// The outcomes of a strike or an attack roll.
const (
	OutcomeHit     Outcome = "hit"
	OutcomeMiss    Outcome = "miss"
	OutcomeCrit    Outcome = "crit"
	OutcomeFumble  Outcome = "fumble"
	OutcomeOutside Outcome = "outside"
)

// Range is the attack range a strike is made at.
type Range string

// The attack ranges.
const (
	RangeMelee  Range = "melee"
	RangeRanged Range = "ranged"
)

// The weapon properties and rider flags the rules compare by name. They are untyped so a list of
// flags ([]string) compares with them directly.
const (
	PropertyLoading         = "loading"
	PropertyCanCircleCut    = "can_circle_cut"
	PropertyOffHandParry    = "off_hand_parries"
	PropertyCarryThrough    = "carry_through"
	PropertyCarryOnCrit     = "carry_on_crit"
	PropertySummoned        = "summoned"
	PropertyScissorCut      = "scissor_cut"
	PropertyParry           = "parry"
	PropertyRiposte         = "riposte"
	PropertyBulwark         = "bulwark"
	PropertyBlockWithWeapon = "block_with_weapon"
)

// PropertyReapingArc is the flag a reaping arc attack carries; it is the same word as ActionReapingArc.
const PropertyReapingArc = "reaping_arc"

// The loadout kinds a hand holds: a light weapon, a light or one-handed main hand, any weapon.
const (
	KindLight       = "light"
	KindLightWeapon = "light_weapon"
	KindOneHanded   = "one_handed"
	KindWeapon      = "weapon"
)

// The modifier operations a feature's rank scales a value by.
const (
	OperationAdd      = formula.OperationAdd
	OperationMultiply = formula.OperationMultiply
)

// ModuleWuxing is the module id of the five-phase module, and HazardArcane the hazard nature of a spell hazard.
const (
	ModuleWuxing = "wuxing"
	HazardArcane = "arcane"
)

// ArmorNone is the armor a defender wears when it wears no body armor.
const ArmorNone = "none"

// The starts a fight can begin with: a combat start, or an ambusher's surprise round.
const (
	StartCombat   = "combat"
	StartSurprise = "surprise"
)

// The modifier durations the rules compare by name, defined by the modifier package (data imports it).
const (
	DurationWhileSummoning = modifier.DurationWhileSummoning
	DurationTurns          = modifier.DurationTurns
)

// TagCrit is the resolution tag a critical success carries.
const TagCrit = "crit"
