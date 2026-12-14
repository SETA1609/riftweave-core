package data

// Pool names a resource pool: hit points, mana, stamina, action points, experience, or toxicity.
// Its values are the words the ruleset's JSON uses for those pools.
type Pool string

// The resource pools.
const (
	PoolHP       Pool = "hp"
	PoolMP       Pool = "mp"
	PoolStamina  Pool = "stamina"
	PoolAP       Pool = "ap"
	PoolXP       Pool = "xp"
	PoolToxicity Pool = "toxicity"
)

// The item and resource kinds that rest and consume compare by name. They are untyped so they
// compare with the plain string fields the JSON decodes into.
const (
	// KindFood is the item type of a meal, and the rest resource that clears food at rest.
	KindFood = "food"
	// ConsumeDrink and ConsumeEat are the deliveries a consumable can have.
	ConsumeDrink = "drink"
	ConsumeEat   = "eat"
	// EffectRestoreResource and EffectResist are the consumable effect keys with their own meaning.
	EffectRestoreResource = "restore_resource"
	EffectResist          = "resist"
	// ResourceConditions is the rest resource that clears conditions.
	ResourceConditions = "conditions"
	// ModeClear, ModeEmpty, ModeFull, and ModeFraction are the recovery modes a rest row names.
	ModeClear    = "clear"
	ModeEmpty    = "empty"
	ModeFull     = "full"
	ModeFraction = "fraction"
)
