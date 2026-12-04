package main

import (
	"os/exec"
	"strings"
	"testing"
)

// The core stays pure: no adapter's package reaches backend/core or backend/internal. Moved here
// from play_test.go (QA_S23_04), since they test the core, not the terminal app.

func TestCharmStaysOutOfTheCore(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", "../../core", "../../internal/...").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	if strings.Contains(string(output), "charmbracelet") {
		t.Error("the core imports Charm")
	}
}

// TestTelemetryStaysOutOfTheCore keeps the core pure (APP-43, docs/backend/observability.md): the
// adapters observe the calls they make, and no OpenTelemetry package reaches the core or
// internal/.
func TestTelemetryStaysOutOfTheCore(t *testing.T) {
	output, err := exec.Command("go", "list", "-deps", "../../core", "../../internal/...").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	if strings.Contains(string(output), "go.opentelemetry.io") {
		t.Error("the core imports an OpenTelemetry package")
	}
}
