package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/SETA1609/riftweave-core/backend/internal/bestiary"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/monster"
	"github.com/SETA1609/riftweave-core/backend/internal/stored"
)

// A GM's own monsters and NPCs (docs/backend/print.md#custom-monsters-and-npcs, BE_S09_07).

const (
	monsterSchemaFile = "monster.schema.json"
	// customMonsterRef is how the bestiary names a GM's own monster, before its key.
	customMonsterRef = "custom:monster/"
	unarmedSkill     = "unarmed"
	evasionSkill     = "evasion"
	npcTitle         = "NPCs"
	// naturalWeaponPrefix names a natural weapon, which attacks with unarmed.
	naturalWeaponPrefix = "core:natural_weapon/"
)

// The reference categories whose rows are equipment, not an indexed collection.
var equipmentCategories = []string{"weapon", "armor"}

// The slots an NPC attacks from.
var handSlots = []string{"main_hand", "off_hand"}

type monsterProblemsError struct {
	key      string
	problems []string
}

func (refused *monsterProblemsError) Error() string {
	return fmt.Sprintf("monster %q has problems: %s", refused.key, strings.Join(refused.problems, "; "))
}

// customMonster composes a written monster row and checks it as validate.py checks a monster:
// its references, its base and templates, the schema, and the maximum level.
func customMonster(ruleset *data.Ruleset, written json.RawMessage) (map[string]any, error) {
	composed, err := composeCustom(ruleset, written, nil)
	return composed.Row, err
}

// composeCustom is customMonster with the GM's other monsters, by key, for a row whose base is
// one of them (BE_S20_12), and the template slots the row fills.
func composeCustom(ruleset *data.Ruleset, written json.RawMessage, bases map[string]json.RawMessage) (monster.Composed, error) {
	var row map[string]any
	if err := json.Unmarshal(written, &row); err != nil {
		return monster.Composed{}, &monsterProblemsError{problems: []string{"the row is not a JSON object"}}
	}
	var custom map[string]map[string]any = map[string]map[string]any{}
	for name, encoded := range bases {
		var base map[string]any
		if json.Unmarshal(encoded, &base) == nil {
			custom[name] = base
		}
	}
	key, _ := row["key"].(string)
	var problems []string
	var refs map[string]bool = refIndex(ruleset)
	var indexed []string = slices.Collect(mapValues(collectionCategories))
	walkStrings(row, "", func(path, value string) {
		match := coreRef.FindStringSubmatch(value)
		if match == nil {
			return
		}
		_, item := ruleset.Items[value]
		var equipment bool = slices.Contains(equipmentCategories, match[1])
		if (equipment && !item) || (slices.Contains(indexed, match[1]) && !refs[value]) {
			problems = append(problems, fmt.Sprintf("%s: %s names no row", strings.TrimPrefix(path, "/"), value))
		}
	})
	composed, refusals := monster.Compose(ruleset.Files, row, custom)
	problems = append(problems, refusals...)
	if len(refusals) == 0 {
		invalid, err := schemaProblems(ruleset, composed.Row)
		if err != nil {
			return monster.Composed{}, err
		}
		problems = append(problems, invalid...)
		if level, _ := composed.Row["level"].(float64); int64(level) > ruleset.Progression.MaximumLevel {
			problems = append(problems, fmt.Sprintf("level %v is over the maximum level %d", level, ruleset.Progression.MaximumLevel))
		}
	}
	if len(problems) > 0 {
		return monster.Composed{}, &monsterProblemsError{key: key, problems: problems}
	}
	return composed, nil
}

// schemaProblems are the composed row against monster.schema.json's flat monster.
func schemaProblems(ruleset *data.Ruleset, composed map[string]any) ([]string, error) {
	schema, err := ruleSchema(ruleset, monsterSchemaFile)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(map[string]any{"monsters": []any{composed}})
	if err != nil {
		return nil, err
	}
	wrapper, err := jsonschema.UnmarshalJSON(strings.NewReader(string(encoded)))
	if err != nil {
		return nil, err
	}
	var invalid *jsonschema.ValidationError
	failure := schema.Validate(wrapper)
	if failure == nil {
		return nil, nil
	}
	if !asValidationError(failure, &invalid) {
		return []string{failure.Error()}, nil
	}
	var problems []string
	for _, leaf := range leaves(invalid) {
		// A composed row is the flat branch of the oneOf; the based branch's errors are noise.
		if strings.Contains(leaf.SchemaURL, "#/definitions/monsterWithBase") {
			continue
		}
		var problem string = strings.TrimPrefix("/"+strings.Join(leaf.InstanceLocation, "/"), "/monsters/0") + ": " + leaf.ErrorKind.LocalizedString(englishMessages)
		if !slices.Contains(problems, problem) {
			problems = append(problems, problem)
		}
	}
	return problems, nil
}

