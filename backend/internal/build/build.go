// Package build is the `build` command (BE_S07_05, docs/backend/builds.md): the suggested builds
// of the `builds` collection (core and every enabled module) and builds from files, each checked as
// the core ones are, and a character made from one at a level. Level 1 is a creation draft of the
// build (the creation command); each level above replays a level-up through the progression rules,
// spending the pool along the build's skill priorities and taking its perk for that level, and
// stops at the first level it cannot reach. It holds no number of its own.
package build

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/creation"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/derived"
	"github.com/SETA1609/riftweave-core/backend/internal/formula"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
	"github.com/SETA1609/riftweave-core/backend/internal/progression"
	"github.com/SETA1609/riftweave-core/backend/internal/stored"
)

// Operation is what the command does.
type Operation string

const (
	OperationList  Operation = "list"
	OperationApply Operation = "apply"
)

// Where a listed build comes from; a module's build names the module's manifest id instead.
const (
	FromCore   = "core"
	FromCustom = "custom"
)

// The paths of a build (ruleset/schemas/build.schema.json); each is written up in one page.
const (
	PathMelee  = "melee"
	PathMagic  = "magic"
	PathRanged = "ranged"
	PathHybrid = "hybrid"
)

// What the command reads: the builds file and its wrapper, the pages, and the modifier targets on
// a level's skill-point pool.
const (
	buildsFile                = "builds/core.json"
	buildsWrapper             = "builds"
	manifestFile              = "manifest.json"
	pageDirectory             = "docs/modules/builds/"
	targetSkillPointPool      = "skill_point_pool"
	targetStartingSkillPoints = "starting_skill_points"
	operationLevelUp          = "level_up"
	variableLevel             = "level"
)

// The page of each path, and the growth pools a replay adds the rolls to.
const (
	pageMelee          = "melee.md"
	pageMagic          = "magic.md"
	pageRanged         = "ranged.md"
	pageHybrid         = "hybrids.md"
	poolHitPoints      = "hp"
	poolManaPoints     = "mp"
	poolStamina        = "sp"
	messageNoPerk      = "the build names no perk"
	messageOneBuild    = "build apply takes build or one custom build"
	messageHasProblems = "the build has problems: "
)

// Weapon is the weapon a build plays with: a skill ref and the properties it carries (GD_S17_07).
type Weapon struct {
	Skill   string   `json:"skill"`
	Carries []string `json:"carries"`
}

// Priority is one entry of skill_priorities: raise the skill (a ref) to `to`.
type Priority struct {
	Skill string `json:"skill"`
	To    int64  `json:"to"`
}

// Plan is one build row as ruleset/schemas/build.schema.json defines it, and the data of a build
// file. It encodes back to the row it was read from.
type Plan struct {
	Key                string            `json:"key"`
	Label              string            `json:"label"`
	Description        string            `json:"description"`
	Path               string            `json:"path"`
	SubPath            string            `json:"sub_path"`
	Attributes         map[string]int64  `json:"attributes"`
	CreationPerks      []string          `json:"creation_perks"`
	Weapon             *Weapon           `json:"weapon,omitempty"`
	Background         string            `json:"background,omitempty"`
	Race               string            `json:"race,omitempty"` // the race the build was made for (GD_S04_05), a core:race ref
	SuggestedTagSkills []string          `json:"suggested_tag_skills"`
	SkillPriorities    []Priority        `json:"skill_priorities"`
	Spells             []string          `json:"spells,omitempty"`
	PerksByLevel       map[string]string `json:"perks_by_level"`
	Source             json.RawMessage   `json:"source,omitempty"` // a sourceRef, kept as written
}

// Rolls are the rolls of one level: the luck roll of its pool and the growth rolls of HP, MP, and
// stamina (docs/core/progression.md). A field left out rolls 0.
type Rolls struct {
	Luck      int64 `json:"luck_roll"`
	HitPoints int64 `json:"hp_roll"`
	Mana      int64 `json:"mp_roll"`
	Stamina   int64 `json:"sp_roll"`
}

