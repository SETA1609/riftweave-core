package arena

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/catalog"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/derived"
)

// The refs, collections, and words a foe is built from (docs/backend/sessions.md#building-the-fighters).
const (
	monsterPrefix      = "core:monster/"
	skillPrefix        = "core:skill/"
	collectionMonsters = "monsters"
	collectionWeapons  = "weapons"
	skillEvasion       = "evasion"
	propertyFinesse    = "finesse"
	propertyLight      = "light"
	propertyTwoHanded  = "two_handed"
	gripTwoHanded      = "two_handed"
	abilityStrength    = "str"
	abilityAgility     = "agi"
	defaultCount       = 1
	defaultArmorDR     = 0
)

// monsterFields is the part of a catalog monster row the builder reads.
type monsterFields struct {
	Attributes map[string]int64 `json:"attributes"`
	Attacks    []struct {
		Weapon string `json:"weapon"`
	} `json:"attacks"`
}

type agilityLuck struct {
	Agility int64 `json:"agi"`
	Luck    int64 `json:"lck"`
}

// weaponFields is the part of a catalog weapon row the builder reads.
type weaponFields struct {
	Weapon struct {
		Skill      string   `json:"skill"`
		Properties []string `json:"properties"`
		Damage     struct {
			Dice string `json:"dice"`
			Type string `json:"type"`
		} `json:"damage"`
	} `json:"weapon"`
}

// sheetFields is the part of monster_sheet's output the builder reads.
type sheetFields struct {
	Initiative int64            `json:"initiative"`
	AP         int64            `json:"ap"`
	HP         int64            `json:"hp"`
	Skills     map[string]int64 `json:"skills"`
}

// The entries a foe carries, in the shapes a party fighter's take.
type foeLoadout struct {
	Main             string   `json:"main"`
	Off              string   `json:"off"`
	MainSkill        string   `json:"main_skill"`
	WeaponProperties []string `json:"weapon_properties"`
}

type foeActor struct {
	Attributes map[string]int64 `json:"attributes"`
}

type foeMenu struct {
	Actor   foeActor   `json:"actor"`
	Loadout foeLoadout `json:"loadout"`
}

type foeAttacker struct {
	Skill            int64            `json:"skill"`
	Attributes       map[string]int64 `json:"attributes"`
	WeaponProperties []string         `json:"weapon_properties"`
}

type foeDamage struct {
	Type    string `json:"type"`
	Ability string `json:"ability"`
}

type foeDefender struct {
	EvasionSkill int64 `json:"evasion_skill"`
	ArmorDR      int64 `json:"armor_dr"`
}

// buildFoes makes one Combatant per foe, per count, from the monster rows and the commands that
// already answer each field (docs/backend/sessions.md#building-the-fighters, BE_S08_36). Each is
// on the foes side. Foes made from one entry get Rolls that put the lower number first. start joins
// them to the combatants as given.
func buildFoes(ruleset *data.Ruleset, foes []Foe) ([]Combatant, error) {
	var built []Combatant
	for _, foe := range foes {
		made, err := buildFoe(ruleset, foe)
		if err != nil {
			return nil, err
		}
		built = append(built, made...)
	}
	return built, nil
}

