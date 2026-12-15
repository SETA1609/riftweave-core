// Package creation is the `creation` command (BE_S07_08, docs/backend/creation.md): the
// creation rules an app draws its form from, a check of a draft step by step, and the stored
// actor a complete draft becomes. The numbers are progression's `creation` block and
// `tag_skills` (GD_S07_07); race traits and creation perks that add to `tag_skills`,
// `creation_perks`, or `starting_perks` raise those limits. It holds no number of its own. The
// order of the steps is the flow (BE_S25_03): rules returns it, and a check says which steps are
// done and which is next.
package creation

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
	"github.com/SETA1609/riftweave-core/backend/internal/progression"
	"github.com/SETA1609/riftweave-core/backend/internal/stored"
)

// Step is one step of the flow (docs/backend/creation.md#the-flow); a check lists its problems
// in the flow's order.
type Step string

const (
	StepName          Step = "name"
	StepSex           Step = "sex"
	StepRace          Step = "race"
	StepBackground    Step = "background"
	StepCreationPerks Step = "creation_perks"
	StepAttributes    Step = "attributes"
	StepTagSkills     Step = "tag_skills"
	StepPerks         Step = "perks"
	StepReview        Step = "review"
)

// Group is the steps a page shows together on a wide screen.
type Group string

const (
	GroupWho       Group = "who"
	GroupOrigin    Group = "origin"
	GroupAbilities Group = "abilities"
	GroupPerks     Group = "perks"
	GroupReview    Group = "review"
)

// Status is how far a step of a draft is.
type Status string

const (
	StatusTodo     Status = "todo"
	StatusProblems Status = "problems"
	StatusDone     Status = "done"
)

// The draft fields a step sets, by their JSON names.
const (
	fieldName          = "name"
	fieldSex           = "sex"
	fieldRace          = "race"
	fieldBackground    = "background"
	fieldCreationPerks = "creation_perks"
	fieldPoints        = "points"
	fieldTagSkills     = "tag_skills"
	fieldPerks         = "perks"
)

// FlowStep is one step of the flow: its key, its group, and the draft fields it sets.
type FlowStep struct {
	Step   Step     `json:"step"`
	Group  Group    `json:"group"`
	Fields []string `json:"fields"`
}

// flow is the order of creation: each step after the steps its choices depend on.
var flow = []FlowStep{
	{StepName, GroupWho, []string{fieldName}},
	{StepSex, GroupWho, []string{fieldSex}},
	{StepRace, GroupOrigin, []string{fieldRace}},
	{StepBackground, GroupOrigin, []string{fieldBackground}},
	{StepCreationPerks, GroupAbilities, []string{fieldCreationPerks}},
	{StepAttributes, GroupAbilities, []string{fieldPoints}},
	{StepTagSkills, GroupAbilities, []string{fieldTagSkills}},
	{StepPerks, GroupPerks, []string{fieldPerks}},
	{StepReview, GroupReview, []string{}},
}

// stepIndex is a step's place in the flow.
func stepIndex(step Step) int {
	return slices.IndexFunc(flow, func(row FlowStep) bool { return row.Step == step })
}

// targetStartingPerks is the modifier target that raises the starting perks (GD_S25_02).
const targetStartingPerks = "starting_perks"

// Operation is what the command does with the input.
type Operation string

const (
	OperationRules  Operation = "rules"
	OperationCheck  Operation = "check"
	OperationFinish Operation = "finish"
)

// The ref categories and lineage roles creation reads (core:<category>/<key>).
const (
	CategoryRace       = "race"
	CategoryBackground = "background"
	CategoryFeature    = "feature"
	CategorySkill      = "skill"
	roleTemplate       = "template"
	roleSubrace        = "subrace"
	typeCreation       = "creation" // a feature's type: chosen at creation
	typePerk           = "perk"     // a feature's type: a normal perk, taken at level-up or as a starting perk
)