// Input is the `build` command's input.
type Input struct {
	Operation Operation `json:"operation"`
	// Path and SubPath filter list.
	Path    *string `json:"path"`
	SubPath *string `json:"sub_path"`
	// Custom are builds from files: listed after the data's, or, with apply, the one applied.
	Custom []Plan `json:"custom"`
	// Build is the key of a data build to apply; Level the level to reach (start_level when nil).
	Build *string `json:"build"`
	Level *int64  `json:"level"`
	// Draft is the player's choices: name, sex, race, background, starting perks, and tag skills
	// added after the build's. The build's points and creation perks replace the draft's.
	Draft *creation.Draft `json:"draft"`
	// Rolls are each level's rolls, the first for level 1; a missing entry rolls 0.
	Rolls []Rolls `json:"rolls"`
}

// Problem is one thing that keeps a build from a level: the level, and why.
type Problem struct {
	Level   int64  `json:"level"`
	Message string `json:"message"`
}

// Row is a build and where it comes from: core, a module's id, or custom.
type Row struct {
	Plan Plan
	From string
}

// Listed is one build of a list: the row, where it comes from, a core build's page, and its problems.
type Listed struct {
	Build    Plan      `json:"build"`
	From     string    `json:"from"`
	Page     string    `json:"page,omitempty"`
	Problems []Problem `json:"problems"`
}

// List is what list returns.
type List struct {
	Builds []Listed `json:"builds"`
}

// Actor is the stored actor apply makes: creation's, with the key of the build it came from.
type Actor struct {
	creation.Actor
	BuildKey string `json:"build_key"`
}

// Applied is what apply returns: the name, the actor at the level reached, the points the
// priorities left, and, when a level could not be reached, that level and why (nil otherwise).
type Applied struct {
	Name          string   `json:"name"`
	Actor         Actor    `json:"actor"`
	UnspentPoints int64    `json:"unspent_points"`
	Stopped       *Problem `json:"stopped"`
}

// Run is the `build` command.
func Run(ruleset *data.Ruleset, input Input) (any, error) {
	switch input.Operation {
	case OperationList:
		return list(ruleset, input)
	case OperationApply:
		return apply(ruleset, input)
	}
	return nil, &data.NotDefinedError{Kind: "build operation", Key: string(input.Operation)}
}

// list is the builds that match the filter, each with its page (core only) and its problems.
func list(ruleset *data.Ruleset, input Input) (List, error) {
	rows, err := Rows(ruleset)
	if err != nil {
		return List{}, err
	}
	for _, plan := range input.Custom {
		rows = append(rows, Row{Plan: plan, From: FromCustom})
	}
	listed := make([]Listed, 0, len(rows))
	for _, row := range rows {
		if !matches(&row.Plan, input) {
			continue
		}
		problems, err := Check(ruleset, &row.Plan)
		if err != nil {
			return List{}, err
		}
		entry := Listed{Build: row.Plan, From: row.From, Problems: problems}
		if row.From == FromCore {
			entry.Page = Page(&row.Plan)
		}
		listed = append(listed, entry)
	}
	return List{Builds: listed}, nil
}

// matches reports whether a build passes the path and sub_path filters, each only when given.
func matches(plan *Plan, input Input) bool {
	return (input.Path == nil || plan.Path == *input.Path) &&
		(input.SubPath == nil || plan.SubPath == *input.SubPath)
}

// Rows is every build in the data: builds/core.json in file order, then each module's, in the
// order the modules were loaded and the files their manifests list.
func Rows(ruleset *data.Ruleset) ([]Row, error) {
	plans, err := readBuilds(ruleset.Files, buildsFile)
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(plans))
	for _, plan := range plans {
		rows = append(rows, Row{Plan: plan, From: FromCore})
	}
	for _, module := range ruleset.ModuleFiles {
		moduleRows, err := rowsOfModule(module)
		if err != nil {
			return nil, err
		}
		rows = append(rows, moduleRows...)
	}
	return rows, nil
}

