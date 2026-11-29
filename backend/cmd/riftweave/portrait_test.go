package main

import (
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/contract"
)

// The portrait (BE_S08_19, docs/backend/files.md#the-portrait): an optional image on a character
// file's sync fields, at most 256 KiB, that travels with the file and counts as a change.

// onePixel is a 1×1 PNG.
const onePixel = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

// syncedWith writes the synced fixture with its sync fields changed, and returns its path.
func syncedWith(t *testing.T, change func(character map[string]any)) string {
	t.Helper()
	content, err := os.ReadFile(syncedFixture)
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]any
	if err := json.Unmarshal(content, &file); err != nil {
		t.Fatal(err)
	}
	change(file["character"].(map[string]any))
	written, _ := json.Marshal(file)
	var path string = filepath.Join(t.TempDir(), "character.riftweave.json")
	if err := os.WriteFile(path, written, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func portrait(mediaType, data string) map[string]any {
	return map[string]any{"media_type": mediaType, "data": data}
}

// TestACharacterFileCarriesAPortrait imports a file with a portrait, keeps it through show and
// duplicate, and refuses one too large or of another kind with the field named.
func TestACharacterFileCarriesAPortrait(t *testing.T) {
	var player device = newDevice(t)
	var withPortrait string = syncedWith(t, func(character map[string]any) { character["portrait"] = portrait("image/png", onePixel) })
	var added map[string]any = reportOf(t, player.must("characters", "import", withPortrait))
	var character = added["character"].(map[string]any)
	if kept, _ := character["portrait"].(map[string]any); added["outcome"] != "added" || kept["data"] != onePixel {
		t.Fatalf("import with a portrait: %v", added)
	}
	var id string = character["id"].(string)
	var shown map[string]any = reportOf(t, player.must("characters", "show", id))
	if kept, _ := shown["character"].(map[string]any)["portrait"].(map[string]any); kept["media_type"] != "image/png" {
		t.Errorf("show drops the portrait: %v", shown["character"])
	}
	var copied map[string]any = reportOf(t, player.must("characters", "duplicate", id))
	if copied["portrait"] == nil {
		t.Errorf("duplicate drops the portrait: %v", copied)
	}

	// The same revision with another portrait is a change the sync rule sees.
	var changed string = syncedWith(t, func(character map[string]any) {
		character["portrait"] = portrait("image/webp", base64.StdEncoding.EncodeToString([]byte("another image")))
	})
	if code, _, stderr := player.run("", "characters", "import", changed); code != exitRule || !strings.Contains(stderr, "diverged") {
		t.Errorf("a changed portrait at the same revision: %d %s", code, stderr)
	}

	var tooLarge string = syncedWith(t, func(character map[string]any) {
		character["portrait"] = portrait("image/png", base64.StdEncoding.EncodeToString(make([]byte, 256*1024+1)))
	})
	if code, _, stderr := newDevice(t).run("", "characters", "import", tooLarge); code != exitInput || !strings.Contains(stderr, "portrait.data") {
		t.Errorf("a portrait over 256 KiB: %d %s", code, stderr)
	}
	var otherKind string = syncedWith(t, func(character map[string]any) { character["portrait"] = portrait("image/gif", onePixel) })
	if code, _, stderr := newDevice(t).run("", "characters", "import", otherKind); code != exitInput || !strings.Contains(stderr, "portrait.media_type") {
		t.Errorf("a portrait of another media type: %d %s", code, stderr)
	}
	var notBase64 string = syncedWith(t, func(character map[string]any) { character["portrait"] = portrait("image/png", "not base64!") })
	if code, _, stderr := newDevice(t).run("", "characters", "import", notBase64); code != exitInput || !strings.Contains(stderr, "portrait.data") {
		t.Errorf("a portrait that is not base64: %d %s", code, stderr)
	}
}

// TestThePortraitIsInTheContract is common.json#/definitions/character/properties/portrait, optional.
func TestThePortraitIsInTheContract(t *testing.T) {
	content, err := fs.ReadFile(contract.Files, "common.json")
	if err != nil {
		t.Fatal(err)
	}
	var common struct {
		Definitions map[string]json.RawMessage `json:"definitions"`
	}
	if err := json.Unmarshal(content, &common); err != nil {
		t.Fatal(err)
	}
	var character struct {
		Required   []string `json:"required"`
		Properties map[string]struct {
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(common.Definitions["character"], &character); err != nil {
		t.Fatal(err)
	}
	var shape, ok = character.Properties["portrait"]
	if !ok || len(shape.Properties) != 2 || shape.Properties["media_type"] == nil || shape.Properties["data"] == nil {
		t.Fatalf("no portrait with media_type and data: %+v", character.Properties["portrait"])
	}
	for _, required := range character.Required {
		if required == "portrait" {
			t.Error("the portrait is required; it is optional")
		}
	}
}
