// Package monster composes a monster row a GM writes into the flat row the commands read
// (docs/core/composition.md, docs/modules/monsters.md): the same steps and refusals as
// validate.py's _resolve_monster_bases.
package monster

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

// The files a monster composes from.
const (
	coreFile      = "monsters/core.json"
	templatesFile = "monsters/templates.json"
	basesFolder   = "monsters/bases/"
)

// The kinds of base a row names: a core monster, a creature type, and a GM's own monster
// (BE_S20_12), which the caller hands to Compose.
const (
	CustomPrefix       = "custom:monster/"
	monsterPrefix      = "core:monster/"
	creatureTypePrefix = "core:creature_type/"
	damagePrefix       = "damage_"
)

// The fields of a monster row the composition reads or writes.
const (
	fieldAttacks    = "attacks"
	fieldAttributes = "attributes"
	fieldBase       = "base"
	fieldDamage     = "damage"
	fieldEffects    = "effects"
	fieldGrowth     = "growth"
	fieldKey        = "key"
	fieldLabel      = "label"
	fieldLevel      = "level"
	fieldLoot       = "loot"
	fieldManeuvers  = "maneuvers"
	fieldOverrides  = "overrides"
	fieldPerks      = "perks"
	fieldPhase      = "phase"
	fieldResist     = "resist"
	fieldRole       = "role"
	fieldSource     = "source"
	fieldSpells     = "spells"
	fieldTags       = "tags"
	fieldTemplates  = "templates"
	extendMarker    = "$extend"
	replaceMarker   = "$replace"
)

// templateSlots is the order templates apply in, whatever order a row lists them.
var templateSlots = []string{"element", "power", "nature", "minion"}

const defaultSlot = "element"

// elementDamage are the damage effects an element template turns into its own element.
var elementDamage = map[string]bool{"core:effect/damage_fire": true, "core:effect/damage_frost": true,
	"core:effect/damage_shock": true, "core:effect/damage_acid": true, "core:effect/damage_poison": true}

type object = map[string]any

// composed is a resolved row with what a row built on it inherits besides: its creature type and
// the template slots filled.
type composed struct {
	row, creatureType object
	filled            map[string]string
}

type composer struct {
	files     fs.FS
	core      map[string]object
	custom    map[string]object
	templates map[string]object
	problems  []string
}

// Composed is the flat row of a written monster row, and the template of each slot it fills, its
// base's and its own.
type Composed struct {
	Row    map[string]any
	Filled map[string]string
}

// Compose is the flat row of one written monster row, or every reason it does not compose. A row
// whose base is a GM's own monster (custom:monster/<key>) finds it in custom, by key.
func Compose(files fs.FS, row map[string]any, custom map[string]map[string]any) (Composed, []string) {
	var made composer = composer{files: files, core: byKey(files, coreFile, "monsters"), custom: custom, templates: byKey(files, templatesFile, "monster_templates")}
	// The row's own key starts the chain, so a monster that is its own base, however far round, is a cycle.
	var chain []string
	if key, _ := row[fieldKey].(string); key != "" && custom != nil {
		chain = []string{CustomPrefix + key}
	}
	result, ok := made.resolve(row, chain)
	if !ok || len(made.problems) > 0 {
		return Composed{}, made.problems
	}
	return Composed{Row: result.row, Filled: result.filled}, nil
}

// byKey is the rows of a collection keyed by their key. A collection named like its directory is every
// file of that directory (data.CollectionRows); a file that does not read has no rows.
func byKey(files fs.FS, file, wrapper string) map[string]object {
	var found map[string]object = map[string]object{}
	merged, err := data.CollectionRows(files, file, wrapper)
	if err != nil {
		return found
	}
	for _, raw := range merged {
		var row object
		if json.Unmarshal(raw, &row) != nil {
			return found
		}
		key, _ := row[fieldKey].(string)
		found[key] = row
	}
	return found
}

func (made *composer) refuse(format string, arguments ...any) (composed, bool) {
	made.problems = append(made.problems, fmt.Sprintf(format, arguments...))
	return composed{}, false
}

