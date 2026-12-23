package module

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// BE_S24_10: one registry that discovers, orders, and filters every module.

func manifest(id string, requires ...string) *fstest.MapFile {
	var list = "[]"
	if len(requires) > 0 {
		list = `["` + strings.Join(requires, `","`) + `"]`
	}
	return &fstest.MapFile{Data: []byte(`{"id":"` + id + `","version":"1.2.3","requires":` + list + `,"extends":{"collections":["rows"]},"data":["data/rows.json"],"schemas":["s.json"],"overrides":["core:x/y"]}`)}
}

func ids(modules []Module) []string {
	var result []string
	for _, found := range modules {
		result = append(result, found.ID)
	}
	return result
}

func TestParseReadsEveryFieldTheBackendUses(t *testing.T) {
	parsed, err := Parse(manifest("a", "b").Data)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.ID != "a" || parsed.Version != "1.2.3" || !slices.Equal(parsed.Requires, []string{"b"}) ||
		!slices.Equal(parsed.Data, []string{"data/rows.json"}) || !slices.Equal(parsed.Schemas, []string{"s.json"}) ||
		!slices.Equal(parsed.Overrides, []string{"core:x/y"}) || !slices.Equal(parsed.Extends.Collections, []string{"rows"}) {
		t.Errorf("manifest %+v", parsed)
	}
	for _, bad := range []string{``, `{`, `{"version":"1.0.0"}`, `[]`} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestModulesComeAfterWhatTheyRequireThenByID(t *testing.T) {
	root := fstest.MapFS{
		"z/manifest.json": manifest("z"),
		"c/manifest.json": manifest("c", "z", "b"),
		"b/manifest.json": manifest("b"),
		"a/manifest.json": manifest("a", "c"),
		"d/notes.txt":     &fstest.MapFile{Data: []byte("not a module")},
	}
	registry, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(registry.Modules()); !slices.Equal(got, []string{"b", "z", "c", "a"}) {
		t.Errorf("order %v", got)
	}
}

func TestAModuleKnowsItsDirectoryAndItsFiles(t *testing.T) {
	root := fstest.MapFS{"faction_dir/manifest.json": manifest("factions"), "faction_dir/data/rows.json": &fstest.MapFile{Data: []byte(`{"rows":[]}`)}}
	registry, err := Discover(root)
	if err != nil || len(registry.Modules()) != 1 {
		t.Fatalf("%v %v", registry, err)
	}
	found := registry.Modules()[0]
	if found.Directory != "faction_dir" {
		t.Errorf("directory %q", found.Directory)
	}
	if content, err := fs.ReadFile(found.Files, "data/rows.json"); err != nil || string(content) != `{"rows":[]}` {
		t.Errorf("files: %q %v", content, err)
	}
	if got := FileSystems(registry.Modules()); len(got) != 1 {
		t.Errorf("file systems %d", len(got))
	}
}

func TestADiscoveryRefusesWhatCannotLoad(t *testing.T) {
	var cases = map[string]struct {
		root fstest.MapFS
		want string
	}{
		"a missing requirement": {fstest.MapFS{"b/manifest.json": manifest("b", "a")}, `module "b" requires "a", which is not installed`},
		"a cycle":               {fstest.MapFS{"a/manifest.json": manifest("a", "b"), "b/manifest.json": manifest("b", "a")}, "modules require each other: a -> b -> a"},
		"a repeated id":         {fstest.MapFS{"x/manifest.json": manifest("a"), "y/manifest.json": manifest("a")}, `module id "a" is in both x and y`},
		"a broken manifest":     {fstest.MapFS{"x/manifest.json": &fstest.MapFile{Data: []byte("{")}}, "x/manifest.json"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Discover(test.root); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("error %v, want it to contain %q", err, test.want)
			}
		})
	}
}

func TestAnEmptyRootHasNoModules(t *testing.T) {
	registry, err := Discover(fstest.MapFS{})
	if err != nil || len(registry.Modules()) != 0 {
		t.Errorf("%v %v", registry, err)
	}
}

func TestEnabledKeepsTheOrderAndRefusesWhatIsNotEnabled(t *testing.T) {
	registry, err := Discover(fstest.MapFS{"a/manifest.json": manifest("a"), "b/manifest.json": manifest("b", "a"), "c/manifest.json": manifest("c")})
	if err != nil {
		t.Fatal(err)
	}
	all, err := registry.Enabled(nil)
	if err != nil || !slices.Equal(ids(all), []string{"a", "c", "b"}) {
		t.Errorf("nil enables every module: %v %v", ids(all), err)
	}
	some, err := registry.Enabled([]string{"b", "a"})
	if err != nil || !slices.Equal(ids(some), []string{"a", "b"}) {
		t.Errorf("enabled %v %v", ids(some), err)
	}
	none, err := registry.Enabled([]string{})
	if err != nil || len(none) != 0 {
		t.Errorf("an empty list enables none: %v %v", ids(none), err)
	}
	if _, err := registry.Enabled([]string{"b"}); err == nil || !strings.Contains(err.Error(), `module "b" requires "a", which is not enabled`) {
		t.Errorf("a requirement left out: %v", err)
	}
	if _, err := registry.Enabled([]string{"z"}); err == nil || !strings.Contains(err.Error(), `module "z" is not installed`) {
		t.Errorf("an unknown id: %v", err)
	}
}

func TestTheRepositorysModulesDiscoverAndKeepTheirManifests(t *testing.T) {
	registry, err := Discover(os.DirFS(filepath.Join("..", "..", "..", "ruleset", "modules")))
	if err != nil {
		t.Fatal(err)
	}
	var found = ids(registry.Modules())
	slices.Sort(found)
	if !slices.Equal(found, []string{"example_campaign", "example_module", "factions", "wuxing"}) {
		t.Errorf("modules %v", found)
	}
	for _, found := range registry.Modules() {
		if found.Version == "" || len(found.Data) == 0 || found.Files == nil {
			t.Errorf("%s: %+v", found.ID, found.Manifest)
		}
	}
}