// Draft is a character being made: any steps, in any order. Points are spent per attribute,
// negative when one is lowered under the start.
type Draft struct {
	Name          *string          `json:"name,omitempty"`
	Sex           *string          `json:"sex,omitempty"`
	Race          *string          `json:"race,omitempty"`
	Points        map[string]int64 `json:"points,omitempty"`
	Background    *string          `json:"background,omitempty"`
	CreationPerks []string         `json:"creation_perks,omitempty"`
	TagSkills     []string         `json:"tag_skills,omitempty"`
	Perks         []string         `json:"perks,omitempty"`
}

// has says whether the draft holds a field, by its JSON name. A list given empty counts: a step
// left with nothing chosen is still visited.
func (draft *Draft) has(field string) bool {
	switch field {
	case fieldName:
		return draft.Name != nil
	case fieldSex:
		return draft.Sex != nil
	case fieldRace:
		return draft.Race != nil
	case fieldBackground:
		return draft.Background != nil
	case fieldCreationPerks:
		return draft.CreationPerks != nil
	case fieldPoints:
		return draft.Points != nil
	case fieldTagSkills:
		return draft.TagSkills != nil
	case fieldPerks:
		return draft.Perks != nil
	}
	return false
}

// Input is the `creation` command's input.
type Input struct {
	Operation Operation `json:"operation"`
	Draft     *Draft    `json:"draft,omitempty"`
}

// Problem is one thing a step still needs or gets wrong.
type Problem struct {
	Step    Step   `json:"step"`
	Message string `json:"message"`
}

// StepStatus is one flow step of a checked draft: its status and its problems' messages.
type StepStatus struct {
	Step     Step     `json:"step"`
	Status   Status   `json:"status"`
	Messages []string `json:"messages"`
}

// Check is what a check of a draft returns: whether it is complete, its problems in flow order,
// each step's status, the next step, the points left, and the sheet it gives (attributes after
// race and perks, starting skills, derived stats).
type Check struct {
	Complete   bool             `json:"complete"`
	Problems   []Problem        `json:"problems"`
	Steps      []StepStatus     `json:"steps"`
	Next       *Step            `json:"next"`
	PointsLeft int64            `json:"points_left"`
	Attributes map[string]int64 `json:"attributes"`
	Skills     map[string]int64 `json:"skills"`
	Derived    map[string]int64 `json:"derived"`
}

// Actor is the stored actor a finish returns, with its empty lists written out.
type Actor struct {
	Sex          string                  `json:"sex"`
	Race         string                  `json:"race"`
	Background   string                  `json:"background"`
	Attributes   map[string]int64        `json:"attributes"`
	Level        int64                   `json:"level"`
	XP           int64                   `json:"xp"`
	Skills       map[string]int64        `json:"skills"`
	Tags         []string                `json:"tags"`
	Growth       stored.Pools            `json:"growth"`
	Resources    stored.Resources        `json:"resources"`
	Conditions   []stored.Condition      `json:"conditions"`
	Modifiers    []stored.ActiveModifier `json:"modifiers"`
	Flags        []string                `json:"flags"`
	Perks        map[string]int64        `json:"perks"`
	Spells       []string                `json:"spells"`
	KnownEffects []string                `json:"known_effects"`
	Inventory    []stored.ItemInstance   `json:"inventory"`
	Equipped     map[string]int64        `json:"equipped"`
}

// Finished is a finish's result: the character's name and its stored actor.
type Finished struct {
	Name  string `json:"name"`
	Actor Actor  `json:"actor"`
}

// Run is the `creation` command.
func Run(ruleset *data.Ruleset, input Input) (any, error) {
	var draft Draft
	if input.Draft != nil {
		draft = *input.Draft
	}
	switch input.Operation {
	case OperationRules:
		return rules(ruleset), nil
	case OperationCheck:
		checked, _, err := check(ruleset, draft)
		return checked, err
	case OperationFinish:
		return finish(ruleset, draft)
	}
	return nil, fmt.Errorf("creation operation %q is not defined", input.Operation)
}

func keyOf(ref, category string) (string, bool) {
	return strings.CutPrefix(ref, "core:"+category+"/")
}

