package core

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"sort"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/spellcraft"
	"github.com/SETA1609/riftweave-core/backend/internal/stored"
)

// The `print` command (docs/backend/print.md): a printable page from the data. It is an adapter:
// every number comes from another command's result.

type printAttack struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Weapon   string `json:"weapon"`
	Ability  string `json:"ability"`
	Delivery string `json:"delivery"`
	Phase    string `json:"phase"`
	Damage   struct {
		Bonus int64  `json:"bonus"`
		Type  string `json:"type"`
	} `json:"damage"`
}

type printMonster struct {
	Attributes map[string]int64   `json:"attributes"`
	Skills     map[string]int64   `json:"skills"`
	Level      *int64             `json:"level"`
	Role       string             `json:"role"`
	Size       string             `json:"size"`
	Resist     map[string]float64 `json:"resist"`
	Attacks    []printAttack      `json:"attacks"`
	Perks      []map[string]any   `json:"perks"`
	Maneuvers  []string           `json:"maneuvers"`
}

// SheetState is which character a sheet prints (BE_S09_03): the session's state now, or the same
// character fresh for a new table.
type SheetState string

const (
	// SheetCurrent prints the resources spent, the conditions, and the held modifiers.
	SheetCurrent SheetState = "current"
	// SheetFresh prints full HP, mana, and stamina, and no condition or held modifier.
	SheetFresh SheetState = "fresh"
)

type printInput struct {
	Kind      PrintKind     `json:"kind"`
	Actor     *stored.Actor `json:"actor"`
	State     SheetState    `json:"state"`
	Spell     string        `json:"spell"`
	Condition string        `json:"condition"`
	Label     string        `json:"label"`
	Monster   *printMonster `json:"monster"`
	// Custom is a monster row as a GM writes it, composed and checked first (BE_S09_07).
	Custom json.RawMessage `json:"custom"`
	NPCs   []printNPC      `json:"npcs"`
}

type printResult struct {
	Title string `json:"title"`
	HTML  string `json:"html"`
}

func init() { commands["print"] = bind(runPrint) }

// row is one line of a printed table; Attribute and Name make the number's data- attribute.
type row struct {
	Label, Attribute, Name string
	Value                  any
}

// Data is the number's data- attribute, built here because html/template refuses a dynamic
// attribute name with a hyphen in it (data-to-hit). Attribute is one of this file's fixed names,
// and Name is escaped.
func (printed row) Data() template.HTMLAttr {
	return template.HTMLAttr(fmt.Sprintf(`data-%s="%s"`, printed.Attribute, html.EscapeString(printed.Name)))
}

type pageSection struct {
	Heading string
	Rows    []row
	Notes   []string
}

func runPrint(ruleset *data.Ruleset, input printInput) (printResult, error) {
	var title string
	var sections []pageSection
	var err error
	switch input.Kind {
	case PrintSheet:
		title, sections, err = printSheet(ruleset, input.Actor, input.State)
	case PrintSpell:
		title, sections, err = printSpell(ruleset, input.Spell)
	case PrintMonster:
		if len(input.Custom) > 0 {
			title, sections, err = printCustomMonster(ruleset, input.Label, input.Custom)
		} else {
			title, sections, err = printMonsterBlock(ruleset, input.Label, input.Monster)
		}
	case PrintNPC:
		title, sections, err = printNPCs(ruleset, input.NPCs)
	case PrintCondition:
		title, sections, err = printCondition(ruleset, input.Condition)
	default:
		return printResult{}, &data.NotDefinedError{Kind: "print kind", Key: string(input.Kind)}
	}
	if err != nil {
		return printResult{}, err
	}
	var page bytes.Buffer
	if err := pageTemplate.Execute(&page, map[string]any{"Title": title, "Style": pageStyle, "Sections": sections}); err != nil {
		return printResult{}, err
	}
	return printResult{Title: title, HTML: page.String()}, nil
}

// run calls another command and returns its result as a map.
func run(ruleset *data.Ruleset, command string, input map[string]any) (map[string]any, error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	output, err := commands[command](ruleset, body)
	if err != nil {
		return nil, err
	}
	result, _ := encodedValue(output).(map[string]any)
	return result, nil
}

