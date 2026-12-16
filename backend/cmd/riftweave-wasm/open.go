package main

import (
	"io/fs"

	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/internal/module"
)

// openRuleset opens the core from a tree that holds ruleset/data, ruleset/modules, and
// ruleset/schemas: the files scripts/build-wasm.sh embeds, or the repository in a test. The
// schemas let the author command check a draft in the page (BE_S09_01).
func openRuleset(root fs.FS) (*core.Core, error) {
	data, err := fs.Sub(root, "ruleset/data")
	if err != nil {
		return nil, err
	}
	schemas, err := fs.Sub(root, "ruleset/schemas")
	if err != nil {
		return nil, err
	}
	moduleRoot, err := fs.Sub(root, "ruleset/modules")
	if err != nil {
		return nil, err
	}
	registry, err := module.Discover(moduleRoot)
	if err != nil {
		return nil, err
	}
	return core.NewWithSchemas(data, schemas, module.FileSystems(registry.Modules())...)
}