// raceParts is a race's ability modifiers summed with its parent's, and its trait refs,
// the parent's first.
func raceParts(ruleset *data.Ruleset, race *data.Race) (map[string]int64, []string) {
	var rows []*data.Race = []*data.Race{race}
	if race.Lineage.Role == roleSubrace {
		parentKey, _ := keyOf(race.Lineage.ParentRace, CategoryRace)
		if parent, ok := ruleset.Races.Get(parentKey); ok {
			rows = []*data.Race{parent, race}
		}
	}
	var modifiers map[string]int64 = map[string]int64{}
	var traits []string = []string{}
	for _, row := range rows {
		for ability, value := range row.AbilityModifiers {
			modifiers[ability] += value
		}
		for _, trait := range row.Traits {
			traits = append(traits, trait.ID)
		}
	}
	return modifiers, traits
}

type raceRule struct {
	Race             string           `json:"race"`
	Label            string           `json:"label"`
	AbilityModifiers map[string]int64 `json:"ability_modifiers"`
	Traits           []string         `json:"traits"`
}

type backgroundRule struct {
	Background   string `json:"background"`
	Label        string `json:"label"`
	SkillBonuses []struct {
		Skill string `json:"skill"`
		Bonus int64  `json:"bonus"`
	} `json:"skill_bonuses"`
	SuggestedTagSkills []string `json:"suggested_tag_skills"`
}