func buildFoe(ruleset *data.Ruleset, foe Foe) ([]Combatant, error) {
	var count int64 = foe.Count
	if count == 0 {
		count = defaultCount
	}
	if count < defaultCount {
		return nil, fmt.Errorf("count %d of %q is below %d", count, foe.Monster, defaultCount)
	}
	var control Control = foe.Control
	if control == "" {
		control = ControlManual
	}
	monsterEncoded, found, err := rowOf(ruleset, collectionMonsters, foe.Monster)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("unknown monster %q", foe.Monster)
	}
	var monster monsterFields
	if err := json.Unmarshal(monsterEncoded, &monster); err != nil {
		return nil, err
	}
	if len(monster.Attacks) == 0 {
		return nil, fmt.Errorf("monster %q has no attacks", foe.Monster)
	}
	var weaponRef string = monster.Attacks[0].Weapon
	weaponEncoded, found, err := rowOf(ruleset, collectionWeapons, weaponRef)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%q is not a weapon", weaponRef)
	}
	var weapon weaponFields
	if err := json.Unmarshal(weaponEncoded, &weapon); err != nil {
		return nil, err
	}
	var skillKey string = strings.TrimPrefix(weapon.Weapon.Skill, skillPrefix)
	var sheetRow derived.MonsterRow
	if err := json.Unmarshal(monsterEncoded, &sheetRow); err != nil {
		return nil, err
	}
	sheetOutput, err := derived.RunMonsterSheet(ruleset, derived.MonsterSheetInput{Monster: sheetRow, ReadSkills: []string{skillKey, skillEvasion}})
	if err != nil {
		return nil, err
	}
	var sheet sheetFields
	if err := reread(sheetOutput, &sheet); err != nil {
		return nil, err
	}
	var stats agilityLuck
	if err := reread(monster.Attributes, &stats); err != nil {
		return nil, err
	}
	var properties []string = append([]string{}, weapon.Weapon.Properties...)
	menu, err := encode(foeMenu{Actor: foeActor{Attributes: monster.Attributes},
		Loadout: foeLoadout{Main: grip(properties), Off: offHand(properties), MainSkill: weapon.Weapon.Skill, WeaponProperties: properties}})
	if err != nil {
		return nil, err
	}
	attacker, err := encode(foeAttacker{Skill: sheet.Skills[skillKey], Attributes: monster.Attributes, WeaponProperties: properties})
	if err != nil {
		return nil, err
	}
	damage, err := encode(foeDamage{Type: weapon.Weapon.Damage.Type, Ability: strengthOrAgility(properties)})
	if err != nil {
		return nil, err
	}
	defender, err := encode(foeDefender{EvasionSkill: sheet.Skills[skillEvasion], ArmorDR: defaultArmorDR})
	if err != nil {
		return nil, err
	}
	var key string = strings.TrimPrefix(foe.Monster, monsterPrefix)
	var built []Combatant
	for number := int64(1); number <= count; number++ {
		var identity string = key
		if count > defaultCount {
			identity = key + "-" + strconv.FormatInt(number, 10)
		}
		built = append(built, Combatant{ID: identity, Side: SideFoes, Control: control, Initiative: sheet.Initiative,
			Agility: stats.Agility, Luck: stats.Luck, AP: sheet.AP, HP: sheet.HP, Menu: menu, Attacker: attacker,
			Damage: damage, Dice: weapon.Weapon.Damage.Dice, Defender: defender, Rolls: []int64{number}})
	}
	return built, nil
}

// rowOf is the catalog row a ref names, encoded; found is false when the ref names no row.
func rowOf(ruleset *data.Ruleset, collection, ref string) (json.RawMessage, bool, error) {
	output, err := catalog.Run(ruleset, catalog.Input{Operation: catalog.OperationGet, Collection: collection, Ref: ref})
	var notDefined *data.NotDefinedError
	if errors.As(err, &notDefined) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	encoded, err := encode(output.Row.Row)
	return encoded, err == nil, err
}

// grip is the main hand a weapon's properties make: two-handed first, then light, else one-handed.
func grip(properties []string) string {
	if slices.Contains(properties, propertyTwoHanded) {
		return gripTwoHanded
	}
	if slices.Contains(properties, propertyLight) {
		return data.KindLight
	}
	return data.KindOneHanded
}

// offHand is a foe's off hand: a two-handed weapon fills it too, else it is empty
// (docs/core/combat.md#attacks-by-loadout).
func offHand(properties []string) string {
	if slices.Contains(properties, propertyTwoHanded) {
		return gripTwoHanded
	}
	return string(data.HandEmpty)
}

// strengthOrAgility is the ability a weapon's damage adds: AGI for a finesse weapon, else STR.
func strengthOrAgility(properties []string) string {
	if slices.Contains(properties, propertyFinesse) {
		return abilityAgility
	}
	return abilityStrength
}

func encode(value any) (json.RawMessage, error) {
	return json.Marshal(value)
}

// reread decodes a value through its JSON form into a typed struct.
func reread(value any, into any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, into)
}
