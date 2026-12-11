// Package charactertemplate is the `character_template` command (docs/core/templates.md#taking-one-on):
// take on or remove a held character template. The GM grants one; a player takes one only outside
// the rules; one per slot holds either way. The Python twin is run_character_template in
// ruleset/scripts/kernel_reference.py.
package charactertemplate

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/derived"
)

// Operation is what the command does with the template.
type Operation string

const (
	OperationTake   Operation = "take"
	OperationRemove Operation = "remove"
)

// By is who takes a template on.
type By string

const (
	ByGM     By = "gm"
	ByPlayer By = "player"
)

// How a held template came.
const (
	HowGranted      = "granted"
	HowOutsideRules = "outside_rules"
)

const templatePrefix = "core:character_template/"

// Input is the `character_template` command's input.
type Input struct {
	Operation    Operation              `json:"operation"`
	Templates    []derived.HeldTemplate `json:"templates"`
	Template     string                 `json:"template"`
	By           *By                    `json:"by"`
	OutsideRules bool                   `json:"outside_rules"`
}

// Result is the templates held after.
type Result struct {
	Templates []derived.HeldTemplate `json:"templates"`
}

// Run is the `character_template` command.
func Run(ruleset *data.Ruleset, input Input) (Result, error) {
	var held []derived.HeldTemplate = slices.Clone(input.Templates)
	if held == nil {
		held = []derived.HeldTemplate{}
	}
	var isHeld = func(entry derived.HeldTemplate) bool { return entry.Template == input.Template }
	switch input.Operation {
	case OperationRemove:
		if !slices.ContainsFunc(held, isHeld) {
			return Result{}, fmt.Errorf("%s is not held", input.Template)
		}
		return Result{Templates: slices.DeleteFunc(held, isHeld)}, nil
	case OperationTake:
		return take(ruleset, &input, held)
	}
	return Result{}, fmt.Errorf("unknown operation %q", input.Operation)
}

func take(ruleset *data.Ruleset, input *Input, held []derived.HeldTemplate) (Result, error) {
	template, found := row(ruleset, input.Template)
	if !found {
		return Result{}, fmt.Errorf("%s is not a character template", input.Template)
	}
	if slices.ContainsFunc(held, func(entry derived.HeldTemplate) bool { return entry.Template == input.Template }) {
		return Result{}, fmt.Errorf("%s is already held", input.Template)
	}
	if input.By == nil {
		return Result{}, errors.New("take needs by: gm or player")
	}
	if *input.By == ByPlayer && !input.OutsideRules {
		return Result{}, errors.New("a player cannot take a template by the rules: the GM grants it, or it is taken outside the rules")
	}
	for _, entry := range held {
		if other, ok := row(ruleset, entry.Template); ok && other.Slot == template.Slot {
			return Result{}, fmt.Errorf("the %s slot is taken by %s", template.Slot, entry.Template)
		}
	}
	var how string = HowGranted
	if input.OutsideRules {
		how = HowOutsideRules
	}
	return Result{Templates: append(held, derived.HeldTemplate{Template: input.Template, How: how})}, nil
}

// row is the template a ref names, when it names one.
func row(ruleset *data.Ruleset, ref string) (*data.CharacterTemplate, bool) {
	key, isTemplate := strings.CutPrefix(ref, templatePrefix)
	if !isTemplate {
		return nil, false
	}
	return ruleset.CharacterTemplates.Get(key)
}
