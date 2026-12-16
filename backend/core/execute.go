package core

import (
	"encoding/json"
	"errors"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/plan"
)

// BE_S32_09: `execute` runs a plan over the core's own commands (docs/backend/plan.md). The command
// cannot sit in the `commands` literal, which it reads, so init adds it. The body is the worker's.

func init() {
	commands["execute"] = bind(runExecute)
}

// runExecute runs the plan (the command's whole input) calling the core's commands, `execute`
// itself excluded, and returns its Outcome. A refused plan is a rule error with the plan package's
// words.
func runExecute(ruleset *data.Ruleset, input json.RawMessage) (plan.Outcome, error) {
	return plan.Outcome{}, errors.New("execute: not implemented")
}