func (made *composer) resolve(entry object, chain []string) (composed, bool) {
	key, _ := entry[fieldKey].(string)
	baseRef, _ := entry[fieldBase].(string)
	if baseRef == "" {
		return composed{row: entry, filled: map[string]string{}}, true
	}
	overrides, ok := entry[fieldOverrides].(object)
	if !ok {
		return made.refuse("monster '%s': base '%s' has no overrides object", key, baseRef)
	}
	var start composed
	parentKey, derived := strings.CutPrefix(baseRef, monsterPrefix)
	if strings.HasPrefix(baseRef, CustomPrefix) {
		parentKey, derived = baseRef, true
	}
	if derived {
		start, ok = made.derive(key, parentKey, overrides, chain)
	} else {
		start, ok = made.fromType(key, baseRef, overrides)
	}
	if !ok {
		return composed{}, false
	}
	layers, filled, ok := made.slots(key, entry[fieldTemplates], start.filled)
	if !ok {
		return composed{}, false
	}
	var row object = clone(start.row)
	for _, template := range layers {
		apply(row, template)
	}
	for _, path := range copies(row, overrides, "") {
		// A derived monster states its level.
		if !(derived && path == fieldLevel) {
			made.problems = append(made.problems, fmt.Sprintf("monster '%s': overrides.%s equals what it inherits; drop it", key, path))
		}
	}
	for field, value := range overrides {
		row[field] = merge(row[field], value)
	}
	delete(row, "id")
	row[fieldKey] = key
	if source, has := entry[fieldSource]; has {
		row[fieldSource] = source
	}
	return composed{row: row, creatureType: start.creatureType, filled: filled}, true
}

// derive starts from another monster, grown by its creature type for the level difference.
func (made *composer) derive(key, parentKey string, overrides object, chain []string) (composed, bool) {
	if slices.Contains(chain, parentKey) {
		return made.refuse("monster '%s': base monster cycle %s", key, strings.Join(append(chain, parentKey), " -> "))
	}
	parent, known := made.core[parentKey]
	var name string = monsterPrefix + parentKey
	if custom, isCustom := strings.CutPrefix(parentKey, CustomPrefix); isCustom {
		parent, known = made.custom[custom]
		name = parentKey
	}
	if !known {
		return made.refuse("monster '%s': base monster '%s' does not exist", key, name)
	}
	level, stated := overrides[fieldLevel].(float64)
	if !stated {
		return made.refuse("monster '%s': a derived monster states its level in overrides", key)
	}
	resolved, ok := made.resolve(parent, append(chain, parentKey))
	if !ok {
		return composed{}, false
	}
	var row object = clone(resolved.row)
	delete(row, "id")
	delete(row, fieldKey)
	delete(row, fieldSource)
	growth, _ := resolved.creatureType[fieldGrowth].(object)
	parentLevel, has := resolved.row[fieldLevel].(float64)
	if !has {
		parentLevel = level
	}
	if delta := level - parentLevel; delta != 0 && growth != nil {
		attributes := copyOf(row[fieldAttributes])
		rules, _ := growth[fieldAttributes].(object)
		for ability, rule := range rules {
			if value, held := attributes[ability].(float64); held {
				attributes[ability] = max(1, math.RoundToEven(value+perLevel(rule)*delta))
			}
		}
		row[fieldAttributes] = attributes
		if delta > 0 {
			damage, _ := growth["damage_per_level"].(float64)
			growDamage(row, math.RoundToEven(damage*delta))
		}
	}
	return composed{row: row, creatureType: resolved.creatureType, filled: resolved.filled}, true
}

// fromType starts from a creature type, its attributes grown to the row's level.
func (made *composer) fromType(key, baseRef string, overrides object) (composed, bool) {
	name, typed := strings.CutPrefix(baseRef, creatureTypePrefix)
	var creatureType object
	if typed && !strings.ContainsAny(name, "/.") {
		if content, err := fs.ReadFile(made.files, basesFolder+name+".json"); err == nil {
			_ = json.Unmarshal(content, &creatureType)
		}
	}
	if creatureType == nil {
		return made.refuse("monster '%s': base '%s' not found in bases/", key, baseRef)
	}
	var row object = clone(creatureType)
	delete(row, fieldGrowth)
	typeLevel, has := creatureType[fieldLevel].(float64)
	if !has {
		typeLevel = 1
	}
	level, stated := overrides[fieldLevel].(float64)
	if !stated || level == 0 {
		level = typeLevel
	}
	growth, _ := creatureType[fieldGrowth].(object)
	if rules, _ := growth[fieldAttributes].(object); len(rules) > 0 {
		attributes, _ := creatureType[fieldAttributes].(object)
		var grown object = object{}
		for ability, rule := range rules {
			value, held := attributes[ability].(float64)
			if !held {
				value = 1
			}
			grown[ability] = max(1, math.RoundToEven(value+perLevel(rule)*(level-typeLevel)))
		}
		row[fieldAttributes] = grown
	}
	return composed{row: row, creatureType: creatureType, filled: map[string]string{}}, true
}

func perLevel(rule any) float64 {
	fields, _ := rule.(object)
	value, _ := fields["per_level"].(float64)
	return value
}