// rowsOfModule is the builds of the data files a module's manifest lists, from the manifest's id.
func rowsOfModule(module fs.FS) ([]Row, error) {
	var manifest struct {
		Identifier string   `json:"id"`
		Data       []string `json:"data"`
	}
	if err := readJSON(module, manifestFile, &manifest); err != nil {
		return nil, err
	}
	var rows []Row
	for _, file := range manifest.Data {
		plans, err := readBuilds(module, file)
		if err != nil {
			return nil, err
		}
		for _, plan := range plans {
			rows = append(rows, Row{Plan: plan, From: manifest.Identifier})
		}
	}
	return rows, nil
}

// readBuilds is the rows of the builds wrapper of one file; a file without one has none.
func readBuilds(fileSystem fs.FS, file string) ([]Plan, error) {
	var collections map[string]json.RawMessage
	if err := readJSON(fileSystem, file, &collections); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	wrapped, has := collections[buildsWrapper]
	if !has {
		return nil, nil
	}
	var plans []Plan
	if err := json.Unmarshal(wrapped, &plans); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return plans, nil
}

// readJSON decodes one file of a file system into target.
func readJSON(fileSystem fs.FS, file string, target any) error {
	content, err := fs.ReadFile(fileSystem, file)
	if err != nil {
		return err
	}
	return json.Unmarshal(content, target)
}

// Page is a build's page and the anchor of its label's heading, such as
// docs/modules/builds/melee.md#shield-bearer.
func Page(plan *Plan) string {
	return pageDirectory + pageFile(plan.Path) + "#" + anchor(plan.Label)
}

// pageFile is the page of a path.
func pageFile(path string) string {
	switch path {
	case PathMelee:
		return pageMelee
	case PathMagic:
		return pageMagic
	case PathRanged:
		return pageRanged
	case PathHybrid:
		return pageHybrid
	}
	return ""
}

// anchor is a label in lower case, keeping only letters, digits, spaces, '-' and '_', with each
// space made '-'.
func anchor(label string) string {
	var kept strings.Builder
	for _, character := range strings.ToLower(label) {
		switch {
		case character == ' ':
			kept.WriteRune('-')
		case unicode.IsLetter(character), unicode.IsDigit(character), character == '-', character == '_':
			kept.WriteRune(character)
		}
	}
	return kept.String()
}

// Check is a build's problems: the creation steps (creation_perks, attributes, tag_skills) a draft
// of it fails, all at level 1; else the first level a replay to max_level cannot reach, with no
// race, no background, and every roll 0. Empty for a legal build.
func Check(ruleset *data.Ruleset, plan *Plan) ([]Problem, error) {
	draft := draftOf(ruleset, plan, nil)
	answer, err := creation.Run(ruleset, creation.Input{Operation: creation.OperationCheck, Draft: &draft})
	if err != nil {
		return nil, err
	}
	checked := answer.(creation.Check)
	problems := []Problem{}
	for _, problem := range checked.Problems {
		if isCreationStep(problem.Step) {
			problems = append(problems, Problem{Level: 1, Message: problem.Message})
		}
	}
	if len(problems) > 0 {
		return problems, nil
	}
	stopped, err := replay(ruleset, plan, startSheet(ruleset, plan, checked, draft), ruleset.Progression.MaximumLevel, nil)
	if err != nil {
		return nil, err
	}
	if stopped != nil {
		problems = append(problems, *stopped)
	}
	return problems, nil
}

// isCreationStep is one of the creation steps a build's own draft answers for.
func isCreationStep(step creation.Step) bool {
	switch step {
	case creation.StepCreationPerks, creation.StepAttributes, creation.StepTagSkills:
		return true
	}
	return false
}

