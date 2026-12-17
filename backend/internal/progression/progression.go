// Package progression is XP, level, the skill points of a level-up, spending them on a skill
// or a skill group, reading a skill off a sheet, taking a perk, and checking a creation
// point-buy (docs/core/progression.md). The curve, the
// caps, and the costs are in the data.
package progression

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/formula"
)

// Input is the `progression` command's input; `op` says which fields it reads.
type Input struct {
	Operation  string       `json:"operation"`
	Level      *int64       `json:"level"`
	Experience *int64       `json:"xp"`
	Actor      *actor.Actor `json:"actor"`
	LuckRoll   *int64       `json:"luck_roll"`
	HPRoll     *int64       `json:"hp_roll"`
	MPRoll     *int64       `json:"mp_roll"`
	SPRoll     *int64       `json:"sp_roll"`
	Skill      *int64       `json:"skill"`
	Tagged     *bool        `json:"tagged"`
	Points     *int64       `json:"points"`
	Group      *string      `json:"group"`
	Read       *string      `json:"read"`
	// Groups is a grouped sheet: the ranks of each tracked skill group. Nil is a full sheet.
	Groups map[string]int64 `json:"groups"`
	// Key is the skill a session buys with spend; the command does not read it.
	Key   *string          `json:"key"`
	Perks map[string]int64 `json:"perks"`
	Perk  *string          `json:"perk"`
	// Tags and Keys are for options: the tag skills answered back, and the perks to check (every perk when none).
	Tags []string `json:"tags"`
	Keys []string `json:"keys"`
}

// unmet is one requirement of a perk that fails.
// Needs is the kind of prerequisite an unmet entry names.
type Needs string

const (
	NeedsRank        Needs = "rank"
	NeedsLevel       Needs = "level"
	NeedsAttribute   Needs = "attribute"
	NeedsSkill       Needs = "skill"
	NeedsPerk        Needs = "perk"
	NeedsWeapon      Needs = "weapon"
	NeedsNotExcluded Needs = "not_excluded"
	// NeedsTemplate is the entry of a perk only a character template grants (GD_S20_16, BE_S20_17).
	NeedsTemplate Needs = "template"
)

type unmet struct {
	Needs   Needs    `json:"needs"`
	Key     string   `json:"key,omitempty"`
	Keys    []string `json:"keys,omitempty"`
	Minimum *int64   `json:"min,omitempty"`
	Maximum *int64   `json:"max,omitempty"`
	Has     *int64   `json:"has,omitempty"`
	// A weapon requirement: the skill key and the properties the held weapon must and must not carry.
	Skill  string   `json:"skill,omitempty"`
	Family string   `json:"family,omitempty"`
	Allow  []string `json:"allow_properties,omitempty"`
	Deny   []string `json:"deny_properties,omitempty"`
}

type perkResult struct {
	Taken bool    `json:"taken"`
	Perk  string  `json:"perk"`
	Rank  int64   `json:"rank"`
	Unmet []unmet `json:"unmet"`
}

type readResult struct {
	Value    int64  `json:"value"`
	ReadFrom string `json:"read_from"`
}

type experienceResult struct {
	Total int64  `json:"xp_total"`
	Step  *int64 `json:"xp_step"`
}

type levelResult struct {
	Level int64 `json:"level"`
}

// LevelUpResult is what level_up answers; the build command reads it (BE_S07_05).
type LevelUpResult struct {
	Gain        map[string]int64 `json:"gain"`
	SkillPoints int64            `json:"skill_points"`
	Perks       int64            `json:"perks"`
}

type spendResult struct {
	Ranks int64 `json:"ranks"`
	Spent int64 `json:"spent"`
	Left  int64 `json:"left"`
}

func requireField(operation, field string, given bool) error {
	if given {
		return nil
	}
	return &data.MissingInputError{Subject: "progression " + operation, Needs: field}
}

