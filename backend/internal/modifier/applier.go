package modifier

// Applier applies the modifiers of one holder to many targets (BE_S24_03): one value per call, the
// first error kept and read once, and the flags held as a set built the first time they are asked.
type Applier struct {
	modifiers []Modifier
	policies  OriginPolicies
	err       error
	flags     map[string]bool
}

// On starts an Applier over a holder's modifiers and the origin policies.
func On(modifiers []Modifier, policies OriginPolicies) *Applier {
	return &Applier{}
}

// To is the value of target for base: Value over the modifiers that name target, with no elapsed
// turns and no removed sources. After an error it returns base unchanged and keeps the first error.
func (applier *Applier) To(target string, base int64) int64 {
	return -1
}

// Has reports whether a live grant names flag.
func (applier *Applier) Has(flag string) bool {
	return false
}

// Err is the first error any To met, or nil.
func (applier *Applier) Err() error {
	return nil
}
