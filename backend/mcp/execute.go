package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/internal/plan"
	"github.com/SETA1609/riftweave-core/backend/internal/registry"
)

// BE_S32_10: `execute` runs a plan over this server's own function table, every tool but `execute`
// (docs/backend/plan.md). A plan step calls a function through Server.call, so the session, arena,
// profile and monster functions work inside a plan as they do alone.

// toolExecute is the one tool that runs plans; a plan may not call it.
const toolExecute = "execute"

// unknownToolHint is the pointer an unlisted name gets: the functions are found with search, then run
// through execute.
const unknownToolHint = "use `search` to find it, then `execute`"

// execute runs the plan the arguments are, and answers its Outcome. A refused plan is the error, with
// the plan package's words.
func (server *Server) execute(raw json.RawMessage) ([]byte, error) {
	outcome, err := plan.Run(context.Background(), raw, server.planFunctions(), server.caller(), plan.DefaultLimits)
	if err != nil {
		return nil, err
	}
	return json.Marshal(outcome)
}

// planFunctions is the table a plan may call: every tool but execute, with whether each mutates.
func (server *Server) planFunctions() map[string]plan.Function {
	functions := make(map[string]plan.Function, len(server.tools))
	for _, tool := range server.tools {
		if tool.Name != toolExecute {
			functions[tool.Name] = plan.Function{Mutates: registry.Mutating(tool.Name)}
		}
	}
	return functions
}

// caller runs one step's function with its input (the step's JSON object) through call, one at a
// time: the held session is shared, so no two calls run together, even the ones a plan runs in one
// wave. A step the function refuses fails with the refusal's words.
func (server *Server) caller() plan.Caller {
	return func(ctx context.Context, name string, input json.RawMessage) (json.RawMessage, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var arguments map[string]json.RawMessage
		if err := json.Unmarshal(input, &arguments); err != nil {
			return nil, fmt.Errorf("%w: %v", core.ErrInput, err)
		}
		server.mu.Lock()
		defer server.mu.Unlock()
		output, err := server.callSafely(name, input, arguments)
		if err != nil {
			return nil, refusalWords(output, err)
		}
		return output, nil
	}
}

// refusalWords is the error a step fails with: a rule refusal's `error` text from its JSON output when
// it has one, else the Go error's text.
func refusalWords(output []byte, err error) error {
	if !errors.Is(err, core.ErrRule) {
		return err
	}
	var refusal struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(output, &refusal) == nil && refusal.Error != "" {
		return errors.New(refusal.Error)
	}
	return err
}

// unknownTool is the invalidParams message for a name that is not listed.
func unknownTool(name string) string {
	return fmt.Sprintf("unknown tool %q: %s", name, unknownToolHint)
}