// The operation names the `progression` command takes. Each is a row of operations below.
const (
	operationXP        = "xp"
	operationLevel     = "level"
	operationLevelUp   = "level_up"
	operationSpend     = "spend"
	operationPointBuy  = "point_buy"
	operationReadSkill = "read_skill"
	operationTakePerk  = "take_perk"
)

// operations answers each operation name with its handler. Adding an operation is one row.
var operations = map[string]func(*data.Ruleset, Input) (any, error){
	operationXP:        runExperience,
	operationLevel:     runLevel,
	operationLevelUp:   runLevelUp,
	operationSpend:     runSpend,
	operationPointBuy:  runPointBuy,
	operationReadSkill: runReadSkill,
	operationTakePerk:  runTakePerk,
	operationOptions:   runOptions,
	operationListPerks: runListPerks,
}

// Run is the `progression` command. Its result type depends on `op`. An unknown operation names
// the ones that exist.
func Run(ruleset *data.Ruleset, input Input) (any, error) {
	if handler, known := operations[input.Operation]; known {
		return handler(ruleset, input)
	}
	return nil, &data.NotDefinedError{Kind: "progression operation", Key: input.Operation, Known: slices.Sorted(maps.Keys(operations))}
}

func runExperience(ruleset *data.Ruleset, input Input) (any, error) {
	return experienceFor(input, &ruleset.Progression)
}

func runLevel(ruleset *data.Ruleset, input Input) (any, error) {
	var rules *data.Progression = &ruleset.Progression
	if err := requireField(input.Operation, "xp", input.Experience != nil); err != nil {
		return nil, err
	}
	var level int64 = rules.StartLevel
	for level < rules.MaximumLevel {
		needed, err := rules.ExperienceToReach.Evaluate(nil, formula.Variable{Name: "level", Value: level + 1})
		if err != nil {
			return nil, err
		}
		if needed > *input.Experience {
			break
		}
		level++
	}
	return levelResult{Level: level}, nil
}

func runLevelUp(ruleset *data.Ruleset, input Input) (any, error) {
	var rules *data.Progression = &ruleset.Progression
	if err := requireField(input.Operation, "actor and the four rolls", input.Actor != nil && input.LuckRoll != nil && input.HPRoll != nil && input.MPRoll != nil && input.SPRoll != nil); err != nil {
		return nil, err
	}
	var attributes actor.Attributes = input.Actor.Attributes
	if !attributes.Has(rules.LuckMaximumAbility) {
		return nil, &data.MissingInputError{Subject: "progression level_up", Needs: "the " + rules.LuckMaximumAbility.String() + " attribute"}
	}
	if *input.LuckRoll < rules.LuckRoll.Minimum || *input.LuckRoll > attributes.Get(rules.LuckMaximumAbility) {
		return nil, errors.New("luck_roll out of range")
	}
	highest, err := rules.PoolRollMaximum.Evaluate(&attributes)
	if err != nil {
		return nil, err
	}
	var gain map[string]int64 = make(map[string]int64, 3)
	for _, pool := range []struct {
		roll *int64
		key  string
	}{{input.HPRoll, "hp"}, {input.MPRoll, "mp"}, {input.SPRoll, "sp"}} {
		if *pool.roll < 0 || *pool.roll > highest {
			return nil, errors.New(pool.key + "_roll out of range")
		}
		stat, err := ruleset.Derived.Require("derived stat", pool.key)
		if err != nil {
			return nil, err
		}
		gain[pool.key] = stat.PerLevelFlat + *pool.roll
	}
	points, err := rules.SkillPoints.Evaluate(&attributes, formula.Variable{Name: "luck_roll", Value: *input.LuckRoll})
	if err != nil {
		return nil, err
	}
	return LevelUpResult{SkillPoints: points, Perks: rules.PerksPerLevel, Gain: gain}, nil
}

