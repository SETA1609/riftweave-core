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
	return &Applier{modifiers: modifiers, policies: policies}
}

// To is the value of target for base: Value over the modifiers that name target, with no elapsed
// turns and no removed sources. After an error it returns base unchanged and keeps the first error.
func (applier *Applier) To(target string, base int64) int64 {
	if applier.err != nil {
		return base
	}
	value, err := Value(base, Target(applier.modifiers, target), applier.policies, 0, nil)
	if err != nil {
		applier.err = err
		return base
	}
	return value
}

// Has reports whether a live grant names flag.
func (applier *Applier) Has(flag string) bool {
	if applier.flags == nil {
		var flags map[string]bool = map[string]bool{}
		for _, name := range Flags(applier.modifiers, 0, nil) {
			flags[name] = true
		}
		applier.flags = flags
	}
	return applier.flags[flag]
}

// Err is the first error any To met, or nil.
func (applier *Applier) Err() error {
	return applier.err
}