// apply is the apply operation: exactly one build, a data build by its key or the one custom row,
// made into a character by Apply.
func apply(ruleset *data.Ruleset, input Input) (Applied, error) {
	if (input.Build != nil) == (len(input.Custom) > 0) || len(input.Custom) > 1 {
		return Applied{}, errors.New(messageOneBuild)
	}
	plan, err := resolve(ruleset, input)
	if err != nil {
		return Applied{}, err
	}
	return Apply(ruleset, plan, input)
}

// resolve is the build an apply makes: a custom row, which must have no problems, or the data build
// of the input's key.
func resolve(ruleset *data.Ruleset, input Input) (*Plan, error) {
	if input.Build != nil {
		return dataBuild(ruleset, *input.Build)
	}
	plan := input.Custom[0]
	problems, err := Check(ruleset, &plan)
	if err != nil {
		return nil, err
	}
	if len(problems) > 0 {
		return nil, errors.New(messageHasProblems + problemsText(problems))
	}
	return &plan, nil
}

// dataBuild is the build of a key in the data, core or module.
func dataBuild(ruleset *data.Ruleset, key string) (*Plan, error) {
	rows, err := Rows(ruleset)
	if err != nil {
		return nil, err
	}
	for index := range rows {
		if rows[index].Plan.Key == key {
			return &rows[index].Plan, nil
		}
	}
	return nil, &data.NotDefinedError{Kind: "build", Key: key}
}

// problemsText is each problem as "level <n>: <message>", joined by "; ".
func problemsText(problems []Problem) string {
	texts := make([]string, 0, len(problems))
	for _, problem := range problems {
		texts = append(texts, fmt.Sprintf("level %d: %s", problem.Level, problem.Message))
	}
	return strings.Join(texts, "; ")
}

// Apply makes a character from a build: the input's draft finished with the build's points,
// creation perks, and tag skills, then a replay to the input's level. A stop at level 1 is an error.
func Apply(ruleset *data.Ruleset, plan *Plan, input Input) (Applied, error) {
	rules := &ruleset.Progression
	level := rules.StartLevel
	if input.Level != nil {
		level = *input.Level
	}
	if level < rules.StartLevel || level > rules.MaximumLevel {
		return Applied{}, fmt.Errorf("level %d is not from %d to %d", level, rules.StartLevel, rules.MaximumLevel)
	}
	draft := draftOf(ruleset, plan, input.Draft)
	finished, err := creation.Run(ruleset, creation.Input{Operation: creation.OperationFinish, Draft: &draft})
	if err != nil {
		return Applied{}, err
	}
	checked, err := creation.Run(ruleset, creation.Input{Operation: creation.OperationCheck, Draft: &draft})
	if err != nil {
		return Applied{}, err
	}
	made := finished.(creation.Finished)
	state := finishedSheet(ruleset, made.Actor, checked.(creation.Check).Attributes)
	stopped, err := replay(ruleset, plan, state, level, input.Rolls)
	if err != nil {
		return Applied{}, err
	}
	if stopped != nil && stopped.Level == rules.StartLevel {
		return Applied{}, errors.New(stopped.Message)
	}
	built, err := builtActor(ruleset, plan, made.Actor, state)
	if err != nil {
		return Applied{}, err
	}
	return Applied{Name: made.Name, Actor: built, UnspentPoints: state.carried, Stopped: stopped}, nil
}

// finishedSheet is the sheet a replay of a finished draft starts on: its attributes after race and
// creation perks, and the skills, tags, and perks the finish stores; no growth, and the start level.
func finishedSheet(ruleset *data.Ruleset, made creation.Actor, attributes map[string]int64) *sheet {
	return &sheet{
		attributes: attributesOf(attributes),
		skills:     maps.Clone(made.Skills),
		tags:       slices.Clone(made.Tags),
		perks:      maps.Clone(made.Perks),
		growth:     newGrowth(),
		carried:    0,
		level:      ruleset.Progression.StartLevel,
	}
}