func runSpend(ruleset *data.Ruleset, input Input) (any, error) {
	var rules *data.Progression = &ruleset.Progression
	var allGiven bool = input.Skill != nil && input.Tagged != nil && input.Points != nil
	if err := requireField(input.Operation, "skill, tagged and points", allGiven); err != nil {
		return nil, err
	}
	var cost int64 = rules.SkillCost.Normal
	if *input.Tagged {
		cost = rules.SkillCost.Tag
	}
	if input.Group != nil {
		group, err := ruleset.SkillGroups.Require("skill group", *input.Group)
		if err != nil {
			return nil, err
		}
		if !group.IsTracked {
			return nil, fmt.Errorf("skill group %q is not tracked", group.Key)
		}
		var members int64 = int64(len(group.SkillKeys()))
		var step int64 = rules.SkillGroupCost.MembersPerStep
		cost *= (members + step - 1) / step
	}
	var ranks int64 = min(*input.Points/cost, max(rules.SkillCap-*input.Skill, 0))
	return spendResult{Ranks: ranks, Spent: ranks * cost, Left: *input.Points - ranks*cost}, nil
}

func runPointBuy(ruleset *data.Ruleset, input Input) (any, error) {
	if err := requireField(input.Operation, "actor", input.Actor != nil); err != nil {
		return nil, err
	}
	return pointBuy(&ruleset.Progression, input.Actor.Attributes)
}

func runReadSkill(ruleset *data.Ruleset, input Input) (any, error) {
	if err := requireField(input.Operation, "actor and read", input.Actor != nil && input.Read != nil); err != nil {
		return nil, err
	}
	return readSkill(ruleset, input.Actor, *input.Read, input.Groups)
}

func runTakePerk(ruleset *data.Ruleset, input Input) (any, error) {
	if err := requireField(input.Operation, "actor and perk", input.Actor != nil && input.Perk != nil); err != nil {
		return nil, err
	}
	return takePerk(ruleset, input.Actor, input.Perks, *input.Perk)
}

func runOptions(ruleset *data.Ruleset, input Input) (any, error) {
	return perkOptions(ruleset, input)
}

func runListPerks(ruleset *data.Ruleset, input Input) (any, error) {
	return listPerks(ruleset, input.Perks)
}

// pointBuy checks a creation point-buy against the creation block (docs/core/progression.md,
// rule 7): the attributes as assigned, before race and creation perks. Each attribute must be
// given and lie from attribute_min to attribute_max, in ability order; then the points spent, each
// attribute minus attribute_start (an attribute under the start frees points), may not pass
// attribute_points. Fewer points are a draft, not an error.
func pointBuy(rules *data.Progression, attributes actor.Attributes) (spendResult, error) {
	var start, lowest, points, highest int64 = rules.Creation.AttributeStart, rules.Creation.AttributeMinimum, rules.Creation.AttributePoints, rules.Creation.AttributeMaximum
	var spent int64 = 0
	for ability := actor.Ability(0); ability < actor.AbilityCount; ability++ {
		if !attributes.Has(ability) {
			return spendResult{}, fmt.Errorf("attribute %s is missing", ability)
		}
		var value int64 = attributes.Get(ability)
		if value < lowest {
			return spendResult{}, fmt.Errorf("attribute %s is %d, under the point-buy min of %d", ability, value, lowest)
		}
		if value > highest {
			return spendResult{}, fmt.Errorf("attribute %s is %d, over the point-buy max of %d", ability, value, highest)
		}
		spent += value - start
	}
	if spent > points {
		return spendResult{}, fmt.Errorf("%d points spent, more than the %d to distribute", spent, points)
	}
	return spendResult{Spent: spent, Left: points - spent}, nil
}

