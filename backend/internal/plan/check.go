package plan

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Reference words: a $ref is "<id>.result" and then the path into the result.
const (
	refKey       = "$ref"
	resultWord   = "result"
	refSeparator = "."
)

// visit is a node of the plan with the number of groups around it.
type visit struct {
	node   *Node
	groups int
}

// Check refuses a parsed plan the shape cannot (unknown calls, ids, references, cycles, input,
// limits) and answers the waves it runs in.
func Check(plan Plan, functions map[string]Function) (Waves, error) {
	var visits []visit
	collectVisits(plan.Steps, 0, &visits)
	byID := indexByID(visits)
	if err := checkLimits(visits); err != nil {
		return nil, err
	}
	if err := checkCalls(visits, functions); err != nil {
		return nil, err
	}
	if err := checkNeeds(visits, byID); err != nil {
		return nil, err
	}
	if err := checkRefs(visits, byID); err != nil {
		return nil, err
	}
	if err := checkReturn(plan.Return, byID); err != nil {
		return nil, err
	}
	if err := checkInputs(visits, functions); err != nil {
		return nil, err
	}
	graph := buildGraph(plan.Steps, visits, functions, byID)
	if err := graph.checkCycle(); err != nil {
		return nil, err
	}
	return graph.waves()
}

func isGroup(node *Node) bool {
	return node.Mode != ""
}

func collectVisits(nodes []Node, groups int, out *[]visit) {
	for i := range nodes {
		*out = append(*out, visit{node: &nodes[i], groups: groups})
		if isGroup(&nodes[i]) {
			collectVisits(nodes[i].Steps, groups+1, out)
		}
	}
}

func indexByID(visits []visit) map[string]*Node {
	byID := make(map[string]*Node, len(visits))
	for _, v := range visits {
		if _, ok := byID[v.node.ID]; !ok {
			byID[v.node.ID] = v.node
		}
	}
	return byID
}

// checkLimits runs the first three checks: the node count, the group depth, and the repeated ids.
func checkLimits(visits []visit) error {
	if len(visits) > MaximumNodes {
		return fmt.Errorf("%d steps; at most %d", len(visits), MaximumNodes)
	}
	for _, v := range visits {
		if !isGroup(v.node) && v.groups > MaximumGroups {
			return fmt.Errorf("step %q is %d groups deep; at most %d", v.node.ID, v.groups, MaximumGroups)
		}
	}
	seen := make(map[string]bool, len(visits))
	for _, v := range visits {
		if seen[v.node.ID] {
			return fmt.Errorf("id %q is used twice", v.node.ID)
		}
		seen[v.node.ID] = true
	}
	return nil
}

func checkCalls(visits []visit, functions map[string]Function) error {
	for _, v := range visits {
		if isGroup(v.node) {
			continue
		}
		if _, ok := functions[v.node.Call]; !ok {
			return fmt.Errorf("step %q calls %q, which is not a function", v.node.ID, v.node.Call)
		}
	}
	return nil
}

func checkNeeds(visits []visit, byID map[string]*Node) error {
	for _, v := range visits {
		for _, need := range v.node.Needs {
			if _, ok := byID[need]; !ok {
				return fmt.Errorf("step %q needs %q, which is not a step", v.node.ID, need)
			}
		}
	}
	return nil
}

func checkRefs(visits []visit, byID map[string]*Node) error {
	for _, v := range visits {
		if isGroup(v.node) {
			continue
		}
		refs, err := gatherRefs(v.node.Input)
		if err != nil {
			return fmt.Errorf("step %q: input: %v", v.node.ID, err)
		}
		for _, ref := range refs {
			if err := checkRef(v.node.ID, ref, byID); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkRef(owner, ref string, byID map[string]*Node) error {
	target, ok := parseRef(ref)
	if !ok {
		return fmt.Errorf("step %q: $ref %q is not <id>.result[.path]", owner, ref)
	}
	if target == owner {
		return fmt.Errorf("step %q refers to itself", owner)
	}
	node, ok := byID[target]
	if !ok {
		return fmt.Errorf("step %q refers to %q, which is not a step", owner, target)
	}
	if isGroup(node) {
		return fmt.Errorf("step %q refers to group %q, which has no result", owner, target)
	}
	return nil
}

// parseRef returns the id a well-formed $ref names.
func parseRef(ref string) (string, bool) {
	parts := strings.Split(ref, refSeparator)
	if len(parts) < 2 || !idPattern.MatchString(parts[0]) || parts[1] != resultWord {
		return "", false
	}
	for _, part := range parts[2:] {
		if part == "" {
			return "", false
		}
	}
	return parts[0], true
}

// gatherRefs lists the $ref strings of an input, at any depth, in a fixed order.
func gatherRefs(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	var refs []string
	walkValue(value, &refs)
	return refs, nil
}

func walkValue(value any, refs *[]string) {
	switch typed := value.(type) {
	case map[string]any:
		if ref, ok := refTarget(typed); ok {
			*refs = append(*refs, ref)
			return
		}
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			walkValue(typed[key], refs)
		}
	case []any:
		for _, item := range typed {
			walkValue(item, refs)
		}
	}
}

// refTarget reads an object that is exactly {"$ref": "..."}.
func refTarget(object map[string]any) (string, bool) {
	if len(object) != 1 {
		return "", false
	}
	ref, ok := object[refKey].(string)
	return ref, ok
}

func checkReturn(ids []string, byID map[string]*Node) error {
	for _, id := range ids {
		node, ok := byID[id]
		if !ok {
			return fmt.Errorf("return names %q, which is not a step", id)
		}
		if isGroup(node) {
			return fmt.Errorf("return names group %q, which has no result", id)
		}
	}
	return nil
}

// checkInputs asks each function whether it accepts a step's input; a step with a $ref is checked
// when the executor resolves it.
func checkInputs(visits []visit, functions map[string]Function) error {
	for _, v := range visits {
		if isGroup(v.node) {
			continue
		}
		refs, err := gatherRefs(v.node.Input)
		if err != nil {
			return fmt.Errorf("step %q: input: %v", v.node.ID, err)
		}
		accepts := functions[v.node.Call].Accepts
		if len(refs) > 0 || accepts == nil {
			continue
		}
		if err := accepts(v.node.Input); err != nil {
			return fmt.Errorf("step %q: input: %v", v.node.ID, err)
		}
	}
	return nil
}
