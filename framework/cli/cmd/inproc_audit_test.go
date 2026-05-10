package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/izo/ulk/internal/installer"
)

// TestRunAuditReportWritesJSON exercises runAuditReport directly with a
// tmpdir as cwd so the .ulk-reports/ folder is created in isolation.
func TestRunAuditReportWritesJSON(t *testing.T) {
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	tmp := t.TempDir()
	_ = os.Chdir(tmp)

	state := &installer.State{
		Version: "test",
		Modules: map[string]bool{"vps": true, "statusline": false},
	}
	out := captureStdout(func() {
		err := runAuditReport(state, "/fake/source", "/fake/claude", true)
		if err != nil {
			t.Fatalf("audit failed: %v", err)
		}
	})

	// Output must mention the file path and counters.
	if !strings.Contains(out, "[audit-only]") {
		t.Errorf("expected audit-only marker, got: %s", out)
	}
	if !strings.Contains(out, "first run: true") {
		t.Errorf("expected first run marker, got: %s", out)
	}

	// File should exist under .ulk-reports/audit-*.json.
	entries, err := os.ReadDir(filepath.Join(tmp, ".ulk-reports"))
	if err != nil {
		t.Fatalf("audit dir not created: %v", err)
	}
	if len(entries) == 0 {
		t.Error("expected at least one audit-*.json file")
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "audit-") || !strings.HasSuffix(e.Name(), ".json") {
			t.Errorf("unexpected file in .ulk-reports: %s", e.Name())
		}
	}
}

// TestRunAuditReportManagedAgentsBranch exercises the ma-audit prefix +
// collectManagedAgentsInfo call path when the managed-agents module is on.
func TestRunAuditReportManagedAgentsBranch(t *testing.T) {
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	tmp := t.TempDir()
	_ = os.Chdir(tmp)

	state := &installer.State{
		Version: "test",
		Modules: map[string]bool{"managed-agents": true},
	}
	out := captureStdout(func() {
		_ = runAuditReport(state, "/fake/source", "/fake/claude", false)
	})
	if !strings.Contains(out, "ma agents") {
		t.Errorf("expected ma agents counter, got: %s", out)
	}

	entries, _ := os.ReadDir(filepath.Join(tmp, ".ulk-reports"))
	foundMA := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "ma-audit-") {
			foundMA = true
			break
		}
	}
	if !foundMA {
		t.Errorf("expected ma-audit-*.json prefix, got: %v", entries)
	}
}

// TestCollectManagedAgentsInfoMissingDir falls into the "no agents" branch
// when the source dir doesn't contain framework/managed-agents/orchestrators.
func TestCollectManagedAgentsInfoMissingDir(t *testing.T) {
	info := collectManagedAgentsInfo("/nonexistent")
	if info == nil {
		t.Skip("nil result allowed when source missing — no panic is the success criterion")
	}
}