// newGrowth is the growth of a character that has had no level-up rolls: every pool at 0.
func newGrowth() map[string]int64 {
	return map[string]int64{poolHitPoints: 0, poolManaPoints: 0, poolStamina: 0}
}

// builtActor is the finished actor at the level the replay reached: its xp, skills, perks, growth,
// and resources (every pool full at the maximum derived gives), with the build's key.
func builtActor(ruleset *data.Ruleset, plan *Plan, made creation.Actor, state *sheet) (Actor, error) {
	reached := state.level
	xp, err := ruleset.Progression.ExperienceToReach.Evaluate(nil, formula.Variable{Name: variableLevel, Value: reached})
	if err != nil {
		return Actor{}, err
	}
	resources, err := fullResources(ruleset, made.Attributes, reached, state)
	if err != nil {
		return Actor{}, err
	}
	made.Level = reached
	made.XP = xp
	made.Skills = state.skills
	made.Perks = state.perks
	made.Growth = stored.Pools{HitPoints: state.growth[poolHitPoints], ManaPoints: state.growth[poolManaPoints], Stamina: state.growth[poolStamina]}
	made.Resources = resources
	return Actor{Actor: made, BuildKey: plan.Key}, nil
}

// fullResources is the pools at the maximum derived gives on the stored attributes, the level, the
// growth, and the modifiers of each of the character's perks at its rank.
func fullResources(ruleset *data.Ruleset, attributes map[string]int64, level int64, state *sheet) (stored.Resources, error) {
	modifiers, err := perkModifiers(ruleset, state.perks)
	if err != nil {
		return stored.Resources{}, err
	}
	stats, err := derived.Run(ruleset, derived.Input{
		Actor:     actor.Actor{Attributes: attributesOf(attributes), Level: &level, Growth: state.growth},
		Modifiers: modifiers,
	})
	if err != nil {
		return stored.Resources{}, err
	}
	return stored.Resources{HitPoints: stats["hp"], ManaPoints: stats["mp"], Stamina: stats["sp"], ActionPoints: stats["ap"]}, nil
}

// sheet is the character a replay plays on: the attributes after race and creation perks (fixed
// through the replay), the written skills, the tags, the character's perks by key and rank, the
// growth rolls, the points carried to the next level, and the level reached.
type sheet struct {
	attributes actor.Attributes
	skills     map[string]int64
	tags       []string
	perks      map[string]int64
	growth     map[string]int64
	carried    int64
	level      int64
}

// startSheet is the sheet a replay of a checked draft starts on: its attributes, skills, and tags,
// its creation perks, no growth, and the start level.
func startSheet(ruleset *data.Ruleset, plan *Plan, checked creation.Check, draft creation.Draft) *sheet {
	perks := map[string]int64{}
	for _, ref := range plan.CreationPerks {
		perks[refKey(ref)] = 1
	}
	return &sheet{
		attributes: attributesOf(checked.Attributes),
		skills:     maps.Clone(checked.Skills),
		tags:       keysOf(draft.TagSkills),
		perks:      perks,
		growth:     newGrowth(),
		carried:    0,
		level:      ruleset.Progression.StartLevel,
	}
}

// replay plays every level from start_level to level on the sheet, committing a level only when it
// is reached. It returns the first level it cannot reach and why, or nil.
func replay(ruleset *data.Ruleset, plan *Plan, state *sheet, level int64, rolls []Rolls) (*Problem, error) {
	for current := ruleset.Progression.StartLevel; current <= level; current++ {
		stopped, err := replayLevel(ruleset, plan, state, current, rollsOf(rolls, current))
		if err != nil || stopped != nil {
			return stopped, err
		}
	}
	return nil, nil
}