func sortedKeys[V any](values map[string]V) []string {
	var keys []string = make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func attributeRows(attributes map[string]int64) []row {
	var rows []row
	for _, key := range []string{"str", "per", "end", "int", "wil", "agi", "cha", "lck"} {
		if value, has := attributes[key]; has {
			rows = append(rows, row{Label: strings.ToUpper(key), Attribute: "attribute", Name: key, Value: value})
		}
	}
	return rows
}

func printSheet(ruleset *data.Ruleset, actor *stored.Actor, state SheetState) (string, []pageSection, error) {
	if actor == nil {
		return "", nil, &data.MissingInputError{Subject: "print sheet", Needs: "actor"}
	}
	var fresh bool
	switch state {
	case "", SheetCurrent:
	case SheetFresh:
		fresh = true
	default:
		return "", nil, &data.NotDefinedError{Kind: "print state", Key: string(state)}
	}
	// A fresh sheet is the same character with nothing held: its perks stay, its conditions and
	// held modifiers go, and its resources are full.
	var sheet stored.Actor = *actor
	if fresh {
		sheet.Conditions, sheet.Modifiers = nil, nil
	}
	modifiers := actorModifiers(ruleset, &sheet)
	stats, err := run(ruleset, "derived", map[string]any{"actor": characterOf(&sheet), "modifiers": modifiers})
	if err != nil {
		return "", nil, err
	}
	var derived []row
	for _, stat := range ruleset.Derived.Rows() {
		derived = append(derived, row{Label: stat.Key, Attribute: "stat", Name: stat.Key, Value: stats[stat.Key]})
	}
	var resources = map[string]any{"hp": sheet.Resources.HitPoints, "mp": sheet.Resources.ManaPoints, "sp": sheet.Resources.Stamina}
	var current []row
	for _, pool := range []string{"hp", "mp", "sp"} {
		var value any = resources[pool]
		if fresh {
			value = stats[pool]
		}
		current = append(current, row{Label: pool, Attribute: "current", Name: pool, Value: value})
	}
	var skills []row
	for _, key := range sortedKeys(sheet.Skills) {
		value, err := readSkillValue(ruleset, &sheet, key)
		if err != nil {
			return "", nil, err
		}
		target, err := run(ruleset, "modifiers", map[string]any{"value": value, "target": key, "modifiers": modifiers})
		if err != nil {
			return "", nil, err
		}
		skills = append(skills, row{Label: key, Attribute: "target", Name: key, Value: target["value"]})
	}
	var perks []row
	for _, key := range sortedKeys(sheet.Perks) {
		perks = append(perks, row{Label: key, Attribute: "perk", Name: key, Value: sheet.Perks[key]})
	}
	var spells []string = append([]string{}, sheet.Spells...)
	sort.Strings(spells)
	var sections = []pageSection{
		{Heading: "Attributes", Rows: attributeRows(sheet.Attributes)},
		{Heading: "Derived", Rows: derived},
		{Heading: "Now: HP, mana, and stamina left", Rows: current},
		{Heading: "Skills: roll d100 at or under the target", Rows: skills},
		{Heading: "Perks (rank)", Rows: perks},
		{Heading: "Spells known", Notes: spells},
	}
	if gear := gearRows(ruleset, &sheet); len(gear) > 0 {
		sections = append(sections, pageSection{Heading: "Gear (quantity)", Rows: gear})
	}
	if len(sheet.Conditions) > 0 {
		var conditions []row
		for _, held := range sheet.Conditions {
			conditions = append(conditions, row{Label: held.Key, Attribute: "condition", Name: held.Key, Value: held.Stacks})
		}
		sections = append(sections, pageSection{Heading: "Conditions (stacks)", Rows: conditions})
	}
	if len(sheet.Modifiers) > 0 {
		var held []string
		for _, active := range sheet.Modifiers {
			held = append(held, fmt.Sprintf("%s %s %v (%s), %d turns so far", active.Modifier.Target, active.Modifier.Operation, active.Modifier.Value, active.Modifier.Source, active.TurnsElapsed))
		}
		sections = append(sections, pageSection{Heading: "Held modifiers", Notes: held})
	}
	return fmt.Sprintf("Character, level %d", sheet.Level), sections, nil
}

// gearRows are the actor's items with their quantity, each by its label, its material, and the
// slot it is worn in.
func gearRows(ruleset *data.Ruleset, actor *stored.Actor) []row {
	var slotOf map[int64]string = map[int64]string{}
	for _, slot := range sortedKeys(actor.Equipped) {
		slotOf[actor.Equipped[slot]] = slot
	}
	var rows []row
	for _, item := range actor.Inventory {
		var label string = item.Base
		if known, ok := ruleset.Items[item.Base]; ok && known.Label != "" {
			label = known.Label
		}
		if item.Material != "" {
			label += ", " + item.Material[strings.LastIndex(item.Material, "/")+1:]
		}
		if slot, worn := slotOf[item.ID]; worn {
			label += " (" + slot + ")"
		}
		rows = append(rows, row{Label: label, Attribute: "item", Name: item.Base, Value: item.Quantity})
	}
	return rows
}

func printSpell(ruleset *data.Ruleset, key string) (string, []pageSection, error) {
	spell, err := ruleset.Spells.Require("spell", key)
	if err != nil {
		return "", nil, err
	}
	// The mana is computed from the effects, never stored (DE_S02_05).
	mana, err := spellcraft.SpellMana(ruleset, spell)
	if err != nil {
		return "", nil, err
	}
	rows := []row{
		{Label: "skill", Value: spell.Color + "_magic"},
		{Label: "level", Attribute: "stat", Name: "level", Value: spell.Level},
		{Label: "mana", Attribute: "stat", Name: "mana", Value: mana},
	}
	if len(spell.Cost.Reagents) > 0 {
		rows = append(rows, row{Label: "reagents", Value: strings.Join(spell.Cost.Reagents, ", ")})
	}
	if spell.Delivery != "" {
		rows = append(rows, row{Label: "delivery", Value: spell.Delivery})
	}
	if spell.Concentration {
		rows = append(rows, row{Label: "concentration", Value: "yes"})
	}
	if spell.Save.Attribute != "" || spell.Save.Skill != "" {
		rows = append(rows, row{Label: "save", Value: strings.Trim(spell.Save.Attribute+" "+spell.Save.Skill, " ")})
	}
	var effects []string
	for _, applied := range spell.Effects {
		encoded, _ := json.Marshal(applied)
		effects = append(effects, string(encoded))
	}
	return spell.Label, []pageSection{{Heading: spell.Description, Rows: rows}, {Heading: "Effects", Notes: effects}}, nil
}

// naturalWeaponLabels are the natural weapons' labels by key, read from the data the ruleset
// was loaded from (natural_weapons/core.json).
func naturalWeaponLabels(ruleset *data.Ruleset) (map[string]string, error) {
	content, err := fs.ReadFile(ruleset.Files, "natural_weapons/core.json")
	if err != nil {
		return nil, err
	}
	var file struct {
		NaturalWeapons []struct{ Key, Label string } `json:"natural_weapons"`
	}
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, err
	}
	var labels map[string]string = make(map[string]string, len(file.NaturalWeapons))
	for _, weapon := range file.NaturalWeapons {
		labels[weapon.Key] = weapon.Label
	}
	return labels, nil
}

