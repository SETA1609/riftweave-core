// Package module is the one registry of the ruleset's modules (BE_S24_10, docs/modules/module-system.md):
// it finds each module once, parses its manifest once, orders them by what they require, and says
// which are enabled. It holds no rule.
package module

import (
	"errors"
	"io/fs"
)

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
	return Manifest{}, errors.New("not implemented")
}

// Discover finds every directory of root that holds a manifest.json, parses each once, refuses a
// repeated id, a `requires` that names no module, and a cycle, and orders the modules so a module
// comes after the ones it requires (ties by id). A directory with no manifest is not a module.
func Discover(root fs.FS) (*Registry, error) {
	return nil, errors.New("not implemented")
}

// Modules is every module, in order.
func (registry *Registry) Modules() []Module {
	return nil
}

// Enabled is the modules whose ids are listed, in order; a nil list enables every module. An id that
// names no module, and a module whose `requires` is not enabled, are errors that say so.
func (registry *Registry) Enabled(ids []string) ([]Module, error) {
	return nil, errors.New("not implemented")
}

// FileSystems is the files of each module, in order, as data.Load takes them.
func FileSystems(modules []Module) []fs.FS {
	return nil
}
