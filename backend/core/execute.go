package core

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
	"github.com/SETA1609/riftweave-core/backend/internal/plan"
	"github.com/SETA1609/riftweave-core/backend/internal/registry"
)

// BE_S32_09: `execute` runs a plan over the core's own commands (docs/backend/plan.md). The command
// cannot sit in the `commands` literal, which it reads, so init adds it.

// commandExecute is the command that runs a plan; a plan may not call it.
const commandExecute = "execute"

func init() {
	commands[commandExecute] = bind(runExecute)
}

// runExecute runs the plan (the command's whole input) calling the core's commands, `execute`
// itself excluded, and returns its Outcome. A refused plan is a rule error with the plan package's
// words.
func runExecute(ruleset *data.Ruleset, input json.RawMessage) (plan.Outcome, error) {
	return plan.Run(context.Background(), input, planFunctions(), callCommand(ruleset), plan.DefaultLimits)
}

// planFunctions is the table of functions a plan may call: every command but `execute`, with
// whether each mutates the held session.
func planFunctions() map[string]plan.Function {
	names := Commands()
	functions := make(map[string]plan.Function, len(names))
	for _, name := range names {
		if name == commandExecute {
			continue
		}
		functions[name] = plan.Function{Mutates: registry.Mutating(name)}
	}
	return functions
}

// callCommand runs one command with its handler on the ruleset, and answers its JSON result. A
// command that refuses fails its step with the refusal's words, and a panic in the handler fails it
// with the panic's words: a plan runs its steps in goroutines, where no other recover would catch it.
func callCommand(ruleset *data.Ruleset) plan.Caller {
	return func(_ context.Context, name string, input json.RawMessage) (result json.RawMessage, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				result, err = nil, fmt.Errorf("%s failed: %v", name, recovered)
			}
		}()
		handler, ok := commands[name]
		if !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownCommand, name)
		}
		output, err := handler(ruleset, input)
		if err != nil {
			return nil, err
		}
		return json.Marshal(output)
	}
}