// readSkill reads one skill off a sheet (docs/core/progression.md#two-sheets-one-rule-set). A
// full sheet reads the written value, else the skill's start; a grouped sheet reads the start
// plus the member's group ranks, or the start alone for an untracked group.
func readSkill(ruleset *data.Ruleset, sheet *actor.Actor, key string, groups map[string]int64) (readResult, error) {
	skill, err := ruleset.Skills.Require("skill", key)
	if err != nil {
		return readResult{}, err
	}
	start, err := ruleset.Progression.SkillStart.Evaluate(&sheet.Attributes, formula.Variable{Name: "attribute", Value: sheet.Attributes.Get(skill.Ability)})
	if err != nil {
		return readResult{}, err
	}
	if groups == nil {
		if written, ok := sheet.Skills[key]; ok {
			return readResult{Value: written, ReadFrom: "sheet"}, nil
		}
		return readResult{Value: start, ReadFrom: "start"}, nil
	}
	group, ok := ruleset.GroupOfSkill[key]
	if !ok {
		return readResult{}, &data.NotDefinedError{Kind: "skill group of skill", Key: key}
	}
	if !group.IsTracked {
		return readResult{Value: start, ReadFrom: "start"}, nil
	}
	return readResult{Value: start + groups[group.Key], ReadFrom: "group"}, nil
}

func refKey(ref string) string { return ref[strings.LastIndex(ref, "/")+1:] }

// Unmet is one prerequisite a perk does not meet.
type Unmet = unmet

// TakePerk checks one perk against a sheet as a level-up does: whether it is taken, and each
// prerequisite it does not meet. Creation checks its starting perks with it (BE_S25_03).
func TakePerk(ruleset *data.Ruleset, sheet *actor.Actor, held map[string]int64, key string) (bool, []Unmet, error) {
	result, err := takePerk(ruleset, sheet, held, key)
	return result.Taken, result.Unmet, err
}

// takePerk checks one perk against a sheet (docs/core/progression.md, rule 5): its rank, level,
// attributes, skills, and perks, in that order. It takes the next rank only when none fails.
func takePerk(ruleset *data.Ruleset, sheet *actor.Actor, held map[string]int64, key string) (perkResult, error) {
	feature, exists := ruleset.Features.Get(key)
	if !exists {
		return perkResult{}, &data.NotDefinedError{Kind: "perk", Key: key}
	}
	if feature.Type != featurePerk {
		return perkResult{}, fmt.Errorf("feature %q is not a perk", key)
	}
	var ranks int64 = feature.Ranks
	if ranks == 0 {
		ranks = 1
	}
	var rank int64 = held[key]
	var failed []unmet = []unmet{}
	if rank >= ranks {
		failed = append(failed, unmet{Needs: NeedsRank, Maximum: &ranks, Has: &rank})
	}
	var need *data.Prerequisite = &feature.Prerequisite
	var level int64 = 1
	if sheet.Level != nil {
		level = *sheet.Level
	}
	// A tiered perk's next tier has its own gate (rank_levels, GD_S05_03).
	var gate int64 = need.Level
	if rank < int64(len(feature.RankLevels)) {
		gate = feature.RankLevels[rank]
	}
	if gate > level {
		failed = append(failed, unmet{Needs: NeedsLevel, Minimum: &gate, Has: &level})
	}
	var abilities []string = make([]string, 0, len(need.Abilities))
	for ability := range need.Abilities {
		abilities = append(abilities, ability)
	}
	sort.Strings(abilities)
	for _, ability := range abilities {
		var minimum int64 = need.Abilities[ability]
		parsed, known := actor.ByKey(ability)
		if !known {
			return perkResult{}, &data.NotDefinedError{Kind: "attribute", Key: ability}
		}
		var has int64 = sheet.Attributes.Get(parsed)
		if has < minimum {
			failed = append(failed, unmet{Needs: NeedsAttribute, Key: ability, Minimum: &minimum, Has: &has})
		}
	}
	for index := range need.Skills {
		var requirement *data.SkillRequirement = &need.Skills[index]
		var keys []string = make([]string, len(requirement.Skills))
		var best int64 = 0
		for position, ref := range requirement.Skills {
			keys[position] = refKey(ref)
			read, err := readSkill(ruleset, sheet, keys[position], nil)
			if err != nil {
				return perkResult{}, err
			}
			best = max(best, read.Value)
		}
		if best < requirement.Minimum {
			var minimum, has int64 = requirement.Minimum, best
			failed = append(failed, unmet{Needs: NeedsSkill, Keys: keys, Minimum: &minimum, Has: &has})
		}
	}
	for _, requirement := range need.Perks {
		var has int64 = held[refKey(requirement.Perk)]
		if has < requirement.Rank {
			var entry unmet = unmet{Needs: NeedsPerk, Key: refKey(requirement.Perk)}
			if requirement.Rank > 1 {
				var minimum int64 = requirement.Rank
				entry.Minimum, entry.Has = &minimum, &has
			}
			failed = append(failed, entry)
		}
	}
	// The held weapon, by skill and properties (GD_S17_07): no weapon in hand fails the entry.
	if need.Weapon != nil {
		refused, err := weaponUnmet(ruleset, sheet.Weapon, need.Weapon)
		if err != nil {
			return perkResult{}, err
		}
		if refused != nil {
			failed = append(failed, *refused)
		}
	}
	// A held perk that excludes this one, or that this one excludes, blocks it: the trip line
	// blocks the disarm line (docs/core/progression.md#excluded-perks, GD_S05_04).
	var others []string = make([]string, 0, len(held))
	for other, has := range held {
		if row, known := ruleset.Features.Get(other); known && has > 0 && data.Exclude(feature, row) {
			others = append(others, other)
		}
	}
	sort.Strings(others)
	for _, other := range others {
		failed = append(failed, unmet{Needs: NeedsNotExcluded, Key: other})
	}
	// A template-only perk is granted by a character template, never taken at a level up
	// (docs/core/progression.md, TEMPLATE_ONLY_FLAG in kernel_reference.py).
	if feature.TemplateOnly {
		failed = append(failed, unmet{Needs: NeedsTemplate})
	}
	if len(failed) > 0 {
		return perkResult{Perk: key, Rank: rank, Unmet: failed}, nil
	}
	return perkResult{Taken: true, Perk: key, Rank: rank + 1, Unmet: failed}, nil
}

