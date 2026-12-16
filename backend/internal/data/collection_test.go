package data

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// The cases of ruleset/tests/fixtures/collections/cases.json, shared with Python (DE_S02_08).
type collectionCase struct {
	Name     string   `json:"name"`
	Array    string   `json:"array"`
	Identity string   `json:"identity"`
	Replaces []string `json:"replaces"`
	Files    []struct {
		Name    string          `json:"name"`
		Wrapper json.RawMessage `json:"wrapper"`
	} `json:"files"`
	Expect struct {
		Keys   []string `json:"keys"`
		Labels []string `json:"labels"`
		Error  string   `json:"error"`
	} `json:"expect"`
}

func TestTheSharedCollectionCases(t *testing.T) {
	content, err := os.ReadFile("../../../ruleset/tests/fixtures/collections/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []collectionCase
	if err := json.Unmarshal(content, &cases); err != nil || len(cases) < 15 {
		t.Fatalf("cases: %d, %v", len(cases), err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var files []CollectionFile
			for _, file := range c.Files {
				files = append(files, CollectionFile{Name: file.Name, Content: file.Wrapper})
			}
			var replaces map[string]bool = map[string]bool{}
			for _, key := range c.Replaces {
				replaces[key] = true
			}
			identity := c.Identity
			if identity == "" {
				identity = "key"
			}
			rows, err := MergeCollection(files, c.Array, identity, replaces)
			if c.Expect.Error != "" {
				if err == nil || err.Error() != c.Expect.Error {
					t.Fatalf("error %v, want %q", err, c.Expect.Error)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var keys, labels []string = []string{}, []string{}
			for _, raw := range rows {
				var row map[string]any
				if err := json.Unmarshal(raw, &row); err != nil {
					t.Fatal(err)
				}
				keys = append(keys, row[identity].(string))
				if label, ok := row["label"].(string); ok {
					labels = append(labels, label)
				}
			}
			if strings.Join(keys, ",") != strings.Join(c.Expect.Keys, ",") {
				t.Errorf("keys %v, want %v", keys, c.Expect.Keys)
			}
			if c.Expect.Labels != nil && strings.Join(labels, ",") != strings.Join(c.Expect.Labels, ",") {
				t.Errorf("labels %v, want %v", labels, c.Expect.Labels)
			}
		})
	}
}

func TestCollectionFilesAreTheJSONFilesOfOneDirectoryByName(t *testing.T) {
	var files fstest.MapFS = fstest.MapFS{
		"things/b.json":       {Data: []byte(`{}`)},
		"things/a.json":       {Data: []byte(`{}`)},
		"things/.hidden.json": {Data: []byte(`{}`)},
		"things/readme.md":    {Data: []byte(`x`)},
		"things/bases/z.json": {Data: []byte(`{}`)},
		"other/c.json":        {Data: []byte(`{}`)},
	}
	names, err := collectionFiles(files, "things")
	if err != nil || strings.Join(names, ",") != "things/a.json,things/b.json" {
		t.Errorf("names %v, %v", names, err)
	}
	if names, err := collectionFiles(files, "nothing"); err != nil || len(names) != 0 {
		t.Errorf("a missing directory: %v, %v", names, err)
	}
}
