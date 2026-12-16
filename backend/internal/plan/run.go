package plan

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// This file is the executor's interface (BE_S32_09, docs/backend/plan.md#running-a-plan). The bodies
// are the worker's; the tests in run_test.go are the contract.

// Caller runs one function by its name on an input and returns its JSON result. It must stop when
// the context ends.
type Caller func(ctx context.Context, name string, input json.RawMessage) (json.RawMessage, error)

// Status is where a step ended.
type Status string

// The three ends of a step.
const (
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
	StatusSkipped Status = "skipped"
)

// StepOutcome is one step's end: its result when done, its words when failed or skipped.
type StepOutcome struct {
	Status Status          `json:"status"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

// Outcome is what `execute` answers. It marshals as
// {"steps": {id: StepOutcome}, "waves": [[id]], "returned": {id: result}} with the steps and the
// returned results in plan order, never in the order they finished. A dry run has waves only, and
// returned is left out when the plan names none.
type Outcome struct {
	Order    []string // the call steps, in plan order (depth first)
	Steps    map[string]StepOutcome
	Waves    Waves
	Returned []string // the ids of the plan's `return`, in the order the plan names them
	DryRun   bool
}

// Limits bound a run.
type Limits struct {
	Workers  int           // steps of one wave running at once
	Timeout  time.Duration // the whole plan
	MaxBytes int           // all results together
}

// DefaultLimits are the limits `execute` runs under: 8 steps at once, 30 seconds, 1 MiB.
var DefaultLimits = Limits{Workers: 8, Timeout: 30 * time.Second, MaxBytes: 1 << 20}

var errNotImplemented = errors.New("plan: not implemented")

// MarshalJSON writes the outcome as described on Outcome.
func (outcome Outcome) MarshalJSON() ([]byte, error) {
	return nil, errNotImplemented
}

// Resolve replaces every {"$ref": "<id>.result[.path]"} in an input by the value at the path in that
// step's result (results holds the finished steps' results by id). A path segment is an object key
// or, in an array, an index. A path that finds nothing is an error that names the whole ref.
func Resolve(input json.RawMessage, results map[string]json.RawMessage) (json.RawMessage, error) {
	return nil, errNotImplemented
}

// Run validates the raw plan with Validate (a refused plan is returned as the error, and nothing is
// called), then runs it wave by wave: the steps of a wave start together, at most limits.Workers at
// a time, and the next wave starts when they are all done. A zero field of limits takes its default.
// A failed step is failed and every step that needs it (by needs, group, sequence, or $ref), directly
// or through another skipped step, is skipped; with on_error stop every step not yet started is
// skipped. With dry_run nothing is called.
func Run(ctx context.Context, raw []byte, functions map[string]Function, call Caller, limits Limits) (Outcome, error) {
	return Outcome{}, errNotImplemented
}
