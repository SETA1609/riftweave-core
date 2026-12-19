package catalog

import (
	"maps"
	"strings"
)

// featuresCollection is the table whose rows show what a perk changes.
const featuresCollection = "features"

// Field names of a feature row and of its entries, used as map keys.
const (
	fieldChanges   = "changes"
	fieldModifiers = "modifiers"
	fieldUnlocks   = "unlocks"
	fieldTarget    = "target"
)

// refSeparator splits a namespaced ref such as core:maneuver/heavy_swing; the key is what follows it.
const refSeparator = "/"

// withChanges is a composed feature row with `changes` filled: the targets of its modifiers, then
// the keys its unlocks name, each once, in the data's order. Display only (BE_S01_21): no row
// stores it and it holds no rule.
func withChanges(row map[string]any) map[string]any {
	out := maps.Clone(row)
	if out == nil {
		out = map[string]any{}
	}
	changes := []any{}
	seen := map[string]bool{}
	add := func(word string) {
		if seen[word] {
			return
		}
		seen[word] = true
		changes = append(changes, word)
	}
	modifiers, _ := row[fieldModifiers].([]any)
	for _, modifier := range modifiers {
		entry, _ := modifier.(map[string]any)
		if target, ok := entry[fieldTarget].(string); ok {
			add(target)
		}
	}
	unlocks, _ := row[fieldUnlocks].([]any)
	for _, unlock := range unlocks {
		ref, ok := unlock.(string)
		if !ok {
			continue
		}
		add(ref[strings.LastIndex(ref, refSeparator)+1:])
	}
	out[fieldChanges] = changes
	return out
}
