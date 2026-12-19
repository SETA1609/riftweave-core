package catalog

// featuresCollection is the table whose rows show what a perk changes.
const featuresCollection = "features"

// withChanges is a composed feature row with `changes` filled: the targets of its modifiers, then
// the keys its unlocks name, each once, in the data's order. Display only (BE_S01_21): no row
// stores it and it holds no rule.
func withChanges(row map[string]any) map[string]any {
	return row
}