// weaponUnmet is the entry a held-weapon requirement fails with, nil when it is met. A family
// (GD_S17_14) is read as the skill and properties of its row and named in the entry by its key.
func weaponUnmet(ruleset *data.Ruleset, held *actor.Weapon, need *data.WeaponRequirement) (*unmet, error) {
	if need.Family == "" {
		if holds(held, need) {
			return nil, nil
		}
		return &unmet{Needs: NeedsWeapon, Skill: refKey(need.Skill), Allow: need.Allow, Deny: need.Deny}, nil
	}
	family, err := ruleset.WeaponFamilies.Require("weapon family", need.Family)
	if err != nil {
		return nil, err
	}
	if holds(held, &data.WeaponRequirement{Skill: family.Skill, Allow: family.Allow, Deny: family.Deny}) {
		return nil, nil
	}
	return &unmet{Needs: NeedsWeapon, Family: refKey(need.Family)}, nil
}

// holds reports whether the weapon in hand meets a weapon requirement: its skill, every property
// the requirement lists, and none that it forbids. No weapon in hand meets none.
func holds(held *actor.Weapon, need *data.WeaponRequirement) bool {
	if held == nil || held.Skill != need.Skill {
		return false
	}
	var carried map[string]bool = make(map[string]bool, len(held.Properties))
	for _, property := range held.Properties {
		carried[property] = true
	}
	for _, property := range need.Allow {
		if !carried[property] {
			return false
		}
	}
	for _, property := range need.Deny {
		if carried[property] {
			return false
		}
	}
	return true
}

// The options and list_perks operations, and the feature type of a perk.
const (
	operationOptions   = "options"
	operationListPerks = "list_perks"
	featurePerk        = "perk"
	kindFeature        = "feature"
)

// optionsResult is what a character can take at a level up (docs/core/progression.md#what-is-open):
// the unspent skill points and tag skills given, and each perk as takePerk words it.
type optionsResult struct {
	SkillPoints int64        `json:"skill_points"`
	TagSkills   []string     `json:"tag_skills"`
	Options     []perkResult `json:"options"`
}

