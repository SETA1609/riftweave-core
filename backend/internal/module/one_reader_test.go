package module

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// BE_S24_10: no other backend file (the module build tool, internal/build, aside) scans for manifests or compares a module's id: the registry is the one reader.

func backendSources(t *testing.T) map[string]string {
	t.Helper()
	var sources = map[string]string{}
	err := filepath.WalkDir(filepath.Join("..", ".."), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == "node_modules" || entry.Name() == ".git") {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		sources[filepath.ToSlash(path)] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return sources
}

func TestOnlyTheRegistryReadsModuleManifests(t *testing.T) {
	for path, source := range backendSources(t) {
		if strings.Contains(source, `manifest.json"`) && !strings.HasPrefix(path, "../../internal/module/") && !strings.HasPrefix(path, "../../internal/build/") {
			t.Errorf("%s names manifest.json: it reads a manifest of its own", path)
		}
	}
}

func TestNoLoaderComparesAModuleIDToDecideWhatToLoad(t *testing.T) {
	for path, source := range backendSources(t) {
		if strings.Contains(source, "manifest.Identifier ==") || strings.Contains(source, "module.ID ==") {
			t.Errorf("%s compares a module id", path)
		}
	}
}