// replayLevel plays one level: the pool, the spending along the priorities, and the perk of the
// level. It commits the level only when every step is met; a rule error (a roll out of range) is
// returned as an error, and a level it cannot reach is returned as the problem.
func replayLevel(ruleset *data.Ruleset, plan *Plan, state *sheet, level int64, roll Rolls) (*Problem, error) {
	modifiers, err := perkModifiers(ruleset, state.perks)
	if err != nil {
		return nil, err
	}
	pool, err := levelPool(ruleset, state, level, modifiers, roll)
	if err != nil {
		return nil, err
	}
	skills := maps.Clone(state.skills)
	left, err := spendPriorities(ruleset, plan, skills, state.tags, state.carried+max(pool, 0))
	if err != nil {
		return stopAt(level, err), nil
	}
	perks := maps.Clone(state.perks)
	if level != ruleset.Progression.StartLevel {
		stopped, err := takeLevelPerk(ruleset, plan, state, level, skills, perks)
		if err != nil || stopped != nil {
			return stopped, err
		}
	}
	state.commit(skills, perks, left, roll, level)
	return nil, nil
}

// levelPool is the skill points of a level's roll through the modifiers of the character's perks
// on the pool, and at start_level also on the starting points.
func levelPool(ruleset *data.Ruleset, state *sheet, level int64, modifiers []modifier.Modifier, roll Rolls) (int64, error) {
	answer, err := progression.Run(ruleset, progression.Input{
		Operation: operationLevelUp,
		Actor:     &actor.Actor{Attributes: state.attributes},
		LuckRoll:  &roll.Luck,
		HPRoll:    &roll.HitPoints,
		MPRoll:    &roll.Mana,
		SPRoll:    &roll.Stamina,
	})
	if err != nil {
		return 0, err
	}
	var apply *modifier.Applier = modifier.On(modifiers, ruleset.Origins)
	pool := apply.To(targetSkillPointPool, answer.(progression.LevelUpResult).SkillPoints)
	if err := apply.Err(); err != nil {
		return 0, err
	}
	if level != ruleset.Progression.StartLevel {
		return pool, nil
	}
	starting := apply.To(targetStartingSkillPoints, pool)
	if err := apply.Err(); err != nil {
		return 0, err
	}
	return starting, nil
}

// takeLevelPerk takes the perk the build names for a level on the skills after its spending, with
// the build's weapon in hand. It raises the perk's rank in perks, or returns the problem.
func takeLevelPerk(ruleset *data.Ruleset, plan *Plan, state *sheet, level int64, skills map[string]int64, perks map[string]int64) (*Problem, error) {
	ref, named := plan.PerksByLevel[strconv.FormatInt(level, 10)]
	if !named {
		return &Problem{Level: level, Message: messageNoPerk}, nil
	}
	atLevel := level
	sheetActor := actor.Actor{Attributes: state.attributes, Level: &atLevel, Skills: skills, Weapon: weaponOf(plan)}
	key := refKey(ref)
	taken, unmet, err := progression.TakePerk(ruleset, &sheetActor, perks, key)
	if err != nil {
		return stopAt(level, err), nil
	}
	if !taken {
		texts := make([]string, 0, len(unmet))
		for _, item := range unmet {
			texts = append(texts, creation.UnmetText(item))
		}
		return &Problem{Level: level, Message: fmt.Sprintf("perk %q is not met: %s", ref, strings.Join(texts, ", "))}, nil
	}
	perks[key] = perks[key] + 1
	return nil, nil
}

// commit keeps a reached level: the spent skills, the perks, the carried points, the growth rolls,
// and the level.
func (state *sheet) commit(skills, perks map[string]int64, carried int64, roll Rolls, level int64) {
	state.skills, state.perks, state.carried, state.level = skills, perks, carried, level
	state.growth[poolHitPoints] += roll.HitPoints
	state.growth[poolManaPoints] += roll.Mana
	state.growth[poolStamina] += roll.Stamina
}