// slots are the row's templates in slot order, with the slots filled after them.
func (made *composer) slots(key string, listed any, inherited map[string]string) ([]object, map[string]string, bool) {
	var bySlot map[string]string = map[string]string{}
	names, _ := listed.([]any)
	for _, raw := range names {
		name, _ := raw.(string)
		template, known := made.templates[name]
		if !known {
			made.refuse("monster '%s': template '%s' not found in monsters/templates.json", key, name)
			return nil, nil, false
		}
		slot, _ := template["slot"].(string)
		if slot == "" {
			slot = defaultSlot
		}
		other, taken := bySlot[slot]
		if !taken {
			other, taken = inherited[slot]
		}
		if taken {
			made.refuse("monster '%s': templates '%s' and '%s' are both in the %s slot", key, other, name, slot)
			return nil, nil, false
		}
		bySlot[slot] = name
	}
	var layers []object
	for _, slot := range templateSlots {
		if name, has := bySlot[slot]; has {
			layers = append(layers, made.templates[name])
		}
	}
	var filled map[string]string = maps.Clone(inherited)
	if filled == nil {
		filled = map[string]string{}
	}
	maps.Copy(filled, bySlot)
	return layers, filled, true
}

// apply is one template on a row (docs/modules/monsters.md#templates).
func apply(row, template object) {
	phase, hasPhase := template[fieldPhase]
	damageType, retypes := template["damage_type"].(string)
	if hasPhase {
		row[fieldPhase] = phase
	}
	if attacks := objects(row[fieldAttacks]); len(attacks) > 0 {
		for _, attack := range attacks {
			if retypes {
				damage := copyOf(attack[fieldDamage])
				if _, named := damage["type"]; !named {
					damage["type"] = damageType
					attack[fieldDamage] = damage
				}
			}
			if hasPhase {
				attack[fieldPhase] = phase
			}
		}
		row[fieldAttacks] = list(attacks)
	}
	if effects := objects(row[fieldEffects]); retypes && len(effects) > 0 {
		for _, effect := range effects {
			if ref, _ := effect["effect"].(string); elementDamage[ref] {
				effect["effect"] = "core:effect/" + damagePrefix + damageType
			}
		}
		row[fieldEffects] = list(effects)
	}
	if added, _ := template[fieldAttributes].(object); len(added) > 0 {
		attributes := copyOf(row[fieldAttributes])
		for ability, add := range added {
			held, _ := attributes[ability].(float64)
			amount, _ := add.(float64)
			attributes[ability] = max(1, held+amount)
		}
		row[fieldAttributes] = attributes
	}
	if role, has := template[fieldRole]; has {
		row[fieldRole] = role
	}
	if added, _ := template[fieldResist].(object); len(added) > 0 {
		resist := copyOf(row[fieldResist])
		for kind, add := range added {
			held, _ := resist[kind].(float64)
			amount, _ := add.(float64)
			resist[kind] = held + amount
		}
		row[fieldResist] = resist
	}
	appendNew(row, template, fieldSpells)
	if loot, _ := template[fieldLoot].([]any); len(loot) > 0 {
		held, _ := row[fieldLoot].([]any)
		row[fieldLoot] = append(slices.Clone(held), loot...)
	}
	appendNew(row, template, fieldManeuvers)
	addPerks(row, template)
	appendNew(row, template, fieldTags)
	label, _ := row[fieldLabel].(string)
	if prefix, _ := template["label_prefix"].(string); label != "" && prefix != "" {
		row[fieldLabel] = prefix + " " + label
	}
}

// appendNew appends the template's entries of a list that the row does not hold.
func appendNew(row, template object, field string) {
	added, _ := template[field].([]any)
	if len(added) == 0 {
		return
	}
	held, _ := row[field].([]any)
	var result []any = slices.Clone(held)
	for _, value := range added {
		if !slices.ContainsFunc(result, func(other any) bool { return reflect.DeepEqual(other, value) }) {
			result = append(result, value)
		}
	}
	row[field] = result
}

// addPerks adds the template's perks; when both name one, the higher rank is kept.
func addPerks(row, template object) {
	added := objects(template[fieldPerks])
	if len(added) == 0 {
		return
	}
	perks := objects(row[fieldPerks])
	for _, perk := range added {
		var index int = slices.IndexFunc(perks, func(mine object) bool { return mine["perk"] == perk["perk"] })
		if index < 0 {
			perks = append(perks, perk)
		} else if rankOf(perk) > rankOf(perks[index]) {
			perks[index]["rank"] = perk["rank"]
		}
	}
	row[fieldPerks] = list(perks)
}

func rankOf(perk object) float64 {
	if rank, has := perk["rank"].(float64); has {
		return rank
	}
	return 1
}

