package plan

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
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

// Field names of the outcome's JSON (fieldSteps is the plan's own word).
const (
	fieldWaves    = "waves"
	fieldReturned = "returned"
	// refPathStart is the index of the first path segment in a split $ref: "<id>", "result", then the path.
	refPathStart = 2
	// emptyObject is the input of a step that has none to resolve.
	emptyObject = "{}"
)

// field is one member of a JSON object written by hand, so its keys keep the order given.
type field struct {
	name  string
	value []byte
}

// execution is one run of a checked plan: what each call step sends, and what has ended so far.
// The wave's goroutines only read steps and results; the main goroutine writes them between waves.
type execution struct {
	ctx        context.Context
	call       Caller
	limits     Limits
	calls      map[string]Node
	deps       map[string][]string
	results    map[string]json.RawMessage
	steps      map[string]StepOutcome
	total      int
	stopOnFail bool
	stopped    atomic.Bool
}

// MarshalJSON writes the outcome as described on Outcome.
func (outcome Outcome) MarshalJSON() ([]byte, error) {
	var fields []field
	if !outcome.DryRun {
		steps, err := outcome.stepsJSON()
		if err != nil {
			return nil, err
		}
		fields = append(fields, field{fieldSteps, steps})
	}
	waves, err := json.Marshal(outcome.Waves)
	if err != nil {
		return nil, err
	}
	fields = append(fields, field{fieldWaves, waves})
	if !outcome.DryRun && len(outcome.Returned) > 0 {
		fields = append(fields, field{fieldReturned, outcome.returnedJSON()})
	}
	return joinObject(fields), nil
}

// stepsJSON writes every call step's outcome in plan order.
func (outcome Outcome) stepsJSON() ([]byte, error) {
	fields := make([]field, 0, len(outcome.Order))
	for _, id := range outcome.Order {
		encoded, err := json.Marshal(outcome.Steps[id])
		if err != nil {
			return nil, err
		}
		fields = append(fields, field{id, encoded})
	}
	return joinObject(fields), nil
}

// returnedJSON writes the results of the returned steps, in the order the plan names them. A
// returned step that did not finish has no result and is left out.
func (outcome Outcome) returnedJSON() []byte {
	fields := make([]field, 0, len(outcome.Returned))
	for _, id := range outcome.Returned {
		if result := outcome.Steps[id].Result; len(result) > 0 {
			fields = append(fields, field{id, result})
		}
	}
	return joinObject(fields)
}

// joinObject writes fields as one JSON object, keys in the order given.
func joinObject(fields []field) []byte {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, member := range fields {
		if i > 0 {
			out.WriteByte(',')
		}
		name, _ := json.Marshal(member.name)
		out.Write(name)
		out.WriteByte(':')
		out.Write(member.value)
	}
	out.WriteByte('}')
	return out.Bytes()
}

// Resolve replaces every {"$ref": "<id>.result[.path]"} in an input by the value at the path in that
// step's result (results holds the finished steps' results by id). A path segment is an object key
// or, in an array, an index. A path that finds nothing is an error that names the whole ref.
func Resolve(input json.RawMessage, results map[string]json.RawMessage) (json.RawMessage, error) {
	value, err := decodeValue(input)
	if err != nil {
		return nil, err
	}
	resolved, err := resolveValue(value, results)
	if err != nil {
		return nil, err
	}
	return json.Marshal(resolved)
}

// decodeValue reads JSON keeping numbers as their text, so a number passes through unchanged.
func decodeValue(raw []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	err := decoder.Decode(&value)
	return value, err
}

func resolveValue(value any, results map[string]json.RawMessage) (any, error) {
	switch typed := value.(type) {
	case map[string]any:
		if ref, ok := refTarget(typed); ok {
			return lookupRef(ref, results)
		}
		return resolveMembers(typed, results)
	case []any:
		return resolveItems(typed, results)
	}
	return value, nil
}

// resolveMembers replaces the refs inside an object's values, in place.
func resolveMembers(object map[string]any, results map[string]json.RawMessage) (any, error) {
	for key, member := range object {
		resolved, err := resolveValue(member, results)
		if err != nil {
			return nil, err
		}
		object[key] = resolved
	}
	return object, nil
}