// printedMonster is a composed custom row as the stat block reads it.
type printedMonster struct {
	printMonster
	Label   string   `json:"label"`
	Spells  []string `json:"spells"`
	Effects []any    `json:"effects"`
}

func printCustomMonster(ruleset *data.Ruleset, label string, written json.RawMessage) (string, []pageSection, error) {
	composed, err := customMonster(ruleset, written)
	if err != nil {
		return "", nil, err
	}
	encoded, err := json.Marshal(composed)
	if err != nil {
		return "", nil, err
	}
	var row printedMonster
	if err := json.Unmarshal(encoded, &row); err != nil {
		return "", nil, err
	}
	title, sections, err := printMonsterBlock(ruleset, cmpOr(label, row.Label), &row.printMonster)
	if err != nil {
		return "", nil, err
	}
	var powers []string
	for _, effect := range row.Effects {
		line, _ := json.Marshal(effect)
		powers = append(powers, string(line))
	}
	for _, section := range []pageSection{{Heading: "Innate effects", Notes: powers}, {Heading: "Spells", Notes: row.Spells}} {
		if len(section.Notes) > 0 {
			sections = append(sections, section)
		}
	}
	return title, sections, nil
}

type printNPC struct {
	Label string        `json:"label"`
	Actor *stored.Actor `json:"actor"`
}

// printNPCs lays each NPC out as a short stat block, so several fit on a page.
func printNPCs(ruleset *data.Ruleset, npcs []printNPC) (string, []pageSection, error) {
	if len(npcs) == 0 {
		return "", nil, &data.MissingInputError{Subject: "print npc", Needs: "npcs"}
	}
	var sections []pageSection
	for _, npc := range npcs {
		section, err := npcBlock(ruleset, npc)
		if err != nil {
			return "", nil, err
		}
		sections = append(sections, section)
	}
	return npcTitle, sections, nil
}

func npcBlock(ruleset *data.Ruleset, npc printNPC) (pageSection, error) {
	var none pageSection
	if npc.Actor == nil {
		return none, &data.MissingInputError{Subject: "print npc", Needs: "actor"}
	}
	var actor *stored.Actor = npc.Actor
	modifiers := actorModifiers(ruleset, actor)
	stats, err := run(ruleset, "derived", map[string]any{"actor": characterOf(actor), "modifiers": modifiers})
	if err != nil {
		return none, err
	}
	target := func(skill string) (any, error) {
		value, err := readSkillValue(ruleset, actor, skill)
		if err != nil {
			return nil, err
		}
		result, err := run(ruleset, "modifiers", map[string]any{"value": value, "target": skill, "modifiers": modifiers})
		if err != nil {
			return nil, err
		}
		return result["value"], nil
	}
	var rows []row = attributeRows(actor.Attributes)
	for _, stat := range []string{"hp", "mp", "ap"} {
		rows = append(rows, row{Label: strings.ToUpper(stat), Attribute: "stat", Name: stat, Value: stats[stat]})
	}
	evasion, err := target(evasionSkill)
	if err != nil {
		return none, err
	}
	rows = append(rows, row{Label: evasionSkill, Attribute: "stat", Name: evasionSkill, Value: evasion})
	for _, key := range sortedKeys(actor.Skills) {
		value, err := target(key)
		if err != nil {
			return none, err
		}
		rows = append(rows, row{Label: key, Attribute: "target", Name: key, Value: value})
	}
	var armed bool
	for _, slot := range handSlots {
		held, worn := actor.Equipped[slot]
		if !worn {
			continue
		}
		for _, carried := range actor.Inventory {
			item, known := ruleset.Items[carried.Base]
			if carried.ID != held || !known || item.WeaponSkill == "" {
				continue
			}
			value, err := target(item.WeaponSkill)
			if err != nil {
				return none, err
			}
			rows = append(rows, row{Label: item.Label + " (to-hit with " + item.WeaponSkill + ")", Attribute: "to-hit", Name: carried.Base, Value: value})
			armed = true
		}
	}
	if !armed {
		value, err := target(unarmedSkill)
		if err != nil {
			return none, err
		}
		rows = append(rows, row{Label: "unarmed (to-hit)", Attribute: "to-hit", Name: unarmedSkill, Value: value})
	}
	var spells []string = slices.Sorted(slices.Values(actor.Spells))
	return pageSection{Heading: fmt.Sprintf("%s, level %d", cmpOr(npc.Label, "NPC"), actor.Level), Rows: rows, Notes: spells}, nil
}

