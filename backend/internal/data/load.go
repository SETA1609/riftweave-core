package data

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
)

// The table-driven loader (BE_S24_07, docs/decisions/BE_S24_07_table-driven-data-loader.md): Load
// runs every step of tableFiles in order. A keyed collection is one row made by table; a file that
// is not one keyed table keeps a step of its own.

// The words the loader compares: a rest recovery counted as a fraction, and an origin's stacking.
const (
	recoveryFraction = "fraction"
	stackHighest     = "highest"
	stackReplace     = "replace"
)

// tableFile is one step of Load: the file it reads ("" when it reads several) and what it does.
type tableFile struct {
	file string
	load func(loader *rulesetLoader, ruleset *Ruleset)
}

// step is a tableFile for a file that is not one keyed table.
func step(file string, load func(loader *rulesetLoader, ruleset *Ruleset)) tableFile {
	return tableFile{file: file, load: load}
}

// table is a tableFile for one keyed collection: its rows checked, then stored in the ruleset.
func table[Row any](file, collection string, keyOf func(*Row) string, check func(*rulesetLoader, *Row), store func(*Ruleset, Table[Row])) tableFile {
	return tableFile{file: file, load: func(loader *rulesetLoader, ruleset *Ruleset) {
		store(ruleset, loadTable(loader, file, collection, keyOf, check))
	}}
}

// loadTable reads one collection into a table: its rows are checked (check may be nil), and keyed by
// keyOf. A file that does not read is one error and an empty table.
func loadTable[Row any](loader *rulesetLoader, file, collection string, keyOf func(*Row) string, check func(*rulesetLoader, *Row)) Table[Row] {
	rows, err := readRows[Row](loader.fileSystem, file, collection)
	if err != nil {
		loader.fail("%w", err)
		return newTable([]Row(nil), keyOf)
	}
	if check != nil {
		for index := range rows {
			check(loader, &rows[index])
		}
	}
	return newTable(rows, keyOf)
}

// readRows returns the rows of a collection. A collection named like its directory (skills/core.json
// with skills) is every file of that directory that holds the array, merged in file-name order
// (BE_S02_09); any other collection is the one file named.
func readRows[Row any](fileSystem fs.FS, file, collection string) ([]Row, error) {
	directory := path.Dir(file)
	if path.Base(directory) != collection {
		content, err := fs.ReadFile(fileSystem, file)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		rows, err := decodeCollection[Row](content, collection)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		return rows, nil
	}
	return readDirectory[Row](fileSystem, file, directory, collection)
}

