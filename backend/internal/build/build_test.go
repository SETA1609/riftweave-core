package build

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/SETA1609/riftweave-core/backend/internal/data"
)

var repo string = filepath.Join("..", "..", "..")

func loaded(t *testing.T, modules ...fs.FS) *data.Ruleset {
	t.Helper()
	ruleset, err := data.Load(os.DirFS(filepath.Join(repo, "ruleset", "data")), modules...)
	if err != nil {
		t.Fatal(err)
	}
	return ruleset
}

func coreRow(t *testing.T, ruleset *data.Ruleset, key string) Plan {
	t.Helper()
	rows, err := Rows(ruleset)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Plan.Key == key {
			return row.Plan
		}
	}
	t.Fatalf("no core build %q", key)
	return Plan{}
}

func TestPage(t *testing.T) {
	ruleset := loaded(t)
	for key, want := range map[string]string{
		"shield_bearer":    "docs/modules/builds/melee.md#shield-bearer",
		"two_handed":       "docs/modules/builds/melee.md#two-handed-fighter",
		"magic_swordsman":  "docs/modules/builds/hybrids.md#magic-swordsman",
		"arcane_trickster": "docs/modules/builds/hybrids.md#arcane-trickster",
	} {
		plan := coreRow(t, ruleset, key)
		if got := Page(&plan); got != want {
			t.Errorf("%s: page %q, want %q", key, got, want)
		}
	}
}

func TestRowsReadsCoreThenModules(t *testing.T) {
	plain := loaded(t)
	fencer := coreRow(t, plain, "fencer")
	fencer.Key = "mod_fencer"
	encoded, err := json.Marshal(map[string][]Plan{"builds": {fencer}})
	if err != nil {
		t.Fatal(err)
	}
	module := fstest.MapFS{
		"manifest.json":    {Data: []byte(`{"id": "buildmod", "version": "1.0.0", "data": ["data/builds.json"]}`)},
		"data/builds.json": {Data: encoded},
	}
	ruleset := loaded(t, module)
	rows, err := Rows(ruleset)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 13 {
		t.Fatalf("%d rows, want 12 core and 1 module", len(rows))
	}
	for _, row := range rows[:12] {
		if row.From != FromCore {
			t.Errorf("%s from %q, want core", row.Plan.Key, row.From)
		}
	}
	if rows[0].Plan.Key != "shield_bearer" || rows[12].Plan.Key != "mod_fencer" || rows[12].From != "buildmod" {
		t.Errorf("order or source wrong: first %q, last %q from %q", rows[0].Plan.Key, rows[12].Plan.Key, rows[12].From)
	}
	subPath := "fencer"
	answer, err := Run(ruleset, Input{Operation: OperationList, SubPath: &subPath})
	if err != nil {
		t.Fatal(err)
	}
	listed := answer.(List).Builds
	if len(listed) != 2 || listed[1].Build.Key != "mod_fencer" || listed[1].Page != "" || listed[1].Problems == nil || len(listed[1].Problems) != 0 {
		t.Errorf("sub_path fencer lists %+v", listed)
	}
}

func TestUnknownOperation(t *testing.T) {
	_, err := Run(loaded(t), Input{Operation: Operation("respec")})
	if err == nil || err.Error() != `build operation "respec" is not defined` {
		t.Errorf("error %v", err)
	}
}

func TestEveryCoreBuildIsLegal(t *testing.T) {
	ruleset := loaded(t)
	rows, err := Rows(ruleset)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 12 {
		t.Fatalf("%d core builds, want 12", len(rows))
	}
	for _, row := range rows {
		problems, err := Check(ruleset, &row.Plan)
		if err != nil || problems == nil || len(problems) != 0 {
			t.Errorf("%s: problems %v, error %v", row.Plan.Key, problems, err)
		}
	}
}