// resolveItems replaces the refs inside an array's items, in place.
func resolveItems(items []any, results map[string]json.RawMessage) (any, error) {
	for i, item := range items {
		resolved, err := resolveValue(item, results)
		if err != nil {
			return nil, err
		}
		items[i] = resolved
	}
	return items, nil
}

// lookupRef finds the value a $ref names: the step's result, then each path segment in turn.
func lookupRef(ref string, results map[string]json.RawMessage) (any, error) {
	id, ok := parseRef(ref)
	if !ok {
		return nil, fmt.Errorf("$ref %q is not <id>.result[.path]", ref)
	}
	result, ok := results[id]
	if !ok {
		return nil, fmt.Errorf("$ref %q finds nothing: %q has no result", ref, id)
	}
	value, err := decodeValue(result)
	if err != nil {
		return nil, fmt.Errorf("$ref %q: %w", ref, err)
	}
	for _, segment := range strings.Split(ref, refSeparator)[refPathStart:] {
		next, found := pathStep(value, segment)
		if !found {
			return nil, fmt.Errorf("$ref %q finds nothing", ref)
		}
		value = next
	}
	return value, nil
}

// pathStep reads one segment of a path: an object key, or an index into an array.
func pathStep(value any, segment string) (any, bool) {
	switch typed := value.(type) {
	case map[string]any:
		next, ok := typed[segment]
		return next, ok
	case []any:
		index, err := strconv.Atoi(segment)
		if err != nil || index < 0 || index >= len(typed) {
			return nil, false
		}
		return typed[index], true
	}
	return nil, false
}

// Run validates the raw plan with Validate (a refused plan is returned as the error, and nothing is
// called), then runs it wave by wave: the steps of a wave start together, at most limits.Workers at
// a time, and the next wave starts when they are all done. A zero field of limits takes its default.
// A failed step is failed and every step that needs it (by needs, group, sequence, or $ref), directly
// or through another skipped step, is skipped; with on_error stop every step not yet started is
// skipped. With dry_run nothing is called.
func Run(ctx context.Context, raw []byte, functions map[string]Function, call Caller, limits Limits) (Outcome, error) {
	parsed, waves, err := Validate(raw, functions)
	if err != nil {
		return Outcome{}, err
	}
	outcome := Outcome{Order: callOrder(parsed.Steps), Waves: waves, Returned: parsed.Return, DryRun: parsed.DryRun}
	if parsed.DryRun {
		return outcome, nil
	}
	limits = withDefaults(limits)
	runCtx, cancel := context.WithTimeout(ctx, limits.Timeout)
	defer cancel()
	exec := newExecution(runCtx, call, limits, parsed, functions)
	exec.runWaves(waves)
	outcome.Steps = exec.steps
	return outcome, nil
}

// withDefaults takes the default of every zero field.
func withDefaults(limits Limits) Limits {
	if limits.Workers <= 0 {
		limits.Workers = DefaultLimits.Workers
	}
	if limits.Timeout <= 0 {
		limits.Timeout = DefaultLimits.Timeout
	}
	if limits.MaxBytes <= 0 {
		limits.MaxBytes = DefaultLimits.MaxBytes
	}
	return limits
}

// newExecution indexes the plan's call steps and what each one waits for.
func newExecution(ctx context.Context, call Caller, limits Limits, parsed Plan, functions map[string]Function) *execution {
	var visits []visit
	collectVisits(parsed.Steps, 0, &visits)
	graph := buildGraph(parsed.Steps, visits, functions, indexByID(visits))
	var steps []Node
	collectCalls(parsed.Steps, &steps)
	calls := make(map[string]Node, len(steps))
	for _, node := range steps {
		calls[node.ID] = node
	}
	return &execution{
		ctx:        ctx,
		call:       call,
		limits:     limits,
		calls:      calls,
		deps:       graph.deps,
		results:    map[string]json.RawMessage{},
		steps:      map[string]StepOutcome{},
		stopOnFail: parsed.OnError == OnErrorStop,
	}
}

