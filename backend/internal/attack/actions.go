package attack

// BE_S24_04: the per-action table. actionTable maps each action `Run` serves (the attack, the jab,
// the full attack, the circle cut, and the opportunity attack) to the rules that differ between
// them: how its strikes aim, whether a drop carries, whether a reload fits inside, whether Scissor
// Cut applies. `Run` looks the action up once and no other function compares an action. The fields
// and the entries are the worker's; structure_test.go says what must exist.

// actionRules is what one action does differently from the others.
type actionRules struct{}

// actionTable is the rules of each action, keyed by the action.
var actionTable = map[string]actionRules{}
