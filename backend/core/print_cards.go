package core

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/spellcraft"
)

// Spell cards (docs/backend/print.md#spell-cards, BE_S09_05).

const (
	cardsPerPage   = 9
	effectsPerCard = 5
	cardsTitle     = "Spell cards"
)

// The deliveries that name a defense on a card (docs/core/casting.md); an instant spell names its
// save instead.
const (
	deliverySingle = "single"
	deliveryArea   = "area"
)

const defenseDodgeOrBlock = "dodge or block"

type spellCard struct {
	Key, Label, Skill, Delivery, Defense, Duration, Reagents string
	Level, Mana, Threshold                                   int64
	Concentration                                            bool
	Effects                                                  []string
	Part, Parts                                              int
}

type spellProblemsError struct {
	key      string
	problems []authorFinding
}

func (refused *spellProblemsError) Error() string {
	var lines []string
	for _, problem := range refused.problems {
		lines = append(lines, fmt.Sprintf("%s %s: %s", problem.Check, problem.Path, problem.Message))
	}
	return fmt.Sprintf("spell %q has problems and does not print: %s", refused.key, strings.Join(lines, "; "))
}

// printedSpell reads a spell given as a key or as a row; a row is checked as `author` checks it.
func printedSpell(ruleset *data.Ruleset, given json.RawMessage) (*data.Spell, error) {
	var key string
	if err := json.Unmarshal(given, &key); err == nil {
		return ruleset.Spells.Require("spell", key)
	}
	schema, err := spellSchema(ruleset)
	if err != nil {
		return nil, err
	}
	var checked authoredSpell = checkSpell(ruleset, schema, refIndex(ruleset), given)
	if len(checked.Problems) > 0 {
		return nil, &spellProblemsError{key: checked.Key, problems: checked.Problems}
	}
	var spell data.Spell
	if err := json.Unmarshal(given, &spell); err != nil {
		return nil, err
	}
	if len(spell.Effects) == 0 && spell.Summon == nil {
		return nil, &data.MissingInputError{Subject: "print spell", Needs: "a composed row, with its effects"}
	}
	return &spell, nil
}

func effectLine(applied data.AppliedEffect) string {
	var parts []string = []string{strings.ReplaceAll(applied.Effect[strings.LastIndex(applied.Effect, "/")+1:], "_", " ")}
	if applied.Parameter != "" {
		parts[0] += " (" + applied.Parameter[strings.LastIndex(applied.Parameter, "/")+1:] + ")"
	}
	if applied.Magnitude != 0 {
		parts[0] += fmt.Sprintf(" %v", applied.Magnitude)
	}
	parts = append(parts, applied.Target)
	if applied.Radius != 0 {
		parts = append(parts, fmt.Sprintf("radius %v", applied.Radius))
	}
	if applied.Duration != 0 {
		parts = append(parts, fmt.Sprintf("%v s", applied.Duration))
	}
	return strings.Join(parts, " · ")
}

func defenseOf(spell *data.Spell) string {
	var defenses []string
	switch spell.Delivery {
	case deliverySingle, deliveryArea:
		defenses = append(defenses, defenseDodgeOrBlock)
	}
	if spell.Save.Attribute != "" {
		defenses = append(defenses, "save: "+strings.ToUpper(spell.Save.Attribute))
	}
	if spell.Save.Skill != "" {
		defenses = append(defenses, "save: "+spell.Save.Skill[strings.LastIndex(spell.Save.Skill, "/")+1:])
	}
	return strings.Join(defenses, ", ")
}

// cardsOf is a spell's cards: one, or more when its effects do not fit one. The text never shrinks.
func cardsOf(ruleset *data.Ruleset, spell *data.Spell) ([]spellCard, error) {
	var applied []data.AppliedEffect = spell.Effects
	var effects []string
	for _, one := range spell.Effects {
		effects = append(effects, effectLine(one))
	}
	if spell.Summon != nil {
		summon, err := spell.Summon.AsEffect()
		if err != nil {
			return nil, err
		}
		applied = append(append([]data.AppliedEffect{}, applied...), summon)
		effects = append(effects, fmt.Sprintf("summons %s · %v s", spell.Summon.Group[strings.LastIndex(spell.Summon.Group, "/")+1:], spell.Summon.Duration))
	}
	mana, threshold, _, err := spellcraft.Cost(ruleset, applied)
	if err != nil {
		return nil, err
	}
	var longest float64
	for _, one := range applied {
		longest = max(longest, one.Duration)
	}
	var duration string = "instant"
	if longest > 0 {
		duration = fmt.Sprintf("%v s", longest)
	}
	var card spellCard = spellCard{Key: spell.Key, Label: spell.Label, Skill: spell.Color + "_magic", Level: spell.Level,
		Mana: mana, Threshold: threshold, Delivery: spell.Delivery, Defense: defenseOf(spell), Duration: duration,
		Concentration: spell.Concentration, Reagents: strings.Join(spell.Cost.Reagents, ", ")}
	card.Parts = max(1, (len(effects)+effectsPerCard-1)/effectsPerCard)
	var cards []spellCard
	for part := range card.Parts {
		var one spellCard = card
		one.Part = part + 1
		one.Effects = effects[part*effectsPerCard : min(len(effects), (part+1)*effectsPerCard)]
		cards = append(cards, one)
	}
	return cards, nil
}

//go:embed templates/cards.html
var cardsSource string

//go:embed templates/cards.css
var cardsStyle template.CSS

var cardsTemplate = template.Must(template.New("cards.html").Parse(cardsSource))

func printCards(ruleset *data.Ruleset, title string, given []json.RawMessage) (printResult, error) {
	var cards []spellCard
	for _, one := range given {
		spell, err := printedSpell(ruleset, one)
		if err != nil {
			return printResult{}, err
		}
		made, err := cardsOf(ruleset, spell)
		if err != nil {
			return printResult{}, err
		}
		cards = append(cards, made...)
	}
	if title == "" {
		title = cards[0].Label
	}
	var sheets [][]spellCard
	for start := 0; start < len(cards); start += cardsPerPage {
		sheets = append(sheets, cards[start:min(len(cards), start+cardsPerPage)])
	}
	var page bytes.Buffer
	if err := cardsTemplate.Execute(&page, map[string]any{"Title": title, "Style": cardsStyle, "Sheets": sheets}); err != nil {
		return printResult{}, err
	}
	return printResult{Title: title, HTML: page.String()}, nil
}
