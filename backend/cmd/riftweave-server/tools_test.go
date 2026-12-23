package main

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/SETA1609/riftweave-core/backend/core"
	"github.com/SETA1609/riftweave-core/backend/mcp"
)

// BE_S32_03: the page gets the same two tool definitions as the stdio MCP server, and `search`
// answers the same over both for the functions the core serves.

func stdio(t *testing.T) *mcp.Server {
	t.Helper()
	opened, err := core.Open(filepath.Join(repo, "ruleset", "data"))
	if err != nil {
		t.Fatal(err)
	}
	served, err := mcp.New(opened.Run, filepath.Join(repo, "ruleset", "schemas", "schema.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	return served
}

func stdioCall(t *testing.T, served *mcp.Server, method string, params any) map[string]any {
	t.Helper()
	request, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	var response map[string]any
	if err := json.Unmarshal(served.Handle(request), &response); err != nil {
		t.Fatal(err)
	}
	return response["result"].(map[string]any)
}

func TestThePageGetsTheToolDefinitionsTheStdioServerListsAndNothingElse(t *testing.T) {
	status, body := call(t, server(t), "GET", "/v1/tools", nil)
	if status != 200 {
		t.Fatalf("GET /v1/tools: %d %v", status, body)
	}
	page, ok := body["tools"].([]any)
	if !ok || len(page) != 2 {
		t.Fatalf("the page's tools: %v", body)
	}
	listed := stdioCall(t, stdio(t), "tools/list", map[string]any{})["tools"].([]any)
	if !reflect.DeepEqual(page, listed) {
		pageJSON, _ := json.Marshal(page)
		listedJSON, _ := json.Marshal(listed)
		t.Errorf("page %s\nstdio %s", pageJSON, listedJSON)
	}
	if page[0].(map[string]any)["name"] != "search" || page[1].(map[string]any)["name"] != "execute" {
		t.Errorf("order: %v", page)
	}
}

func TestSearchAnswersTheSameOverHTTPAndOverStdio(t *testing.T) {
	for _, pattern := range []string{"^derived$", "^arena$", "creation"} {
		input := map[string]any{"pattern": pattern, "detail": "full"}
		encoded, _ := json.Marshal(input)
		status, page := call(t, server(t), "POST", "/v1/commands/search", encoded)
		if status != 200 {
			t.Fatalf("%s: %d %v", pattern, status, page)
		}
		result := stdioCall(t, stdio(t), "tools/call", map[string]any{"name": "search", "arguments": input})
		var stdioAnswer map[string]any
		text := result["content"].([]any)[0].(map[string]any)["text"].(string)
		if err := json.Unmarshal([]byte(text), &stdioAnswer); err != nil {
			t.Fatal(err)
		}
		// The stdio server also searches the adapter's functions; keep the contract's own.
		stdioMatches := byName(stdioAnswer["matches"].([]any))
		for _, match := range page["matches"].([]any) {
			name := match.(map[string]any)["name"].(string)
			if !reflect.DeepEqual(stdioMatches[name], match) {
				t.Errorf("%s over %q:\n http  %v\n stdio %v", name, pattern, match, stdioMatches[name])
			}
		}
		if len(page["matches"].([]any)) == 0 {
			t.Errorf("%q found nothing over HTTP", pattern)
		}
	}
}

func byName(matches []any) map[string]any {
	named := map[string]any{}
	for _, match := range matches {
		named[match.(map[string]any)["name"].(string)] = match
	}
	return named
}
