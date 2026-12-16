package plan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
)

// Field names of the plan's JSON shape (docs/backend/plan.md).
const (
	fieldSteps   = "steps"
	fieldReturn  = "return"
	fieldOnError = "on_error"
	fieldDryRun  = "dry_run"
	fieldID      = "id"
	fieldCall    = "call"
	fieldInput   = "input"
	fieldNeeds   = "needs"
	fieldMode    = "mode"
)

var (
	stepFields  = fieldSet(fieldID, fieldCall, fieldInput, fieldNeeds)
	groupFields = fieldSet(fieldID, fieldMode, fieldSteps, fieldNeeds)
	idPattern   = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// rawPlan is the plan's own top level; its unknown fields are refused by the decoder.
type rawPlan struct {
	Steps   []json.RawMessage `json:"steps"`
	Return  []string          `json:"return"`
	OnError *string           `json:"on_error"`
	DryRun  bool              `json:"dry_run"`
}

// Parse reads a plan and refuses what its shape refuses.
func Parse(raw []byte) (Plan, error) {
	var top rawPlan
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&top); err != nil {
		return Plan{}, fmt.Errorf("plan: %w", err)
	}
	if len(top.Steps) == 0 {
		return Plan{}, errors.New("plan: steps holds no step; at least one is needed")
	}
	onError, err := parseOnError(top.OnError)
	if err != nil {
		return Plan{}, err
	}
	steps, err := parseNodes(top.Steps)
	if err != nil {
		return Plan{}, err
	}
	return Plan{Steps: steps, Return: top.Return, OnError: onError, DryRun: top.DryRun}, nil
}

// fieldSet is the set of the names given.
func fieldSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

func parseOnError(value *string) (OnError, error) {
	if value == nil {
		return OnErrorContinue, nil
	}
	switch OnError(*value) {
	case OnErrorContinue, OnErrorStop:
		return OnError(*value), nil
	}
	return "", fmt.Errorf("on_error %q is continue or stop", *value)
}

func parseNodes(raws []json.RawMessage) ([]Node, error) {
	nodes := make([]Node, 0, len(raws))
	for _, raw := range raws {
		node, err := parseNode(raw)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}
	return nodes, nil
}

// parseNode reads one node: its id first, then which kind it is by its call or mode.
func parseNode(raw json.RawMessage) (Node, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return Node{}, errors.New("a node is not an object")
	}
	id, err := parseID(fields)
	if err != nil {
		return Node{}, err
	}
	_, hasCall := fields[fieldCall]
	_, hasMode := fields[fieldMode]
	if hasCall && hasMode {
		return Node{}, fmt.Errorf("step %q is both a call and a group", id)
	}
	if hasCall {
		return parseStep(id, fields)
	}
	if hasMode {
		return parseGroup(id, fields)
	}
	return Node{}, fmt.Errorf("step %q: has no call or mode", id)
}

func parseID(fields map[string]json.RawMessage) (string, error) {
	raw, ok := fields[fieldID]
	if !ok {
		return "", errors.New("a node has no id")
	}
	var id string
	if err := json.Unmarshal(raw, &id); err != nil {
		return "", errors.New("a node's id is not a string")
	}
	return id, checkIDPattern(id)
}

func checkIDPattern(id string) error {
	if !idPattern.MatchString(id) {
		return fmt.Errorf("id %q is not lowercase letters, digits, and _", id)
	}
	return nil
}

func parseStep(id string, fields map[string]json.RawMessage) (Node, error) {
	if err := checkUnknown(id, fields, stepFields); err != nil {
		return Node{}, err
	}
	var call string
	if err := decodeField(id, fields, fieldCall, &call); err != nil {
		return Node{}, err
	}
	if call == "" {
		return Node{}, fmt.Errorf("step %q: call is empty", id)
	}
	input := json.RawMessage("{}")
	if raw, ok := fields[fieldInput]; ok {
		if !isObject(raw) {
			return Node{}, fmt.Errorf("step %q: input is not an object", id)
		}
		input = raw
	}
	needs, err := parseNeeds(id, fields)
	if err != nil {
		return Node{}, err
	}
	return Node{ID: id, Call: call, Input: input, Needs: needs}, nil
}

func parseGroup(id string, fields map[string]json.RawMessage) (Node, error) {
	if err := checkUnknown(id, fields, groupFields); err != nil {
		return Node{}, err
	}
	var text string
	if err := decodeField(id, fields, fieldMode, &text); err != nil {
		return Node{}, err
	}
	mode := Mode(text)
	switch mode {
	case ModeParallel, ModeSequence:
	default:
		return Node{}, fmt.Errorf("step %q: mode %q is parallel or sequence", id, text)
	}
	var raws []json.RawMessage
	if err := decodeField(id, fields, fieldSteps, &raws); err != nil {
		return Node{}, err
	}
	if len(raws) == 0 {
		return Node{}, fmt.Errorf("step %q: a group holds no steps", id)
	}
	children, err := parseNodes(raws)
	if err != nil {
		return Node{}, err
	}
	needs, err := parseNeeds(id, fields)
	if err != nil {
		return Node{}, err
	}
	return Node{ID: id, Mode: mode, Steps: children, Needs: needs}, nil
}

func parseNeeds(id string, fields map[string]json.RawMessage) ([]string, error) {
	var needs []string
	if err := decodeField(id, fields, fieldNeeds, &needs); err != nil {
		return nil, err
	}
	for _, need := range needs {
		if err := checkIDPattern(need); err != nil {
			return nil, err
		}
	}
	return needs, nil
}

// decodeField reads one field of a node into dst when the node has it.
func decodeField(id string, fields map[string]json.RawMessage, key string, dst any) error {
	raw, ok := fields[key]
	if !ok {
		return nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("step %q: %s: %v", id, key, err)
	}
	return nil
}

// checkUnknown refuses the first field of a node (in name order) that the shape does not have.
func checkUnknown(id string, fields map[string]json.RawMessage, allowed map[string]bool) error {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !allowed[name] {
			return fmt.Errorf("step %q: unknown field %q", id, name)
		}
	}
	return nil
}

func isObject(raw json.RawMessage) bool {
	var fields map[string]json.RawMessage
	return json.Unmarshal(raw, &fields) == nil && fields != nil
}
