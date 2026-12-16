package creation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/actor"
	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/derived"
	"github.com/SETA1609/riftweave-core/backend/internal/formula"
	"github.com/SETA1609/riftweave-core/backend/internal/modifier"
	"github.com/SETA1609/riftweave-core/backend/internal/progression"
)

// creationRules are the steps `check` goes through, in the order the flow does them (BE_S24_08).
// Each takes the check's state, appends its problems, and returns the first error.
var creationRules = []func(*creationState) error{
	nameAndSex,
	raceStep,
	pointBuy,
	background,
	creationPerks,
	heldFeatures,
	perkCap,
	tagSkills,
	attributeSheet,
	attributeMinimum,
	skillStart,
	perks,
	sortProblems,
	statusRows,
	derivedStats,
}

// nameAndSex is the name, and the sex step: one of the creation sexes, by key.
func nameAndSex(st *creationState) error {
	if st.draft.Name == nil || strings.TrimSpace(*st.draft.Name) == "" {
		st.problems = append(st.problems, Problem{StepName, "a name is needed"})
	}
	checkSex(st.ruleset.Progression.Creation.Sexes, st.draft.Sex, &st.problems)
	return nil
}

// raceStep is the race step: a race that is defined and playable, whose parts it reads.
func raceStep(st *creationState) error {
	if st.draft.Race == nil {
		st.problems = append(st.problems, Problem{StepRace, "a race is needed"})
		return nil
	}
	key, _ := keyOf(*st.draft.Race, CategoryRace)
	race, ok := st.ruleset.Races.Get(key)
	if !ok {
		st.problems = append(st.problems, Problem{StepRace, fmt.Sprintf("race %q is not defined", *st.draft.Race)})
		return nil
	}
	switch race.Lineage.Role {
	case roleTemplate:
		st.problems = append(st.problems, Problem{StepRace, fmt.Sprintf("race %q is a template and is never played", *st.draft.Race)})
	default:
		st.raceModifiers, st.traits = raceParts(st.ruleset, race)
	}
	return nil
}

// pointBuy is the attributes step's points: the eight attributes named, each in range, and the
// points spent of those to distribute.
func pointBuy(st *creationState) error {
	creation := st.ruleset.Progression.Creation
	var unknown []string
	for ability := range st.draft.Points {
		if _, ok := actor.ByKey(ability); !ok {
			unknown = append(unknown, ability)
		}
	}
	slices.Sort(unknown)
	for _, ability := range unknown {
		st.problems = append(st.problems, Problem{StepAttributes, fmt.Sprintf("attribute %q is not one of the eight", ability)})
	}
	st.base = map[string]int64{}
	st.inRange = true
	var spent int64
	for index := actor.Ability(0); index < actor.AbilityCount; index++ {
		key := index.String()
		st.base[key] = creation.AttributeStart + st.draft.Points[key]
		spent += st.draft.Points[key]
		if st.base[key] > creation.AttributeMaximum {
			st.problems = append(st.problems, Problem{StepAttributes, fmt.Sprintf("%s is %d, over the maximum of %d", key, st.base[key], creation.AttributeMaximum)})
			st.inRange = false
		} else if st.base[key] < creation.AttributeMinimum {
			st.problems = append(st.problems, Problem{StepAttributes, fmt.Sprintf("%s is %d, under the minimum of %d", key, st.base[key], creation.AttributeMinimum)})
			st.inRange = false
		}
	}
	st.left = max(creation.AttributePoints-spent, 0)
	if st.inRange && spent > creation.AttributePoints {
		st.problems = append(st.problems, Problem{StepAttributes, fmt.Sprintf("%d points spent, more than the %d to distribute", spent, creation.AttributePoints)})
	} else if st.inRange && st.left > 0 {
		var plural string = "s"
		if st.left == 1 {
			plural = ""
		}
		st.problems = append(st.problems, Problem{StepAttributes, fmt.Sprintf("%d point%s left", st.left, plural)})
	}
	return nil
}

// background is the background step: a background that is defined.
func background(st *creationState) error {
	if st.draft.Background == nil {
		st.problems = append(st.problems, Problem{StepBackground, "a background is needed"})
		return nil
	}
	key, _ := keyOf(*st.draft.Background, CategoryBackground)
	var ok bool
	if st.background, ok = st.ruleset.Backgrounds.Get(key); !ok {
		st.problems = append(st.problems, Problem{StepBackground, fmt.Sprintf("background %q is not defined", *st.draft.Background)})
	}
	return nil
}

