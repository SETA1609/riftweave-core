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

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/creation"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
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

// errNotImplemented is what each stub returns until the command is built.
var errNotImplemented = errors.New("not implemented")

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
	return nil, errNotImplemented
}

// Rows is every build in the data: builds/core.json in file order, then each module's, in the
// order the modules were loaded and the files their manifests list.
func Rows(ruleset *data.Ruleset) ([]Row, error) {
	return nil, errNotImplemented
}

// Page is a build's page and the anchor of its label's heading, such as
// docs/modules/builds/melee.md#shield-bearer.
func Page(plan *Plan) string {
	return ""
}

// Check is a build's problems: the creation steps (creation_perks, attributes, tag_skills) a draft
// of it fails, all at level 1; else the first level a replay to max_level cannot reach, with no
// race, no background, and every roll 0. Empty for a legal build.
func Check(ruleset *data.Ruleset, plan *Plan) ([]Problem, error) {
	return nil, errNotImplemented
}

// Apply makes a character from a build: the input's draft finished with the build's points,
// creation perks, and tag skills, then a replay to the input's level.
func Apply(ruleset *data.Ruleset, plan *Plan, input Input) (Applied, error) {
	return Applied{}, errNotImplemented
}

// sheet is the character a replay plays on: the attributes after race and creation perks (fixed
// through the replay), the written skills, the tags, the perks held by key and rank, the growth
// rolls, the points carried to the next level, and the level reached.
type sheet struct {
	attributes actor.Attributes
	skills     map[string]int64
	tags       []string
	perks      map[string]int64
	growth     map[string]int64
	carried    int64
	level      int64
}

// replay plays every level from start_level to level on the sheet, committing a level only when it
// is reached. It returns the first level it cannot reach and why, or nil.
func replay(ruleset *data.Ruleset, plan *Plan, state *sheet, level int64, rolls []Rolls) (*Problem, error) {
	return nil, errNotImplemented
}

// spendPriorities spends points along the build's skill priorities on skills, each skill up to
// min(to, skill_cap), at the tag or normal cost; it returns the points left.
func spendPriorities(ruleset *data.Ruleset, plan *Plan, skills map[string]int64, tags []string, points int64) (int64, error) {
	return 0, errNotImplemented
}

// heldModifiers are the modifiers of every held feature at its rank, by key in sorted order.
func heldModifiers(ruleset *data.Ruleset, perks map[string]int64) ([]modifier.Modifier, error) {
	return nil, errNotImplemented
}

// draftOf is the player's draft (nil for none) with the build's points (each attribute minus
// attribute_start), its creation perks, and its tag skills followed by the draft's.
func draftOf(ruleset *data.Ruleset, plan *Plan, given *creation.Draft) creation.Draft {
	return creation.Draft{}
}