// spendPriorities spends points along the build's skill priorities on skills, each skill up to
// min(to, skill_cap), at the tag or normal cost; it returns the points left.
func spendPriorities(ruleset *data.Ruleset, plan *Plan, skills map[string]int64, tags []string, points int64) (int64, error) {
	rules := &ruleset.Progression
	for _, priority := range plan.SkillPriorities {
		key := refKey(priority.Skill)
		if _, known := ruleset.Skills.Get(key); !known {
			return points, &data.NotDefinedError{Kind: "skill", Key: key}
		}
		cost := rules.SkillCost.Normal
		if slices.Contains(tags, key) {
			cost = rules.SkillCost.Tag
		}
		ceiling := min(priority.To, rules.SkillCap)
		value := skills[key]
		for points >= cost && value < ceiling {
			value++
			points -= cost
		}
		skills[key] = value
	}
	return points, nil
}

// perkModifiers are the modifiers of each of a character's perks at its rank, by key in sorted order.
func perkModifiers(ruleset *data.Ruleset, perks map[string]int64) ([]modifier.Modifier, error) {
	var modifiers []modifier.Modifier
	for _, key := range slices.Sorted(maps.Keys(perks)) {
		feature, err := ruleset.Features.Require("feature", key)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(feature.EmitAt(perks[key]))
		if err != nil {
			return nil, err
		}
		var emitted []modifier.Modifier
		if err := json.Unmarshal(encoded, &emitted); err != nil {
			return nil, err
		}
		modifiers = append(modifiers, emitted...)
	}
	return modifiers, nil
}

// draftOf is the player's draft (nil for none) with the build's points (each attribute minus
// attribute_start), its creation perks, and its tag skills followed by the draft's.
func draftOf(ruleset *data.Ruleset, plan *Plan, given *creation.Draft) creation.Draft {
	var draft creation.Draft
	var extra []string
	if given != nil {
		draft = *given
		extra = given.TagSkills
	}
	start := ruleset.Progression.Creation.AttributeStart
	draft.Points = make(map[string]int64, len(plan.Attributes))
	for ability, value := range plan.Attributes {
		draft.Points[ability] = value - start
	}
	draft.CreationPerks = append([]string{}, plan.CreationPerks...)
	draft.TagSkills = append(append([]string{}, plan.SuggestedTagSkills...), extra...)
	return draft
}

// stopAt is the problem of a level a replay could not reach, for the error that stopped it.
func stopAt(level int64, err error) *Problem {
	return &Problem{Level: level, Message: err.Error()}
}

// rollsOf is the rolls of a level; a level with no entry rolls 0.
func rollsOf(rolls []Rolls, level int64) Rolls {
	if index := level - 1; index >= 0 && index < int64(len(rolls)) {
		return rolls[index]
	}
	return Rolls{}
}

// attributesOf is an attribute map as the actor's attributes, the eight abilities given.
func attributesOf(values map[string]int64) actor.Attributes {
	var attributes actor.Attributes
	for key, value := range values {
		if ability, known := actor.ByKey(key); known {
			attributes = attributes.With(ability, value)
		}
	}
	return attributes
}

// weaponOf is the build's weapon in hand, nil for a build with none.
func weaponOf(plan *Plan) *actor.Weapon {
	if plan.Weapon == nil {
		return nil
	}
	return &actor.Weapon{Skill: plan.Weapon.Skill, Properties: plan.Weapon.Carries}
}

// refKey is the key of a ref (core:<category>/<key>).
func refKey(ref string) string {
	return ref[strings.LastIndex(ref, "/")+1:]
}

// keysOf is the keys of a list of refs, never nil.
func keysOf(refs []string) []string {
	keys := make([]string, 0, len(refs))
	for _, ref := range refs {
		keys = append(keys, refKey(ref))
	}
	return keys
}
