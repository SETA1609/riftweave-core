package registry

import (
	"fmt"
	"io/fs"

	"github.com/SETA1609/riftweave-core/backend/contract"
)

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

// The two listed tools' names (BE_S32_10).
const (
	nameSearch  = "search"
	nameExecute = "execute"
)

// The descriptions of the two listed tools: they teach the loop (search, read the schema, then
// execute a plan). Each listed entry, its schema included, stays under 1024 bytes.
const (
	searchDescription  = "Find the functions this server runs. pattern is a regular expression matched against each function's name, summary, and input fields (e.g. \"arena|profile\"); detail is names or full (full adds each input schema). Match a function first, then read its schema (detail full), then call it through `execute`."
	executeDescription = "Run a plan: {\"steps\":[{\"id\",\"call\",\"input\",\"needs\"}],\"return\":[ids]}. A {\"$ref\":\"id.result.path\"} in an input passes one step's result to another. Three steps: a=f; b=g needs a, input {\"$ref\":\"a.result.x\"}; c=h needs b; return c."
)

// listedTool is one listed tool's name, description, and hints; its schema comes from the contract.
type listedTool struct {
	name        string
	description string
	annotations Annotations
}

// listedTools are the two tools an agent sees, in order.
var listedTools = []listedTool{
	{nameSearch, searchDescription, Annotations{ReadOnlyHint: true}},
	{nameExecute, executeDescription, Annotations{ConsequentialHint: true}},
}

// Listed are the two tools an agent sees, `search` then `execute`, with the descriptions that
// teach the loop (BE_S32_10) and standalone input schemas. shared is ruleset/schemas/schema.json.
func Listed(shared []byte) ([]Definition, error) {
	pool, err := DefinitionPool(shared)
	if err != nil {
		return nil, err
	}
	var listed = make([]Definition, 0, len(listedTools))
	for _, tool := range listedTools {
		content, err := fs.ReadFile(contract.Files, tool.name+contractSuffix)
		if err != nil {
			return nil, fmt.Errorf("contract for %s: %w", tool.name, err)
		}
		entry, err := ReadEntry(tool.name, content, pool)
		if err != nil {
			return nil, fmt.Errorf("contract for %s: %w", tool.name, err)
		}
		// The schema's own top-level description repeats the tool's description; dropping it keeps
		// each listed entry under 1024 bytes (BE_S32_03).
		delete(entry.InputSchema, "description")
		listed = append(listed, Definition{Name: tool.name, Description: tool.description, InputSchema: entry.InputSchema, Annotations: tool.annotations})
	}
	return listed, nil
}
