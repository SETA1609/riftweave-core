// Package plan reads and checks the plan `execute` takes (docs/backend/plan.md, BE_S32_08). It runs
// nothing: the executor is BE_S32_09. It holds no rule of the game.
package plan

import (
	"encoding/json"
)

// OnError is what a failed step does to the steps not yet started.
type OnError string

// The two answers to a failed step.
const (
	OnErrorContinue OnError = "continue"
	OnErrorStop     OnError = "stop"
)

// Mode is how a group's steps relate.
type Mode string

// The two modes of a group.
const (
	ModeParallel Mode = "parallel"
	ModeSequence Mode = "sequence"
)

// The limits of a plan.
const (
	MaximumNodes  = 64
	MaximumGroups = 4
)

// Node is a step (Call set) or a group (Mode set).
type Node struct {
	ID    string
	Call  string
	Input json.RawMessage
	Needs []string
	Mode  Mode
	Steps []Node
}

// Plan is a parsed plan.
type Plan struct {
	Steps   []Node
	Return  []string
	OnError OnError
	DryRun  bool
}

// Function is what the checks need to know of a function the plan may call: whether it mutates, and
// whether it accepts an input (nil accepts every object).
type Function struct {
	Mutates bool
	Accepts func(input json.RawMessage) error
}

// Waves lists the call steps that run together, wave by wave, each in plan order.
type Waves [][]string

// Validate is Parse then Check.
func Validate(raw []byte, functions map[string]Function) (Plan, Waves, error) {
	parsed, err := Parse(raw)
	if err != nil {
		return Plan{}, nil, err
	}
	waves, err := Check(parsed, functions)
	if err != nil {
		return parsed, nil, err
	}
	return parsed, waves, nil
}
