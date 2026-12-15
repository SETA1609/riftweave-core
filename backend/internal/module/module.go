// Package module is the one registry of the ruleset's modules (BE_S24_10, docs/modules/module-system.md):
// it finds each module once, parses its manifest once, orders them by what they require, and says
// which are enabled. It holds no rule.
package module

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// ManifestFile is the name of the manifest every module directory holds.
const ManifestFile = "manifest.json"

// Manifest is the part of a module's manifest.json the backend reads.
type Manifest struct {
	ID        string   `json:"id"`
	Version   string   `json:"version"`
	Requires  []string `json:"requires"`
	Data      []string `json:"data"`
	Schemas   []string `json:"schemas"`
	Overrides []string `json:"overrides"`
	Extends   struct {
		Collections []string `json:"collections"`
	} `json:"extends"`
}

// Module is a found module: its manifest, the directory it was found in, and its files.
type Module struct {
	Manifest
	Directory string
	Files     fs.FS
}

// Registry is every module found under one directory, in `requires` order.
type Registry struct {
	modules []Module
}

// Parse reads a manifest.json.
func Parse(content []byte) (Manifest, error) {
	var manifest Manifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		return Manifest{}, err
	}
	if manifest.ID == "" {
		return Manifest{}, errors.New("the manifest has no id")
	}
	return manifest, nil
}

// Discover finds every directory of root that holds a manifest.json, parses each once, refuses a
// repeated id, a `requires` that names no module, and a cycle, and orders the modules so a module
// comes after the ones it requires (ties by id). A directory with no manifest is not a module.
// A root that does not exist holds no modules.
func Discover(root fs.FS) (*Registry, error) {
	entries, err := fs.ReadDir(root, ".")
	if errors.Is(err, fs.ErrNotExist) {
		return &Registry{}, nil
	}
	if err != nil {
		return nil, err
	}
	var modules []Module
	var directories = map[string]string{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		found, ok, err := readModule(root, entry.Name())
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if first, repeated := directories[found.ID]; repeated {
			return nil, fmt.Errorf("module id %q is in both %s and %s", found.ID, first, found.Directory)
		}
		directories[found.ID] = found.Directory
		modules = append(modules, found)
	}
	if err := checkRequires(modules); err != nil {
		return nil, err
	}
	ordered, err := order(modules)
	if err != nil {
		return nil, err
	}
	return &Registry{modules: ordered}, nil
}

// readModule reads the module in one directory of root; ok is false when the directory holds no manifest.
func readModule(root fs.FS, directory string) (found Module, ok bool, err error) {
	content, err := fs.ReadFile(root, path.Join(directory, ManifestFile))
	if errors.Is(err, fs.ErrNotExist) {
		return Module{}, false, nil
	}
	if err != nil {
		return Module{}, false, err
	}
	manifest, err := Parse(content)
	if err != nil {
		return Module{}, false, fmt.Errorf("%s/%s: %w", directory, ManifestFile, err)
	}
	files, err := fs.Sub(root, directory)
	if err != nil {
		return Module{}, false, err
	}
	return Module{Manifest: manifest, Directory: directory, Files: files}, true, nil
}

// checkRequires refuses a module that requires a module which is not installed.
func checkRequires(modules []Module) error {
	var installed = map[string]bool{}
	for _, found := range modules {
		installed[found.ID] = true
	}
	for _, found := range modules {
		for _, required := range found.Requires {
			if !installed[required] {
				return fmt.Errorf("module %q requires %q, which is not installed", found.ID, required)
			}
		}
	}
	return nil
}

// order sorts the modules so each comes after what it requires. It goes in rounds: every module whose
// requirements are all done is ready, and a round takes the ready ones by id, smallest first. Modules
// left over when a round finds none ready are on a cycle or behind one.
func order(modules []Module) ([]Module, error) {
	var pending = map[string]Module{}
	for _, found := range modules {
		pending[found.ID] = found
	}
	var done = map[string]bool{}
	var result []Module
	for len(pending) > 0 {
		ready := readyIDs(pending, done)
		if len(ready) == 0 {
			return nil, cycleError(pending)
		}
		for _, id := range ready {
			result = append(result, pending[id])
			done[id] = true
			delete(pending, id)
		}
	}
	return result, nil
}

// readyIDs is the sorted ids of the pending modules whose requirements are all done.
func readyIDs(pending map[string]Module, done map[string]bool) []string {
	var ready []string
	for id, candidate := range pending {
		if !slices.ContainsFunc(candidate.Requires, func(required string) bool { return !done[required] }) {
			ready = append(ready, id)
		}
	}
	slices.Sort(ready)
	return ready
}

// cycleError walks the requirements of the pending modules from the smallest id, following the
// smallest requirement still pending, until an id repeats; the ids from the repeat are the cycle.
func cycleError(pending map[string]Module) error {
	var start string
	for id := range pending {
		if start == "" || id < start {
			start = id
		}
	}
	var walk = []string{start}
	var position = map[string]int{start: 0}
	for current := start; ; {
		next := smallestPendingRequirement(pending[current], pending)
		if at, repeated := position[next]; repeated {
			cycle := append(slices.Clone(walk[at:]), next)
			return fmt.Errorf("modules require each other: %s", strings.Join(cycle, " -> "))
		}
		position[next] = len(walk)
		walk = append(walk, next)
		current = next
	}
}

// smallestPendingRequirement is the smallest id among the requirements of found that are still pending.
func smallestPendingRequirement(found Module, pending map[string]Module) string {
	var best string
	for _, required := range found.Requires {
		if _, waiting := pending[required]; waiting && (best == "" || required < best) {
			best = required
		}
	}
	return best
}

// Modules is every module, in order.
func (registry *Registry) Modules() []Module {
	return registry.modules
}

// Enabled is the modules whose ids are listed, in order; a nil list enables every module. An id that
// names no module, and a module whose `requires` is not enabled, are errors that say so.
func (registry *Registry) Enabled(ids []string) ([]Module, error) {
	if ids == nil {
		return registry.modules, nil
	}
	var enabled = map[string]bool{}
	for _, id := range ids {
		if !slices.ContainsFunc(registry.modules, func(found Module) bool { return found.ID == id }) {
			return nil, fmt.Errorf("module %q is not installed", id)
		}
		enabled[id] = true
	}
	var result []Module
	for _, found := range registry.modules {
		if !enabled[found.ID] {
			continue
		}
		for _, required := range found.Requires {
			if !enabled[required] {
				return nil, fmt.Errorf("module %q requires %q, which is not enabled", found.ID, required)
			}
		}
		result = append(result, found)
	}
	return result, nil
}

// FileSystems is the files of each module, in order, as data.Load takes them.
func FileSystems(modules []Module) []fs.FS {
	var files = make([]fs.FS, 0, len(modules))
	for _, found := range modules {
		files = append(files, found.Files)
	}
	return files
}