// perkOptions checks the keys given, else every perk in data order, against the sheet. A creation
// draft is the same call at level 1. It answers as kernel_reference.perk_options does.
func perkOptions(ruleset *data.Ruleset, input Input) (optionsResult, error) {
	if err := requireField(input.Operation, "actor", input.Actor != nil); err != nil {
		return optionsResult{}, err
	}
	var keys []string = input.Keys
	if keys == nil {
		for _, feature := range ruleset.Features.Rows() {
			if feature.Type == featurePerk {
				keys = append(keys, feature.Key)
			}
		}
	}
	var result optionsResult = optionsResult{TagSkills: []string{}, Options: make([]perkResult, 0, len(keys))}
	if input.Points != nil {
		result.SkillPoints = *input.Points
	}
	if input.Tags != nil {
		result.TagSkills = input.Tags
	}
	for _, key := range keys {
		checked, err := takePerk(ruleset, input.Actor, input.Perks, key)
		if err != nil {
			return optionsResult{}, err
		}
		result.Options = append(result.Options, checked)
	}
	return result, nil
}

// experienceFor is the `xp` operation: the experience to reach a level, and the step from the one before.
func experienceFor(input Input, rules *data.Progression) (any, error) {
	if err := requireField(input.Operation, "level", input.Level != nil); err != nil {
		return nil, err
	}
	total, err := rules.ExperienceToReach.Evaluate(nil, formula.Variable{Name: "level", Value: *input.Level})
	if err != nil {
		return nil, err
	}
	var result experienceResult = experienceResult{Total: total}
	if *input.Level > rules.StartLevel {
		previousTotal, err := rules.ExperienceToReach.Evaluate(nil, formula.Variable{Name: "level", Value: *input.Level - 1})
		if err != nil {
			return nil, err
		}
		var step int64 = total - previousTotal
		result.Step = &step
	}
	return result, nil
}

// perkItem is one of a character's perks, as `list_perks` lists it: its ref, label, type, rank,
// and the modifiers it emits at that rank (data.Feature.EmitAt).
type perkItem struct {
	Perk      string           `json:"perk"`
	Label     string           `json:"label"`
	Type      string           `json:"type"`
	Rank      int64            `json:"rank"`
	Modifiers []map[string]any `json:"modifiers"`
}

// listPerksResult is the `list_perks` operation's answer.
type listPerksResult struct {
	Perks []perkItem `json:"perks"`
}

// listPerks lists a character's perks (perks, creation perks, race traits), key to rank, in key
// order, each with what it emits at its rank (docs/core/progression.md#a-characters-perks).
// A key that is not a feature is a NotDefinedError of kind feature. No perks is an empty list.
// It answers as kernel_reference.list_perks does.
func listPerks(ruleset *data.Ruleset, perks map[string]int64) (listPerksResult, error) {
	var keys []string = make([]string, 0, len(perks))
	for key := range perks {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var result listPerksResult = listPerksResult{Perks: make([]perkItem, 0, len(keys))}
	for _, key := range keys {
		item, err := perkItemAt(ruleset, key, perks[key])
		if err != nil {
			return listPerksResult{}, err
		}
		result.Perks = append(result.Perks, item)
	}
	return result, nil
}

// perkItemAt is one of a character's perks by key and rank: its ref, label, type, and what it emits
// at that rank.
func perkItemAt(ruleset *data.Ruleset, key string, rank int64) (perkItem, error) {
	feature, exists := ruleset.Features.Get(key)
	if !exists {
		return perkItem{}, &data.NotDefinedError{Kind: kindFeature, Key: key}
	}
	return perkItem{
		Perk:      "core:feature/" + feature.Key,
		Label:     feature.Label,
		Type:      feature.Type,
		Rank:      rank,
		Modifiers: feature.EmitAt(rank),
	}, nil
}