// creationPerks is the creation perks step: each a defined creation perk, and no other kind.
func creationPerks(st *creationState) error {
	chosenPerks := chosen(st.draft.CreationPerks, CategoryFeature, CategoryFeature, StepCreationPerks,
		func(key string) bool { _, ok := st.ruleset.Features.Get(key); return ok }, &st.problems)
	st.perks = slices.DeleteFunc(chosenPerks, func(key string) bool {
		feature, _ := st.ruleset.Features.Get(key)
		if feature.Type != typeCreation {
			st.problems = append(st.problems, Problem{StepCreationPerks, fmt.Sprintf("feature %q is not a creation perk", "core:"+CategoryFeature+"/"+key)})
			return true
		}
		return false
	})
	return nil
}

// heldFeatures are the modifiers the character starts with: its race traits and creation perks,
// at rank 1, and the traits' own modifiers apart.
func heldFeatures(st *creationState) error {
	for index, ref := range append(slices.Clone(st.traits), st.perks...) {
		key := ref[strings.LastIndex(ref, "/")+1:]
		feature, err := st.ruleset.Features.Require("feature", key)
		if err != nil {
			return err
		}
		own, err := emitted(feature)
		if err != nil {
			return err
		}
		st.held = append(st.held, key)
		st.modifiers = append(st.modifiers, own...)
		if index < len(st.traits) {
			st.traitModifiers = append(st.traitModifiers, own...)
		}
	}
	return nil
}

// perkCap is the most creation perks, under the traits' modifiers.
func perkCap(st *creationState) error {
	mostPerks, err := st.value(st.ruleset.Progression.Creation.CreationPerksMax, st.traitModifiers, string(StepCreationPerks))
	if err != nil {
		return err
	}
	if int64(len(st.perks)) > mostPerks {
		st.problems = append(st.problems, Problem{StepCreationPerks, fmt.Sprintf("at most %d creation perks, %d chosen", mostPerks, len(st.perks))})
	}
	return nil
}

// tagSkills is the tag skills step: each a defined skill, and as many as the ruleset needs.
func tagSkills(st *creationState) error {
	st.tags = chosen(st.draft.TagSkills, CategorySkill, CategorySkill, StepTagSkills,
		func(key string) bool { _, ok := st.ruleset.Skills.Get(key); return ok }, &st.problems)
	needed, err := st.value(st.ruleset.Progression.TagSkills, st.modifiers, string(StepTagSkills))
	if err != nil {
		return err
	}
	if int64(len(st.draft.TagSkills)) != needed {
		st.problems = append(st.problems, Problem{StepTagSkills, fmt.Sprintf("%d tag skills are needed, %d chosen", needed, len(st.draft.TagSkills))})
	}
	return nil
}

// attributeSheet is the attributes after race and perks, stored and as the sheet reads them.
func attributeSheet(st *creationState) error {
	st.storedAttributes = map[string]int64{}
	st.attributes = map[string]int64{}
	for index := actor.Ability(0); index < actor.AbilityCount; index++ {
		key := index.String()
		st.storedAttributes[key] = st.base[key] + st.raceModifiers[key]
		attribute, err := st.value(st.storedAttributes[key], st.modifiers, key)
		if err != nil {
			return err
		}
		st.attributes[key] = attribute
		st.sheet = st.sheet.With(index, attribute)
		st.rawSheet = st.rawSheet.With(index, st.storedAttributes[key])
	}
	return nil
}

// attributeMinimum is the attributes step after race and perks: none under the minimum.
func attributeMinimum(st *creationState) error {
	if st.inRange {
		underMinimum(st.attributes, st.ruleset.Progression.Creation.AttributeMinimum, &st.problems)
	}
	return nil
}

// skillStart is each skill's starting value from the sheet, plus the background's bonus.
func skillStart(st *creationState) error {
	bonuses := map[string]int64{}
	if st.background != nil {
		for _, bonus := range st.background.SkillBonuses {
			bonuses[bonus.Skill[strings.LastIndex(bonus.Skill, "/")+1:]] = bonus.Bonus
		}
	}
	st.skills = map[string]int64{}
	for _, skill := range st.ruleset.Skills.Rows() {
		start, err := st.ruleset.Progression.SkillStart.Evaluate(&st.sheet, formula.Variable{Name: "attribute", Value: st.sheet.Get(skill.Ability)})
		if err != nil {
			return err
		}
		st.skills[skill.Key] = start + bonuses[skill.Key]
	}
	return nil
}

// perks is the starting perks step: each a perk the sheet so far meets, as a level-up perk is
// taken. The perks it takes are held from here on.
func perks(st *creationState) error {
	st.level = st.ruleset.Progression.StartLevel
	mostStarting, err := st.value(st.ruleset.Progression.Creation.StartingPerks, st.modifiers, targetStartingPerks)
	if err != nil {
		return err
	}
	st.mostStarting = mostStarting
	st.perkSheet = actor.Actor{Attributes: st.sheet, Level: &st.level, Skills: st.skills}
	met, err := startingPerks(st.ruleset, st.draft.Perks, mostStarting, &st.perkSheet, st.held, &st.problems)
	if err != nil {
		return err
	}
	st.met = met
	st.held = append(st.held, met...)
	return nil
}

