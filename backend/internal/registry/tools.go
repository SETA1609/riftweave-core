package registry

import "errors"

// Annotations are the hints a tool carries for the agent and the page that offers it (WebMCP,
// docs/decisions/FE_S32_02_webmcp-spec-spike.md): a read-only tool changes nothing, and a
// consequential one may change what a person saved, so the page asks first.
type Annotations struct {
	ReadOnlyHint      bool `json:"readOnlyHint,omitempty"`
	ConsequentialHint bool `json:"consequentialHint,omitempty"`
}

// Definition is one tool as the stdio MCP server lists it and the page registers it
// (BE_S32_03): the same value for both, built from the contract.
type Definition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations Annotations    `json:"annotations"`
}

// Listed are the two tools an agent sees, `search` then `execute`, with the descriptions that
// teach the loop (BE_S32_10) and standalone input schemas. shared is ruleset/schemas/schema.json.
func Listed(shared []byte) ([]Definition, error) {
	return nil, errors.New("registry.Listed is not implemented")
}
