package core

// The words the core compares, switches on, or looks up, each named once (BE_S24_16,
// AGENTS.md#code-dispatch-and-string-literals). A field the core owns has a named type; a value read
// from a decoded map[string]any is an untyped constant, because a typed constant inside an
// interface comparison never equals the decoded string.

// Command is a command's name where the core compares one.
type Command string

const (
	CommandSession Command = "session"
	CommandDev     Command = "dev"
)

// DevOperation is one operation of the dev command (docs/backend/dev-mode.md).
type DevOperation string

const (
	DevResource  DevOperation = "resource"
	DevXP        DevOperation = "xp"
	DevLevel     DevOperation = "level"
	DevAttribute DevOperation = "attribute"
	DevSkill     DevOperation = "skill"
	DevCondition DevOperation = "condition"
	DevEffect    DevOperation = "effect"
	DevItem      DevOperation = "item"
	DevTurns     DevOperation = "turns"
	DevRest      DevOperation = "rest"
	DevPerk      DevOperation = "perk"
	DevLearn     DevOperation = "learn"
	DevGold      DevOperation = "gold"
)

// Pool is a resource pool a dev resource operation sets.
type Pool string

const (
	PoolHP Pool = "hp"
	PoolMP Pool = "mp"
	PoolSP Pool = "sp"
	PoolAP Pool = "ap"
)

// PrintKind is what the print command lays out (docs/backend/print.md).
type PrintKind string

const (
	PrintSheet     PrintKind = "sheet"
	PrintSpell     PrintKind = "spell"
	PrintSpells    PrintKind = "spells"
	PrintMonster   PrintKind = "monster"
	PrintCondition PrintKind = "condition"
	PrintNPC       PrintKind = "npc"
)

// The side a session step acts as; the attacker when left out.
const sideDefender = "defender"

// The progression and spellcraft operations a session fills from the actor and writes back, as a
// step's decoded input names them.
const (
	operationLevel    = "level"
	operationLevelUp  = "level_up"
	operationSpend    = "spend"
	operationTakePerk = "take_perk"
	operationLearn    = "learn"
)

// fieldTurns is the dev operation field a compacted log drops at 0.
const fieldTurns = "turns"

// durationTurns is a modifier's duration counted in turns.
const durationTurns = "turns"

// featureTypePerk is a feature's type for a normal perk.
const featureTypePerk = "perk"

// The author command's kind, the channel a spell's effect needs, and the shapes an export takes.
const (
	authorKindSpell   = "spell"
	channelSpell      = "spell"
	exportShapeCore   = "core"
	exportShapeModule = "module"
)