type perkRule struct {
	Perk        string `json:"perk"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type sexRule struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type skillRule struct {
	Skill   string `json:"skill"`
	Label   string `json:"label"`
	Ability string `json:"ability"`
}

// Rules is what an app draws the creation form from.
type Rules struct {
	Creation struct {
		AttributeStart   int64     `json:"attribute_start"`
		AttributeMinimum int64     `json:"attribute_min"`
		AttributePoints  int64     `json:"attribute_points"`
		AttributeMaximum int64     `json:"attribute_max"`
		CreationPerksMax int64     `json:"creation_perks_max"`
		StartingPerks    int64     `json:"starting_perks"`
		Sexes            []sexRule `json:"sexes"`
		TagSkills        int64     `json:"tag_skills"`
	} `json:"creation"`
	Flow          []FlowStep       `json:"flow"`
	Abilities     []string         `json:"abilities"`
	Races         []raceRule       `json:"races"`
	Backgrounds   []backgroundRule `json:"backgrounds"`
	CreationPerks []perkRule       `json:"creation_perks"`
	Skills        []skillRule      `json:"skills"`
}

func rules(ruleset *data.Ruleset) Rules {
	var result Rules = Rules{Flow: flow, Abilities: []string{}, Races: []raceRule{}, Backgrounds: []backgroundRule{}, CreationPerks: []perkRule{}, Skills: []skillRule{}}
	var creation = ruleset.Progression.Creation
	result.Creation.AttributeStart, result.Creation.AttributeMinimum = creation.AttributeStart, creation.AttributeMinimum
	result.Creation.AttributePoints, result.Creation.AttributeMaximum = creation.AttributePoints, creation.AttributeMaximum
	result.Creation.CreationPerksMax, result.Creation.TagSkills = creation.CreationPerksMax, ruleset.Progression.TagSkills
	result.Creation.StartingPerks, result.Creation.Sexes = creation.StartingPerks, []sexRule{}
	for _, sex := range creation.Sexes {
		result.Creation.Sexes = append(result.Creation.Sexes, sexRule{Key: sex.Key, Label: sex.Label})
	}
	for index := actor.Ability(0); index < actor.AbilityCount; index++ {
		result.Abilities = append(result.Abilities, index.String())
	}
	for _, race := range ruleset.Races.Rows() {
		if race.Lineage.Role == roleTemplate {
			continue
		}
		modifiers, traits := raceParts(ruleset, &race)
		result.Races = append(result.Races, raceRule{Race: "core:" + CategoryRace + "/" + race.Key, Label: race.Label, AbilityModifiers: modifiers, Traits: traits})
	}
	for _, background := range ruleset.Backgrounds.Rows() {
		var row backgroundRule = backgroundRule{Background: "core:" + CategoryBackground + "/" + background.Key, Label: background.Label,
			SkillBonuses: background.SkillBonuses, SuggestedTagSkills: background.SuggestedTagSkills}
		if row.SkillBonuses == nil {
			row.SkillBonuses = []struct {
				Skill string `json:"skill"`
				Bonus int64  `json:"bonus"`
			}{}
		}
		if row.SuggestedTagSkills == nil {
			row.SuggestedTagSkills = []string{}
		}
		result.Backgrounds = append(result.Backgrounds, row)
	}
	for _, feature := range ruleset.Features.Rows() {
		if feature.Type == typeCreation {
			result.CreationPerks = append(result.CreationPerks, perkRule{Perk: "core:" + CategoryFeature + "/" + feature.Key, Label: feature.Label, Description: feature.Description})
		}
	}
	for _, skill := range ruleset.Skills.Rows() {
		result.Skills = append(result.Skills, skillRule{Skill: "core:" + CategorySkill + "/" + skill.Key, Label: skill.Label, Ability: skill.AssociatedAbility})
	}
	return result
}

// emitted is a feature's modifiers at rank 1, as the kernel's modifier type.
func emitted(feature *data.Feature) ([]modifier.Modifier, error) {
	encoded, err := json.Marshal(feature.EmitAt(1))
	if err != nil {
		return nil, err
	}
	var modifiers []modifier.Modifier
	err = json.Unmarshal(encoded, &modifiers)
	return modifiers, err
}

// chosen is the keys of a list of refs; each unknown or repeated ref is a problem.
func chosen(refs []string, category, kind string, step Step, known func(string) bool, problems *[]Problem) []string {
	var keys []string = []string{}
	for _, ref := range refs {
		key, ok := keyOf(ref, category)
		switch {
		case !ok || !known(key):
			*problems = append(*problems, Problem{step, fmt.Sprintf("%s %q is not defined", kind, ref)})
		case slices.Contains(keys, key):
			*problems = append(*problems, Problem{step, fmt.Sprintf("%s %q is chosen twice", kind, ref)})
		default:
			keys = append(keys, key)
		}
	}
	return keys
}

// what finish stores beside the check: the attributes before perks, the held features, the tags.
type storedParts struct {
	attributes map[string]int64
	held       []string
	tags       []string
}

// UnmetText is how one unmet prerequisite of a perk reads in a message (creation, build).
func UnmetText(item progression.Unmet) string {
	switch item.Needs {
	case progression.NeedsRank:
		return fmt.Sprintf("at most rank %d", *item.Maximum)
	case progression.NeedsLevel:
		return fmt.Sprintf("level %d (has %d)", *item.Minimum, *item.Has)
	case progression.NeedsAttribute:
		return fmt.Sprintf("%s %d (has %d)", item.Key, *item.Minimum, *item.Has)
	case progression.NeedsSkill:
		return fmt.Sprintf("%s %d (has %d)", strings.Join(item.Keys, " or "), *item.Minimum, *item.Has)
	case progression.NeedsPerk:
		if item.Minimum != nil {
			return fmt.Sprintf("perk %s rank %d (has %d)", item.Key, *item.Minimum, *item.Has)
		}
		return "perk " + item.Key
	case progression.NeedsNotExcluded:
		return "excluded by " + item.Key
	}
	return string(item.Needs)
}

// statuses is each flow step's status: todo while the draft has none of its fields, problems
// when it has one and a problem, done otherwise; a step with nothing to choose is done without
// its field, and review is done once every step before it is.
func statuses(draft *Draft, problems []Problem, mostStarting int64) ([]StepStatus, *Step) {
	var nothingToChoose Step
	if mostStarting == 0 {
		nothingToChoose = StepPerks
	}
	var rows []StepStatus = make([]StepStatus, 0, len(flow))
	var next *Step
	for _, row := range flow {
		var messages []string = []string{}
		for _, problem := range problems {
			if problem.Step == row.Step {
				messages = append(messages, problem.Message)
			}
		}
		var status Status = StatusDone
		switch {
		case row.Step == StepReview:
			if next != nil {
				status = StatusTodo
			}
		case row.Step != nothingToChoose && !slices.ContainsFunc(row.Fields, draft.has):
			status = StatusTodo
		case len(messages) > 0:
			status = StatusProblems
		}
		if status != StatusDone && next == nil {
			var step Step = row.Step
			next = &step
		}
		rows = append(rows, StepStatus{Step: row.Step, Status: status, Messages: messages})
	}
	return rows, next
}

// targetValue is the value of one target over a list of modifiers under the origin policies.
func targetValue(policies modifier.OriginPolicies, base int64, modifiers []modifier.Modifier, target string) (int64, error) {
	var apply *modifier.Applier = modifier.On(modifiers, policies)
	result := apply.To(target, base)
	if err := apply.Err(); err != nil {
		return 0, err
	}
	return result, nil
}

// creationState is what the steps of one check share: the draft, the problems so far, and what
// each step finds, which the steps after it read (BE_S24_08).
type creationState struct {
	ruleset          *data.Ruleset
	draft            Draft
	problems         []Problem
	raceModifiers    map[string]int64
	traits           []string
	base             map[string]int64
	inRange          bool
	left             int64
	background       *data.Background
	perks            []string
	held             []string
	modifiers        []modifier.Modifier
	traitModifiers   []modifier.Modifier
	tags             []string
	storedAttributes map[string]int64
	attributes       map[string]int64
	sheet            actor.Attributes
	rawSheet         actor.Attributes
	skills           map[string]int64
	level            int64
	mostStarting     int64
	perkSheet        actor.Actor
	met              []string
	rows             []StepStatus
	next             *Step
	stats            map[string]int64
}

// value is the value of one target over a list of modifiers under the ruleset's origin policies.
func (st *creationState) value(base int64, modifiers []modifier.Modifier, target string) (int64, error) {
	return targetValue(st.ruleset.Origins, base, modifiers, target)
}

// check walks creationRules in order, the first error ends the check, and returns what the steps
// found: whether the draft is complete, its problems in flow order, and the sheet it gives.
func check(ruleset *data.Ruleset, draft Draft) (Check, storedParts, error) {
	st := &creationState{
		ruleset: ruleset, draft: draft, problems: []Problem{}, inRange: true,
		raceModifiers: map[string]int64{}, traits: []string{},
	}
	for _, rule := range creationRules {
		if err := rule(st); err != nil {
			return Check{}, storedParts{}, err
		}
	}
	if st.held == nil {
		st.held = []string{}
	}
	return Check{Complete: len(st.problems) == 0, Problems: st.problems, Steps: st.rows, Next: st.next, PointsLeft: st.left, Attributes: st.attributes, Skills: st.skills, Derived: st.stats},
		storedParts{attributes: st.storedAttributes, held: st.held, tags: st.tags}, nil
}

func finish(ruleset *data.Ruleset, draft Draft) (Finished, error) {
	checked, parts, err := check(ruleset, draft)
	if err != nil {
		return Finished{}, err
	}
	if !checked.Complete {
		var messages []string
		for _, problem := range checked.Problems {
			messages = append(messages, problem.Message)
		}
		return Finished{}, fmt.Errorf("the draft is not complete: %s", strings.Join(messages, "; "))
	}
	var perks map[string]int64 = map[string]int64{}
	for _, key := range parts.held {
		perks[key] = 1
	}
	var stats map[string]int64 = checked.Derived
	return Finished{Name: strings.TrimSpace(*draft.Name), Actor: Actor{
		Sex:        *draft.Sex,
		Race:       *draft.Race,
		Background: *draft.Background,
		Attributes: parts.attributes, Level: ruleset.Progression.StartLevel, XP: 0, Skills: checked.Skills, Tags: parts.tags,
		Resources:  stored.Resources{HitPoints: stats["hp"], ManaPoints: stats["mp"], Stamina: stats["sp"], ActionPoints: stats["ap"]},
		Conditions: []stored.Condition{}, Modifiers: []stored.ActiveModifier{}, Flags: []string{}, Perks: perks,
		Spells: []string{}, KnownEffects: []string{}, Inventory: []stored.ItemInstance{}, Equipped: map[string]int64{},
	}}, nil
}