func printMonsterBlock(ruleset *data.Ruleset, label string, monster *printMonster) (string, []pageSection, error) {
	if monster == nil {
		return "", nil, &data.MissingInputError{Subject: "print monster", Needs: "monster"}
	}
	// The skill each attack rolls with: unarmed for a natural weapon, else the weapon's own.
	var attackSkills []string
	read := []any{"evasion"}
	for _, attack := range monster.Attacks {
		var skill string = "unarmed"
		if !strings.HasPrefix(attack.Weapon, "core:natural_weapon/") {
			item, known := ruleset.Items[attack.Weapon]
			if !known || item.WeaponSkill == "" {
				return "", nil, &data.NotDefinedError{Kind: "weapon", Key: attack.Weapon}
			}
			skill = item.WeaponSkill
		}
		attackSkills = append(attackSkills, skill)
		read = append(read, skill)
	}
	sheet, err := run(ruleset, "monster_sheet", map[string]any{"monster": map[string]any{
		"attributes": monster.Attributes, "skills": monster.Skills, "level": monster.Level, "role": monster.Role, "perks": monster.Perks, "maneuvers": monster.Maneuvers,
	}, "read_skills": read})
	if err != nil {
		return "", nil, err
	}
	skills, _ := sheet["skills"].(map[string]any)
	stats := []row{
		{Label: "HP", Attribute: "stat", Name: "hp", Value: sheet["hp"]},
		{Label: "MP", Attribute: "stat", Name: "mp", Value: sheet["mp"]},
		{Label: "AP", Attribute: "stat", Name: "ap", Value: sheet["ap"]},
		{Label: "evasion", Attribute: "stat", Name: "evasion", Value: skills["evasion"]},
	}
	labels, err := naturalWeaponLabels(ruleset)
	if err != nil {
		return "", nil, err
	}
	var attacks []row
	for index, attack := range monster.Attacks {
		// An attack's label is the weapon row's unless it names its own (DE_S02_02).
		var name string = attack.Label
		if name == "" {
			if strings.HasPrefix(attack.Weapon, "core:natural_weapon/") {
				name = labels[strings.TrimPrefix(attack.Weapon, "core:natural_weapon/")]
			} else {
				name = ruleset.Items[attack.Weapon].Label
			}
		}
		attacks = append(attacks, row{
			Label:     fmt.Sprintf("%s (%s, %s; to-hit with %s)", name, attack.Weapon, cmpOr(attack.Damage.Type, "its weapon's type"), attackSkills[index]),
			Attribute: "to-hit", Name: attack.Key, Value: skills[attackSkills[index]],
		})
	}
	var resist []row
	for _, kind := range sortedKeys(monster.Resist) {
		resist = append(resist, row{Label: kind, Attribute: "resist", Name: kind, Value: monster.Resist[kind]})
	}
	var level int64 = 1
	if monster.Level != nil {
		level = *monster.Level
	}
	return fmt.Sprintf("%s, level %d", cmpOr(label, "Monster"), level), []pageSection{
		{Heading: "Attributes", Rows: attributeRows(monster.Attributes)},
		{Heading: "Defense", Rows: stats},
		{Heading: "Attacks: to-hit is the target on d100", Rows: attacks},
		{Heading: "Resistances", Rows: resist},
	}, nil
}