// readDirectory merges the files of a directory that hold the collection's array, and decodes the
// merged rows. The file named by file must be one of the directory's files that holds the array:
// with none, the error names file.
func readDirectory[Row any](fileSystem fs.FS, file, directory, collection string) ([]Row, error) {
	names, err := collectionFiles(fileSystem, directory)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var files []CollectionFile
	for _, name := range names {
		content, err := fs.ReadFile(fileSystem, name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		wrapper, err := topLevelObject(content)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if _, holds := wrapper[collection]; holds {
			files = append(files, CollectionFile{Name: name, Content: content})
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: no file of %s in %s", file, collection, directory)
	}
	merged, err := MergeCollection(files, collection, identityKey, nil)
	if err != nil {
		return nil, err
	}
	rows := make([]Row, len(merged))
	for index, raw := range merged {
		if err := json.Unmarshal(raw, &rows[index]); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	return rows, nil
}

// decodeCollection decodes the array a file names collection in one pass, through a wrapper
// struct built for that name, as a hand-written `struct{ Skills []Skill }` would.
func decodeCollection[Row any](content []byte, collection string) ([]Row, error) {
	var wrapper reflect.Type = reflect.StructOf([]reflect.StructField{
		{Name: "Rows", Type: reflect.TypeFor[[]Row](), Tag: reflect.StructTag(`json:"` + collection + `"`)},
	})
	var target reflect.Value = reflect.New(wrapper)
	if err := json.Unmarshal(content, target.Interface()); err != nil {
		return nil, err
	}
	return target.Elem().Field(0).Interface().([]Row), nil
}

// tableFiles is every step of Load, in the order the rules need: the combat pipeline before the
// damage types it tags, the economy before the items it prices.
var tableFiles = []tableFile{
	step("resolution/core.json", (*rulesetLoader).loadResolution),
	table("derived/core.json", "derived", func(stat *DerivedStat) string { return stat.Key }, checkDerivedStat,
		func(ruleset *Ruleset, rows Table[DerivedStat]) { ruleset.Derived = rows }),
	step("actions/core.json", (*rulesetLoader).loadActions),
	step("rest/core.json", (*rulesetLoader).loadRest),
	step("economy/core.json", (*rulesetLoader).loadEconomy),
	table("skills/core.json", "skills", func(skill *Skill) string { return skill.Key },
		func(loader *rulesetLoader, skill *Skill) {
			skill.Ability = loader.ability("skills/core.json", skill.AssociatedAbility)
		},
		func(ruleset *Ruleset, rows Table[Skill]) { ruleset.Skills = rows }),
	table("skill_groups/core.json", "skill_groups", func(group *SkillGroup) string { return group.Key }, checkSkillGroup, storeSkillGroups),
	step("progression/core.json", (*rulesetLoader).loadProgression),
	step("combat/pipeline.json", func(loader *rulesetLoader, ruleset *Ruleset) {
		var pipeline struct{ Pipeline Pipeline }
		loader.read("combat/pipeline.json", &pipeline)
		ruleset.Pipeline = pipeline.Pipeline
	}),
	table("combat/damage_types.json", "damage_types", func(damageType *DamageType) string { return damageType.Key }, nil, storeDamageTypes),
	step("combat/situations.json", (*rulesetLoader).loadSituations),
	table("maneuvers/core.json", "maneuvers", func(maneuver *Maneuver) string { return maneuver.Key }, nil,
		func(ruleset *Ruleset, rows Table[Maneuver]) { ruleset.Maneuvers = rows }),
	step("attack_sequences/core.json", func(loader *rulesetLoader, ruleset *Ruleset) {
		loader.read("attack_sequences/core.json", &ruleset.AttackSequences)
	}),
	step("stances/core.json", func(loader *rulesetLoader, ruleset *Ruleset) { loader.read("stances/core.json", &ruleset.Stances) }),
	table("character_templates/core.json", "character_templates", func(template *CharacterTemplate) string { return template.Key }, nil,
		func(ruleset *Ruleset, rows Table[CharacterTemplate]) { ruleset.CharacterTemplates = rows }),
	step("origins/core.json", (*rulesetLoader).loadOrigins),
	step("effects/core.json", (*rulesetLoader).loadEffectRefs),
	step("conditions/core.json", (*rulesetLoader).loadConditions),
	step("", (*rulesetLoader).loadHazards),
	step("spells/core.json", func(loader *rulesetLoader, ruleset *Ruleset) {
		var spells []Spell
		loader.readSpells("spells/core.json", &spells)
		ruleset.Spells = newTable(spells, func(spell *Spell) string { return spell.Key })
	}),
	table("features/core.json", "features", func(feature *Feature) string { return feature.Key }, nil,
		func(ruleset *Ruleset, rows Table[Feature]) { ruleset.Features = rows }),
	table("races/core.json", "races", func(race *Race) string { return race.Key }, nil,
		func(ruleset *Ruleset, rows Table[Race]) { ruleset.Races = rows }),
	table("backgrounds/core.json", "backgrounds", func(background *Background) string { return background.Key }, nil,
		func(ruleset *Ruleset, rows Table[Background]) { ruleset.Backgrounds = rows }),
	table("summons/bonuses.json", "summon_bonuses", func(bonus *SummonBonus) string { return "core:summon_bonus/" + bonus.Key }, nil,
		func(ruleset *Ruleset, rows Table[SummonBonus]) { ruleset.SummonBonuses = rows }),
	table("weapon_families/core.json", "weapon_families", func(family *WeaponFamily) string { return "core:weapon_family/" + family.Key }, nil,
		func(ruleset *Ruleset, rows Table[WeaponFamily]) { ruleset.WeaponFamilies = rows }),
	table("effects/core.json", "effects", func(effect *Effect) string { return "core:effect/" + effect.Key }, nil,
		func(ruleset *Ruleset, rows Table[Effect]) { ruleset.Effects = rows }),
	step("casting/core.json", func(loader *rulesetLoader, ruleset *Ruleset) {
		var casting struct{ Casting Casting }
		loader.read("casting/core.json", &casting)
		ruleset.Casting = casting.Casting
	}),
	step("", (*rulesetLoader).loadFormulas),
	step("", func(loader *rulesetLoader, ruleset *Ruleset) {
		// Items and loot are priced in copper, so they need the economy's denominations.
		if !loader.economyLoaded {
			loader.fail("equipment and loot: not loaded, because economy/core.json did not load")
			return
		}
		loader.loadItems(ruleset)
		loader.loadLoot(ruleset)
	}),
}

func checkDerivedStat(loader *rulesetLoader, stat *DerivedStat) {
	if stat.PerPointDivisor == 0 {
		stat.PerPointDivisor = 1
	}
	stat.Ability = loader.ability("derived/core.json", stat.Attribute)
}

func checkSkillGroup(_ *rulesetLoader, group *SkillGroup) {
	for _, ref := range group.Skills {
		group.skillsKeys = append(group.skillsKeys, ref[strings.LastIndex(ref, "/")+1:])
	}
}

// storeSkillGroups keeps the groups and the group of each skill.
func storeSkillGroups(ruleset *Ruleset, groups Table[SkillGroup]) {
	ruleset.SkillGroups = groups
	ruleset.GroupOfSkill = make(map[string]*SkillGroup)
	for index := range ruleset.SkillGroups.rows {
		var group *SkillGroup = &ruleset.SkillGroups.rows[index]
		for _, key := range group.skillsKeys {
			ruleset.GroupOfSkill[key] = group
		}
	}
}

// storeDamageTypes keeps the damage types, each marked physical or pierce by the pipeline's tags.
func storeDamageTypes(ruleset *Ruleset, damageTypes Table[DamageType]) {
	for index := range damageTypes.rows {
		var damageType *DamageType = &damageTypes.rows[index]
		damageType.Physical = slices.Contains(damageType.Tags, ruleset.Pipeline.DamageReductionAppliesTag)
		damageType.Pierce = slices.Contains(damageType.Tags, ruleset.Pipeline.PierceTag)
	}
	ruleset.DamageTypes = damageTypes
}

func (loader *rulesetLoader) loadResolution(ruleset *Ruleset) {
	var resolution struct{ Resolution Resolution }
	if loader.read("resolution/core.json", &resolution) && resolution.Resolution.CriticalWindowPerTwoLuck <= 0 {
		loader.fail("resolution/core.json: crit_window_per_two_luck must be positive")
	}
	ruleset.Resolution = resolution.Resolution
}

func (loader *rulesetLoader) loadActions(ruleset *Ruleset) {
	var actions struct {
		Pool           ActionPool
		SecondsPerTurn int64 `json:"seconds_per_turn"`
		StaminaPerAP   int64 `json:"stamina_per_ap"`
		Actions        []ActionRow
	}
	if loader.read("actions/core.json", &actions) {
		actions.Pool.Ability = loader.ability("actions/core.json", actions.Pool.Attribute)
		if actions.Pool.PerPointDivisor <= 0 {
			loader.fail("actions/core.json: per_point_divisor must be positive")
		}
	}
	ruleset.SecondsPerTurn = actions.SecondsPerTurn
	ruleset.StaminaPerAP = actions.StaminaPerAP
	ruleset.Actions = Actions{Pool: actions.Pool, Actions: newTable(actions.Actions, func(action *ActionRow) string { return action.Key })}
}

func (loader *rulesetLoader) loadRest(ruleset *Ruleset) {
	var rest struct {
		Rest          []Occasion
		ToxicityDecay struct {
			PerSecond int64 `json:"per_second"`
		} `json:"toxicity_decay"`
	}
	loader.read("rest/core.json", &rest)
	ruleset.ToxicityDecayPerSecond = rest.ToxicityDecay.PerSecond
	for _, occasion := range rest.Rest {
		for _, recovery := range occasion.Recovery {
			if recovery.Mode == recoveryFraction && recovery.Denominator <= 0 {
				loader.fail("rest/core.json: %s %s has no denominator", occasion.Key, recovery.Resource)
			}
		}
	}
	ruleset.Rest = newTable(rest.Rest, func(occasion *Occasion) string { return occasion.Key })
}

func (loader *rulesetLoader) loadEconomy(ruleset *Ruleset) {
	var economy struct {
		Currency  struct{ Denominations []Denomination }
		Barter    Barter
		Merchants []Merchant
	}
	loader.economyLoaded = loader.read("economy/core.json", &economy)
	ruleset.Economy = Economy{
		Denominations: economy.Currency.Denominations,
		Barter:        economy.Barter,
		Merchants:     newTable(economy.Merchants, func(merchant *Merchant) string { return merchant.Key }),
	}
	if loader.economyLoaded && economy.Barter.MarginDivisor <= 0 {
		loader.fail("economy/core.json: barter margin_divisor must be positive")
	}
}

func (loader *rulesetLoader) loadProgression(ruleset *Ruleset) {
	var progression struct{ Progression Progression }
	if loader.read("progression/core.json", &progression) {
		var rules *Progression = &progression.Progression
		rules.LuckMaximumAbility = loader.ability("progression/core.json", rules.LuckRoll.MaximumAttribute)
		if rules.SkillCost.Normal <= 0 || rules.SkillCost.Tag <= 0 {
			loader.fail("progression/core.json: skill costs must be positive")
		}
		if rules.SkillGroupCost.MembersPerStep <= 0 {
			loader.fail("progression/core.json: skill_group_cost members_per_step must be positive")
		}
	}
	ruleset.Progression = progression.Progression
}

func (loader *rulesetLoader) loadSituations(ruleset *Ruleset) {
	var situations struct {
		Situations  []Situation  `json:"situations"`
		CalledShots []CalledShot `json:"called_shots"`
	}
	loader.read("combat/situations.json", &situations)
	ruleset.Situations = newTable(situations.Situations, func(situation *Situation) string { return situation.Key })
	ruleset.CalledShots = newTable(situations.CalledShots, func(calledShot *CalledShot) string { return calledShot.Key })
}

func (loader *rulesetLoader) loadOrigins(ruleset *Ruleset) {
	var origins struct {
		Origins []struct {
			Key, Stack string
			DefaultFor []string `json:"default_for"`
		}
	}
	loader.read("origins/core.json", &origins)
	ruleset.Origins = modifier.OriginPolicies{}
	ruleset.OriginReplaces, ruleset.OriginFor = map[string]bool{}, map[string]string{}
	for _, origin := range origins.Origins {
		var ref string = "core:origin/" + origin.Key
		ruleset.Origins[ref] = origin.Stack == stackHighest
		ruleset.OriginReplaces[ref] = origin.Stack == stackReplace
		for _, emitter := range origin.DefaultFor {
			ruleset.OriginFor[emitter] = ref
		}
	}
}