// sortProblems puts the problems in the flow's order.
func sortProblems(st *creationState) error {
	slices.SortStableFunc(st.problems, func(first, second Problem) int {
		return stepIndex(first.Step) - stepIndex(second.Step)
	})
	return nil
}

// statusRows is each flow step's status and next step.
func statusRows(st *creationState) error {
	st.rows, st.next = statuses(&st.draft, st.problems, st.mostStarting)
	return nil
}

// derivedStats are the derived maxima. They count the starting perks too, as a session emits
// every held perk again (BE_S25_10): a stored resource never passes the maximum a session reports.
func derivedStats(st *creationState) error {
	stats, err := derivedWithStartingPerks(st.ruleset, actor.Actor{Attributes: st.rawSheet, Level: &st.level}, st.modifiers, st.met)
	if err != nil {
		return err
	}
	st.stats = stats
	return nil
}

// underMinimum is the attributes step after race and perks: they may pass the maximum, but not
// go under the minimum.
func underMinimum(attributes map[string]int64, minimum int64, problems *[]Problem) {
	for index := actor.Ability(0); index < actor.AbilityCount; index++ {
		var key string = index.String()
		if attributes[key] < minimum {
			*problems = append(*problems, Problem{StepAttributes, fmt.Sprintf("%s is %d after race and perks, under the minimum of %d", key, attributes[key], minimum)})
		}
	}
}

// checkSex is the sex step: one of the creation sexes, by key.
func checkSex(sexes []data.Sex, given *string, problems *[]Problem) {
	var keys []string = make([]string, 0, len(sexes))
	for _, sex := range sexes {
		keys = append(keys, sex.Key)
	}
	if given == nil {
		*problems = append(*problems, Problem{StepSex, "a sex is needed"})
	} else if !slices.Contains(keys, *given) {
		*problems = append(*problems, Problem{StepSex, fmt.Sprintf("sex %q is not one of %s", *given, strings.Join(keys, ", "))})
	}
}

// startingPerks is the perks step: each ref a perk (type perk) whose prerequisites the sheet
// meets, as progression take_perk checks a level-up perk, against the held features and the
// starting perks before it at rank 1. It returns the perks met.
func startingPerks(ruleset *data.Ruleset, refs []string, most int64, sheet *actor.Actor, held []string, problems *[]Problem) ([]string, error) {
	var starting []string = chosen(refs, CategoryFeature, CategoryFeature, StepPerks,
		func(key string) bool { _, ok := ruleset.Features.Get(key); return ok }, problems)
	starting = slices.DeleteFunc(starting, func(key string) bool {
		feature, _ := ruleset.Features.Get(key)
		if feature.Type != typePerk {
			*problems = append(*problems, Problem{StepPerks, fmt.Sprintf("feature %q is not a perk", "core:"+CategoryFeature+"/"+key)})
			return true
		}
		return false
	})
	var perksHeld map[string]int64 = map[string]int64{}
	for _, key := range held {
		perksHeld[key] = 1
	}
	var met []string = []string{}
	for _, key := range starting {
		taken, failed, err := progression.TakePerk(ruleset, sheet, perksHeld, key)
		if err != nil {
			return nil, err
		}
		if !taken {
			var texts []string = make([]string, 0, len(failed))
			for _, item := range failed {
				texts = append(texts, UnmetText(item))
			}
			*problems = append(*problems, Problem{StepPerks, fmt.Sprintf("perk %q is not met: %s", "core:"+CategoryFeature+"/"+key, strings.Join(texts, ", "))})
			continue
		}
		perksHeld[key] = 1
		met = append(met, key)
	}
	if int64(len(met)) > most {
		*problems = append(*problems, Problem{StepPerks, fmt.Sprintf("at most %d starting perks, %d chosen", most, len(met))})
	}
	return met, nil
}

// derivedWithStartingPerks are the derived maxima under the modifiers a character starts with and
// those of each starting perk it took, at rank 1.
func derivedWithStartingPerks(ruleset *data.Ruleset, sheet actor.Actor, modifiers []modifier.Modifier, met []string) (map[string]int64, error) {
	var counted []modifier.Modifier = slices.Clone(modifiers)
	for _, key := range met {
		feature, err := ruleset.Features.Require("feature", key)
		if err != nil {
			return nil, err
		}
		own, err := emitted(feature)
		if err != nil {
			return nil, err
		}
		counted = append(counted, own...)
	}
	return derived.Run(ruleset, derived.Input{Actor: sheet, Modifiers: counted})
}
