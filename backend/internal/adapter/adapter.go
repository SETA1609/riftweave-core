// Package adapter holds what the adapters share: where the ruleset lives on disk, and how a
// contract $ref is rewritten for the document a target writes (docs/backend/api.md#openapi,
// docs/backend/mcp.md). It parses nothing and holds no rule.
package adapter

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// RulesetPrefix names the components a shared schema's definitions get in a target document.
const RulesetPrefix = "ruleset_"

// RulesetDirectory is the --data flag, else RIFTWEAVE_DATA, else the first ruleset/data from the
// current directory upward (docs/backend/cli.md).
func RulesetDirectory(dataFlag string, getenv func(string) string) (string, error) {
	if dataFlag != "" {
		return dataFlag, nil
	}
	if fromEnvironment := getenv("RIFTWEAVE_DATA"); fromEnvironment != "" {
		return fromEnvironment, nil
	}
	directory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		var candidate string = filepath.Join(directory, "ruleset", "data")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, nil
		}
		var parent string = filepath.Dir(directory)
		if parent == directory {
			return "", errors.New("no ruleset/data found; pass --data <dir> or set RIFTWEAVE_DATA")
		}
		directory = parent
	}
}

// Retarget rewrites a contract $ref into a target document. output is the target's prefix for a
// component or definition (`#/components/schemas/` for OpenAPI, `#/$defs/` for MCP), local is the
// prefix a `#/definitions/` ref gets in the file it came from. It reports false when the
// reference points at neither the contract's common file nor schema.json.
func Retarget(reference, local, output string) (string, bool) {
	for _, rule := range []struct{ prefix, into string }{
		{"common.json#/definitions/", ""},
		{"../../ruleset/schemas/schema.json#/definitions/", RulesetPrefix},
		{"schema.json#/definitions/", RulesetPrefix},
		{"#/definitions/", local},
	} {
		if name, found := strings.CutPrefix(reference, rule.prefix); found {
			return output + rule.into + name, true
		}
	}
	return "", false
}