// callOrder lists the call steps in plan order, depth first.
func callOrder(nodes []Node) []string {
	var steps []Node
	collectCalls(nodes, &steps)
	order := make([]string, 0, len(steps))
	for _, node := range steps {
		order = append(order, node.ID)
	}
	return order
}

// collectCalls appends the call steps under nodes in plan order, depth first.
func collectCalls(nodes []Node, out *[]Node) {
	for i := range nodes {
		if isGroup(&nodes[i]) {
			collectCalls(nodes[i].Steps, out)
			continue
		}
		*out = append(*out, nodes[i])
	}
}

func (exec *execution) runWaves(waves Waves) {
	for _, wave := range waves {
		exec.runWave(wave)
	}
}

// runWave starts the wave's steps, at most Workers at a time, and settles them in plan order once
// they have all ended.
func (exec *execution) runWave(wave []string) {
	outcomes := make([]StepOutcome, len(wave))
	slots := make(chan struct{}, exec.limits.Workers)
	var group sync.WaitGroup
	for i, id := range wave {
		slots <- struct{}{}
		group.Add(1)
		go func(i int, id string) {
			defer group.Done()
			defer func() { <-slots }()
			outcomes[i] = exec.runStep(id)
			exec.noteFailure(outcomes[i])
		}(i, id)
	}
	group.Wait()
	for i, id := range wave {
		exec.settle(id, outcomes[i])
	}
}

// noteFailure stops the plan when a step fails under on_error stop.
func (exec *execution) noteFailure(outcome StepOutcome) {
	if exec.stopOnFail && outcome.Status == StatusFailed {
		exec.stopped.Store(true)
	}
}

// settle records a step's end. A result is admitted in plan order, and one that takes the total past
// MaxBytes fails its step instead.
func (exec *execution) settle(id string, outcome StepOutcome) {
	if outcome.Status == StatusDone {
		if exec.total+len(outcome.Result) > exec.limits.MaxBytes {
			outcome = StepOutcome{Status: StatusFailed, Error: fmt.Sprintf("result is past the plan size limit of %d bytes", exec.limits.MaxBytes)}
			exec.noteFailure(outcome)
		} else {
			exec.total += len(outcome.Result)
			exec.results[id] = outcome.Result
		}
	}
	exec.steps[id] = outcome
}

// runStep decides whether a step may start, resolves its input, and calls it.
func (exec *execution) runStep(id string) StepOutcome {
	if exec.stopped.Load() {
		return StepOutcome{Status: StatusSkipped, Error: "stopped: a step failed earlier, and on_error is stop"}
	}
	if err := exec.blockedBy(id); err != nil {
		return StepOutcome{Status: StatusSkipped, Error: err.Error()}
	}
	if exec.ctx.Err() != nil {
		return exec.timedOut()
	}
	node := exec.calls[id]
	input, err := Resolve(node.Input, exec.results)
	if err != nil {
		return StepOutcome{Status: StatusFailed, Error: err.Error()}
	}
	result, err := exec.call(exec.ctx, node.Call, input)
	if exec.ctx.Err() != nil {
		return exec.timedOut()
	}
	if err != nil {
		return StepOutcome{Status: StatusFailed, Error: err.Error()}
	}
	if len(result) == 0 {
		result = json.RawMessage("null")
	}
	return StepOutcome{Status: StatusDone, Result: result}
}

// blockedBy names the first dependency that failed or was skipped.
func (exec *execution) blockedBy(id string) error {
	for _, dep := range exec.deps[id] {
		switch exec.steps[dep].Status {
		case StatusFailed:
			return fmt.Errorf("needs %q, which failed", dep)
		case StatusSkipped:
			return fmt.Errorf("needs %q, which was skipped", dep)
		}
	}
	return nil
}

// timedOut is the outcome of a step the plan's time limit ended or stopped before it could start.
func (exec *execution) timedOut() StepOutcome {
	return StepOutcome{Status: StatusFailed, Error: fmt.Sprintf("plan time limit of %s reached", exec.limits.Timeout)}
}