func printCondition(ruleset *data.Ruleset, key string) (string, []pageSection, error) {
	condition, err := ruleset.Conditions.Table.Require("condition", key)
	if err != nil {
		return "", nil, err
	}
	rows := []row{
		{Label: "applied by", Value: strings.Join(condition.AppliedBy, ", ")},
		{Label: "removed by", Value: strings.Join(condition.RemovedBy, ", ")},
	}
	if condition.Stacking {
		rows = append(rows, row{Label: "stacks", Attribute: "stat", Name: "max_stacks", Value: condition.MaximumStacks})
	}
	var modifiers []string
	for _, held := range condition.Modifiers {
		encoded, _ := json.Marshal(held)
		modifiers = append(modifiers, string(encoded))
	}
	return condition.Label, []pageSection{{Heading: condition.Description, Rows: rows}, {Heading: "Modifiers", Notes: modifiers}}, nil
}

// The page is templates/print.html with templates/print.css inlined into its <style>, so the
// printout stays one self-contained file. Both are compiled into the binary.
//
//go:embed templates/print.html
var pageSource string

// pageStyle is template.CSS so html/template writes it into <style> unchanged: it is our own
// file, never data.
//
//go:embed templates/print.css
var pageStyle template.CSS

var pageTemplate = template.Must(template.New("print.html").Parse(pageSource))
