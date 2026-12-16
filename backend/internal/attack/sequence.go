package attack

// BE_S24_04: the sequence of one attack action. A sequence holds the queue of strikes, the foes'
// hit points, the rolls, the rounds, and the AP budget; each strike steps through its methods
// retarget, load, roll, strike, and after (a drop, a carry, a free strike, Long Guard). `Run` is
// the set-up and a short loop. hand is one hand (main or off) with its other hand, its weapon
// properties, its skill, and its damage, so the hand checks of the old `Run` are its methods. The
// fields and the bodies are the worker's; structure_test.go says what must exist.

// sequence is the state of one attack action.
type sequence struct{}

// hand is one hand of the attacker.
type hand struct{}