// growDamage adds a damage growth step to every attack's bonus and every damage effect.
func growDamage(row object, step float64) {
	if step == 0 {
		return
	}
	if attacks := objects(row[fieldAttacks]); len(attacks) > 0 {
		for _, attack := range attacks {
			damage := copyOf(attack[fieldDamage])
			bonus, _ := damage["bonus"].(float64)
			damage["bonus"] = bonus + step
			attack[fieldDamage] = damage
		}
		row[fieldAttacks] = list(attacks)
	}
	if effects := objects(row[fieldEffects]); len(effects) > 0 {
		for _, effect := range effects {
			ref, _ := effect["effect"].(string)
			if magnitude, has := effect["magnitude"].(float64); has && strings.HasPrefix(ref[strings.LastIndex(ref, "/")+1:], damagePrefix) {
				effect["magnitude"] = magnitude + step
			}
		}
		row[fieldEffects] = list(effects)
	}
}

// merge lands one override on what the row inherits (docs/core/composition.md#how-an-override-lands).
func merge(base, override any) any {
	fields, isObject := override.(object)
	if !isObject {
		return override
	}
	if items, extends := fields[extendMarker]; extends {
		added, isList := items.([]any)
		if !isList {
			return base
		}
		held, _ := base.([]any)
		return append(slices.Clone(held), added...)
	}
	if value, replaces := fields[replaceMarker]; replaces {
		return value
	}
	held, hadObject := base.(object)
	if !hadObject {
		return override
	}
	var merged object = maps.Clone(held)
	for field, value := range fields {
		merged[field] = merge(held[field], value)
	}
	return merged
}

// copies are the override paths that equal what the row inherits.
func copies(inherited, override any, path string) []string {
	fields, isObject := override.(object)
	if isObject {
		if _, extends := fields[extendMarker]; extends {
			return nil
		}
		value, replaces := fields[replaceMarker]
		held, both := inherited.(object)
		switch {
		case replaces:
			override = value
		case both:
			return fieldCopies(held, fields, path)
		}
	}
	if path != "" && reflect.DeepEqual(inherited, override) {
		return []string{path}
	}
	return nil
}

// fieldCopies searches an object field by field.
func fieldCopies(inherited, override object, path string) []string {
	var found []string
	for _, field := range slices.Sorted(maps.Keys(override)) {
		if value, has := inherited[field]; has {
			found = append(found, copies(value, override[field], strings.TrimPrefix(path+"."+field, "."))...)
		}
	}
	return found
}

// clone is a deep copy of a decoded row.
func clone(row object) object {
	var copied object = object{}
	encoded, _ := json.Marshal(row)
	_ = json.Unmarshal(encoded, &copied)
	return copied
}

// copyOf is a shallow copy of an object field, empty when the row has none.
func copyOf(value any) object {
	held, _ := value.(object)
	var copied object = object{}
	maps.Copy(copied, held)
	return copied
}

// objects are copies of the objects of a list field.
func objects(value any) []object {
	items, _ := value.([]any)
	var found []object
	for _, item := range items {
		if held, ok := item.(object); ok {
			found = append(found, clone(held))
		}
	}
	return found
}

func list(items []object) []any {
	var result []any = make([]any, len(items))
	for index, item := range items {
		result[index] = item
	}
	return result
}

// Template is a template a row may take: its key, label, and slot.
type Template struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Slot  string `json:"slot"`
}

// Templates are the monster templates by slot, in the order the slots apply and then by key.
func Templates(files fs.FS) map[string][]Template {
	var found map[string][]Template = map[string][]Template{}
	for key, row := range byKey(files, templatesFile, "monster_templates") {
		slot, _ := row["slot"].(string)
		if slot == "" {
			slot = defaultSlot
		}
		label, _ := row[fieldLabel].(string)
		found[slot] = append(found[slot], Template{Key: key, Label: label, Slot: slot})
	}
	for slot := range found {
		slices.SortFunc(found[slot], func(left, right Template) int { return strings.Compare(left.Key, right.Key) })
	}
	return found
}

// The places a field of a composed row comes from.
const (
	SourceOverridden = "overridden"
	SourceTemplated  = "templated"
	SourceInherited  = "inherited"
)

// Sources say, for each field of the composed row, whether the row's own overrides set it, a
// template it holds (its base's too) changed it, or it is what the base gives.
func Sources(files fs.FS, row, composed object, filled map[string]string) map[string]string {
	var templates map[string]object = byKey(files, templatesFile, "monster_templates")
	overrides, _ := row[fieldOverrides].(object)
	var sources map[string]string = map[string]string{}
	for field := range composed {
		if field == fieldKey {
			continue
		}
		sources[field] = SourceInherited
		for _, name := range filled {
			if _, has := templates[name][field]; has {
				sources[field] = SourceTemplated
			}
		}
		if _, has := overrides[field]; has {
			sources[field] = SourceOverridden
		}
	}
	return sources
}