// runBestiary is the bestiary command with the GM's own monsters composed and checked first.
func runBestiary(ruleset *data.Ruleset, input bestiary.Input) (bestiary.Output, error) {
	for _, written := range input.Custom {
		composed, err := customMonster(ruleset, written)
		if err != nil {
			return bestiary.Output{}, err
		}
		key, _ := composed["key"].(string)
		var ref string = customMonsterRef + key
		if slices.ContainsFunc(input.Own, func(other bestiary.Own) bool { return other.Ref == ref }) {
			return bestiary.Output{}, &monsterProblemsError{key: key, problems: []string{"two custom monsters have this key"}}
		}
		input.Own = append(input.Own, bestiary.Own{Ref: ref, Row: composed})
	}
	return bestiary.Run(ruleset, input)
}

// CheckedMonster is a GM's monster row checked for the editor (BE_S20_03): the row composed
// through its base and templates, its stat block as monster_sheet gives it (evasion and each
// attack's skill read), and, when it does not check, the problems in place of both.
type CheckedMonster struct {
	Composed map[string]any    `json:"composed,omitempty"`
	Sources  map[string]string `json:"sources,omitempty"`
	Filled   map[string]string `json:"filled,omitempty"`
	Sheet    map[string]any    `json:"sheet,omitempty"`
	Problems []string          `json:"problems,omitempty"`
}

// CustomMonster composes and checks a written monster row, as print and bestiary do, and gives
// its stat block. A row with problems is not an error: its problems are the result.
//
// A row whose base is another of the GM's monsters (custom:monster/<key>) finds it in bases.
func (core *Core) CustomMonster(written json.RawMessage, bases map[string]json.RawMessage) (CheckedMonster, error) {
	made, err := composeCustom(core.rules, written, bases)
	var composed map[string]any = made.Row
	var refused *monsterProblemsError
	if errors.As(err, &refused) {
		return CheckedMonster{Problems: refused.problems}, nil
	}
	if err != nil {
		return CheckedMonster{}, err
	}
	encoded, err := json.Marshal(composed)
	if err != nil {
		return CheckedMonster{}, err
	}
	var row printMonster
	if err := json.Unmarshal(encoded, &row); err != nil {
		return CheckedMonster{}, err
	}
	var read []any = []any{evasionSkill}
	for _, attack := range row.Attacks {
		var skill string = unarmedSkill
		if !strings.HasPrefix(attack.Weapon, naturalWeaponPrefix) {
			item, known := core.rules.Items[attack.Weapon]
			if !known || item.WeaponSkill == "" {
				return CheckedMonster{Problems: []string{fmt.Sprintf("attack %q: %s is no weapon", attack.Key, attack.Weapon)}}, nil
			}
			skill = item.WeaponSkill
		}
		if !slices.Contains(read, any(skill)) {
			read = append(read, skill)
		}
	}
	sheet, err := run(core.rules, "monster_sheet", map[string]any{"monster": map[string]any{
		"attributes": row.Attributes, "skills": row.Skills, "level": row.Level, "role": row.Role, "perks": row.Perks, "maneuvers": row.Maneuvers,
	}, "read_skills": read})
	if err != nil {
		var ruleError *RuleError
		if errors.As(err, &ruleError) {
			return CheckedMonster{Problems: []string{ruleError.Message}}, nil
		}
		return CheckedMonster{}, err
	}
	var head map[string]any
	_ = json.Unmarshal(written, &head)
	return CheckedMonster{Composed: composed, Sheet: sheet, Filled: made.Filled, Sources: monster.Sources(core.rules.Files, head, composed, made.Filled)}, nil
}

// MonsterOptions are the choices a custom monster has on a base (BE_S20_12): the template slots a
// row may still fill with the templates that fit them, the slots the base fills already, and the
// fields an override may change.
type MonsterOptions struct {
	Filled    map[string]string             `json:"filled"`
	Slots     map[string][]monster.Template `json:"slots"`
	Overrides []string                      `json:"overrides"`
}

// the fields a monster row's overrides never change: its identity and its own composition.
var fixedFields = []string{"id", "key", "base", "source", "templates", "overrides"}

// MonsterOptions lists the options of a probe row (key, base, and the level it states), the base
// composed as it would be saved.
func (core *Core) MonsterOptions(probe json.RawMessage, bases map[string]json.RawMessage) (MonsterOptions, error) {
	made, err := composeCustom(core.rules, probe, bases)
	if err != nil {
		return MonsterOptions{}, err
	}
	var options MonsterOptions = MonsterOptions{Filled: made.Filled, Slots: map[string][]monster.Template{}}
	if options.Filled == nil {
		options.Filled = map[string]string{}
	}
	for slot, templates := range monster.Templates(core.rules.Files) {
		if _, taken := options.Filled[slot]; !taken {
			options.Slots[slot] = templates
		}
	}
	for field := range made.Row {
		if !slices.Contains(fixedFields, field) {
			options.Overrides = append(options.Overrides, field)
		}
	}
	slices.Sort(options.Overrides)
	return options, nil
}
