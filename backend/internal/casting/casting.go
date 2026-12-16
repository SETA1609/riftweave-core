// Package casting casts one spell (docs/core/casting.md): the gate, the mana and reagent
// cost, one resolution on the spell's <color>_magic skill with the armor penalty, then the
// effects, concentration, and dispel. The roll is an input.
package casting

import (
	"encoding/json"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
	"github.com/SETA1609/riftweave-core/backend/internal/resolution"
)

// dispelEffect is the effect whose magnitude ends standing spells of that level or below.
const dispelEffect = "core:effect/dispel"

// Caster is the one casting: skills, Luck, mana, and what it wears, carries, and holds.
type Caster struct {
	Skills        map[string]int64 `json:"skills"`
	Concentration *string          `json:"concentration"` // the held spell key, or nil
	Armor         string           `json:"armor"`         // heaviest category worn; "" is none
	Shield        string           `json:"shield"`        // the shield held: buckler, standard, tower; "" is none
	Flags         []string         `json:"flags"`
	Reagents      []string         `json:"reagents"`
	Attributes    actor.Attributes `json:"attributes"`
	Mana          int64            `json:"mana"`
	Summons       []string         `json:"summons"` // active summons, oldest first: a group ref each
	Minions       []string         `json:"minions"` // minions, oldest first, outside the summon limit
	Perks         []string         `json:"perks"`   // feature refs; a bound weapon reads them
	// SummonTemplates are the element templates of the active summons, which Elemental Kinship reads.
	SummonTemplates []string `json:"summon_templates"`
}

// Target is the defender: its save against an instant spell, and, when it has hp, what the
// cast's damage does to it through combat steps 2 to 8 (docs/core/casting.md#damage-to-a-target).
type Target struct {
	Attributes            actor.Attributes    `json:"attributes"`
	Skills                map[string]int64    `json:"skills"`
	Roll                  *int64              `json:"roll"` // the save roll
	HitPoints             *int64              `json:"hp"`
	ArmorDamageReduction  int64               `json:"armor_dr"`
	Resist                map[string]int64    `json:"resist"`
	EvasionSkill          *int64              `json:"evasion_skill"`
	ShieldDamageReduction *int64              `json:"shield_dr"`
	ShieldsSkill          *int64              `json:"shields_skill"`
	Stance                string              `json:"stance"`
	Flags                 []string            `json:"flags"`
	Modifiers             []modifier.Modifier `json:"modifiers"`
}

// Packet is one damage effect of a cast and what the combat steps did with it.
type Packet struct {
	Effect  string `json:"effect"`
	Type    string `json:"type"`
	Amount  int64  `json:"amount"` // the packet before the steps
	Damage  int64  `json:"damage"` // HP lost
	Evaded  bool   `json:"evaded"`
	Blocked bool   `json:"blocked"`
}

// damagePrefix names a damage effect: core:effect/damage_<damage type>.
const damagePrefix = "core:effect/damage_"

// Save is the defender's roll against an instant spell, and what it decided.
type Save struct {
	resolution.Result
	Outcome string `json:"result"`
}

// Input is the `casting` command's input.
type Input struct {
	Spell     string              `json:"spell"`
	Modifiers []modifier.Modifier `json:"modifiers"`
	Standing  []string            `json:"standing"` // spell keys on the target, for dispel
	Target    *Target             `json:"target"`   // the defender, for an instant spell's save
	Caster    Caster              `json:"caster"`
	Roll      int64               `json:"roll"`
	// CountRoll is the rolled total of a minion spell's count dice.
	CountRoll *int64 `json:"count_roll"`
	// Coating and Enchantment are core:effect/damage_<type> refs on a conjured weapon; the
	// enchantment wins (docs/core/casting.md#bound-weapons).
	Coating     string `json:"coating"`
	Enchantment string `json:"enchantment"`
}

// Result is one cast. Check is nil when nothing was rolled.
type Result struct {
	Check         *resolution.Result `json:"check"`
	Save          *Save              `json:"save"`
	Concentration *string            `json:"concentration"`
	Ended         *string            `json:"ended"`
	Outcome       string             `json:"outcome"`
	Consumed      []string           `json:"consumed"`
	Effects       []json.RawMessage  `json:"effects"`
	Dispelled     []string           `json:"dispelled"`
	Summons       []string           `json:"summons"`
	Dismissed     []string           `json:"dismissed"`
	Minions       []string           `json:"minions"`
	Mana          int64              `json:"mana"`
	// AP is the cast's AP by the spell's level after the modifiers on cast; Stamina is AP times
	// stamina_per_ap (docs/core/actions.md#cast-ap-by-level, GD_S19_08).
	AP        int64    `json:"ap"`
	Stamina   int64    `json:"stamina"`
	Damage    []Packet `json:"damage"`
	HitPoints *int64   `json:"hp"` // the target's after every packet; nil without a target hp
	// BoundWeapon is the conjured weapon of a bound weapon spell; nil (left out) otherwise.
	BoundWeapon *BoundWeapon `json:"bound_weapon,omitempty"`
}

// BoundWeapon is a conjured weapon (docs/core/casting.md#bound-weapons).
type BoundWeapon struct {
	Weapon     string            `json:"weapon"`
	Skill      string            `json:"skill"`
	Dice       string            `json:"dice"`
	Material   string            `json:"material"`
	Attack     int64             `json:"attack"`
	DamageType string            `json:"damage_type"`
	Phase      *string           `json:"phase"`
	Effects    []json.RawMessage `json:"effects"`
}

const (
	boundWeaponEffect = "core:effect/bound_weapon"
	lingeringEffect   = "core:effect/lingering_damage"
	materialPrefix    = "core:material/"
)

// The outcomes of a cast (Result.Outcome) and of a save (Save.Outcome).
const (
	outcomeCast       = "cast"
	outcomePrevented  = "prevented"
	outcomeNoMana     = "no_mana"
	outcomeNoReagents = "no_reagents"
	outcomeFailed     = "failed"
	outcomeFull       = "full"
	outcomePartial    = "partial"
)

// castState is what the rules of one cast share: the input and the spell it names, the standing
// spells, the skill and its value, the minion count, the mana paid, the cast check, and the
// result they build up. A rule that ends the cast early sets done, and Run returns the result.
type castState struct {
	ruleset    *data.Ruleset
	input      Input
	result     Result
	spell      *data.Spell
	standing   []*data.Spell
	skill      string
	skillValue int64
	minions    int64
	paid       int64
	check      resolution.Result
	done       bool
}

// Run is the `casting` command: each rule in castRules runs in order on one castState, and the
// first error ends the cast with no result.
func Run(ruleset *data.Ruleset, input Input) (Result, error) {
	state := &castState{ruleset: ruleset, input: input}
	for _, rule := range castRules {
		if err := rule(state); err != nil {
			return Result{}, err
		}
		if state.done {
			break
		}
	}
	return state.result, nil
}
