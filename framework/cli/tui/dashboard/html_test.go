package dashboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/izo/ulk/internal/backlog"
)

// TestWriteHTMLReportIntegration exercises the full render+write path of the
// HTML export with a mocked snapshot (no `ulk` binary exec) into t.TempDir().
func TestWriteHTMLReportIntegration(t *testing.T) {
	snap := &Snapshot{
		Status: statusJSON{
			Installed: true, Version: "6.6.0",
			Agents: 77, Skills: 21, Commands: 90,
			Modules: map[string]bool{"vps": true, "agent-teams": false},
		},
		CLIs:   []cliEntry{{Cmd: "gh", Name: "GitHub CLI", Priority: "required", Installed: true, Version: "gh 2.0"}},
		MCPs:   []mcpEntry{{Name: "figma", Transport: "http"}},
		Skills: []string{"context-audit", "symbols"},
		Agents: []agentEntry{
			{Number: "25", Name: "bruce", Category: "orchestrators", Model: "opus", Invocation: "/ulk:bruce"},
		},
		Backlog: &backlogInfo{
			DocMode: backlog.ModeFaru,
			Total:   2,
			Counts:  map[string]int{"todo": 1, "wip": 1},
			Open: []backlog.Card{
				{Dir: "2026-06-10-task-tui", Title: "TUI phase 2", Type: "task", Status: "todo", Priority: "high", Created: "2026-06-10"},
				{Dir: "2026-06-09-feat-x", Title: "Feature X", Type: "feature", Status: "wip", Priority: "medium", Created: "2026-06-09"},
			},
		},
	}

	outPath := filepath.Join(t.TempDir(), "dashboard.html")
	written, err := writeHTMLReport(snap, outPath)
	if err != nil {
		t.Fatalf("writeHTMLReport: %v", err)
	}
	if written != outPath {
		t.Errorf("written path = %q, want %q", written, outPath)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("report file not written: %v", err)
	}
	html := string(data)

	for _, want := range []string{
		"ulk dashboard",
		// Sections
		"Modules", "CLIs", "MCPs", "Skills", "Agents", "Backlog",
		// Section content
		"vps", "agent-teams", "gh", "figma", "context-audit", "bruce",
		// Backlog content (J7)
		"TUI phase 2", "Feature X", "todo", "wip", "faru",
		// Self-contained styling
		"<style>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("HTML report missing %q", want)
		}
	}
}

// TestWriteHTMLReportObsidianBacklog locks the legacy-mode message in the export.
func TestWriteHTMLReportObsidianBacklog(t *testing.T) {
	snap := &Snapshot{
		Status:  statusJSON{Installed: true, Version: "test"},
		Backlog: &backlogInfo{DocMode: backlog.ModeObsidian},
	}
	outPath := filepath.Join(t.TempDir(), "obsidian.html")
	if _, err := writeHTMLReport(snap, outPath); err != nil {
		t.Fatalf("writeHTMLReport: %v", err)
	}
	data, _ := os.ReadFile(outPath)
	if !strings.Contains(string(data), "mode obsidian — voir docs/todo.md") {
		t.Errorf("obsidian backlog message missing from HTML export")
	}
}
