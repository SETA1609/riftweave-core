package plan

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// graph holds the call steps and what each waits for: deps[id] are the call steps id needs, from
// explicit needs, group needs, sequence groups, and $refs.
type graph struct {
	order   []string
	deps    map[string][]string
	mutates map[string]bool
	byID    map[string]*Node
}

// Cycle search states.
const (
	unseen = iota
	onPath
	finished
)

func buildGraph(steps []Node, visits []visit, functions map[string]Function, byID map[string]*Node) *graph {
	g := &graph{deps: map[string][]string{}, mutates: map[string]bool{}, byID: byID}
	for _, v := range visits {
		if isGroup(v.node) {
			continue
		}
		g.order = append(g.order, v.node.ID)
		g.mutates[v.node.ID] = functions[v.node.Call].Mutates
	}
	for i := range steps {
		g.addEdges(&steps[i], nil)
	}
	return g
}

// addEdges adds the edges of one node. inherited are the needs the enclosing groups put on every
// step inside them, and the previous sibling of a sequence group.
func (g *graph) addEdges(node *Node, inherited []string) {
	if !isGroup(node) {
		g.addStepEdges(node, concat(inherited, node.Needs))
		return
	}
	incoming := concat(inherited, node.Needs)
	for i := range node.Steps {
		childInherited := incoming
		if node.Mode == ModeSequence && i > 0 {
			childInherited = concat(incoming, []string{node.Steps[i-1].ID})
		}
		g.addEdges(&node.Steps[i], childInherited)
	}
}

func (g *graph) addStepEdges(node *Node, needs []string) {
	for _, name := range needs {
		for _, target := range g.resolve(name) {
			g.addDep(node.ID, target)
		}
	}
	refs, _ := gatherRefs(node.Input)
	for _, ref := range refs {
		if target, ok := parseRef(ref); ok {
			g.addDep(node.ID, target)
		}
	}
}

// resolve names the call steps a need names: the step itself, or every call step in a group.
func (g *graph) resolve(name string) []string {
	node, ok := g.byID[name]
	if !ok {
		return nil
	}
	if !isGroup(node) {
		return []string{name}
	}
	return callsUnder(node)
}

func callsUnder(node *Node) []string {
	if !isGroup(node) {
		return []string{node.ID}
	}
	var calls []string
	for i := range node.Steps {
		calls = append(calls, callsUnder(&node.Steps[i])...)
	}
	return calls
}

func (g *graph) addDep(from, to string) {
	if !slices.Contains(g.deps[from], to) {
		g.deps[from] = append(g.deps[from], to)
	}
}

// checkCycle refuses the first cycle found, walking the steps in plan order along what they need.
func (g *graph) checkCycle() error {
	states := map[string]int{}
	for _, id := range g.order {
		if states[id] != unseen {
			continue
		}
		if cycle := g.find(id, states, nil); cycle != nil {
			return fmt.Errorf("cycle: %s", strings.Join(cycle, " -> "))
		}
	}
	return nil
}

func (g *graph) find(id string, states map[string]int, path []string) []string {
	states[id] = onPath
	path = append(path, id)
	for _, dep := range g.deps[id] {
		switch states[dep] {
		case onPath:
			return append(slices.Clone(path[slices.Index(path, dep):]), dep)
		case unseen:
			if cycle := g.find(dep, states, path); cycle != nil {
				return cycle
			}
		}
	}
	states[id] = finished
	return nil
}

// waves layers the call steps by Kahn's algorithm. A mutating step ready in a wave with another
// mutating step waits for the next wave, so the earliest in plan order keeps the wave.
func (g *graph) waves() (Waves, error) {
	done := map[string]bool{}
	remaining := g.order
	var result Waves
	for len(remaining) > 0 {
		wave, next := g.nextWave(remaining, done)
		if len(wave) == 0 {
			return nil, errors.New("cycle: no step can run")
		}
		for _, id := range wave {
			done[id] = true
		}
		result = append(result, wave)
		remaining = next
	}
	return result, nil
}

func (g *graph) nextWave(remaining []string, done map[string]bool) (wave, next []string) {
	mutated := false
	for _, id := range remaining {
		if !g.ready(id, done) || (g.mutates[id] && mutated) {
			next = append(next, id)
			continue
		}
		if g.mutates[id] {
			mutated = true
		}
		wave = append(wave, id)
	}
	return wave, next
}

func (g *graph) ready(id string, done map[string]bool) bool {
	for _, dep := range g.deps[id] {
		if !done[dep] {
			return false
		}
	}
	return true
}

func concat(first, second []string) []string {
	out := make([]string, 0, len(first)+len(second))
	out = append(out, first...)
	return append(out, second...)
}
