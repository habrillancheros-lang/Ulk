package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/izo/ulk/internal/installer"
)

func makeTestState() *installer.State {
	s := installer.NewState("5.0.0", "/home/user/.claude")
	s.SetEnabled("figma-skills", true)
	s.SetEnabled("swift-skills", true)
	s.SetEnabled("vps", false)
	return s
}

func TestRenderModuleTableContainsVersion(t *testing.T) {
	s := makeTestState()
	out := RenderModuleTable(s)
	// lipgloss renders ANSI codes, check for the version string content
	if !strings.Contains(out, "5.0.0") {
		t.Errorf("output should contain version 5.0.0, got:\n%s", out)
	}
}

func TestRenderModuleTableContainsAllKeys(t *testing.T) {
	s := makeTestState()
	out := RenderModuleTable(s)
	// Strip ANSI by checking plain text presence
	for _, m := range installer.All {
		if !strings.Contains(out, m.Key) {
			t.Errorf("output should contain module key %q", m.Key)
		}
	}
}

func TestRenderModuleTableEnabledDisabledCount(t *testing.T) {
	s := installer.NewState("5.0.0", "/tmp/.claude")
	// Enable exactly 3 modules
	for i, m := range installer.All {
		s.SetEnabled(m.Key, i < 3)
	}
	out := RenderModuleTable(s)
	if !strings.Contains(out, "3 enabled") {
		t.Errorf("expected '3 enabled' in output, got:\n%s", out)
	}
}

func TestRenderModuleTableDates(t *testing.T) {
	s := makeTestState()
	s.InstalledAt = time.Date(2026, 4, 26, 12, 0, 0, 0, time.UTC)
	s.UpdatedAt = time.Date(2026, 4, 26, 15, 30, 0, 0, time.UTC)
	out := RenderModuleTable(s)
	if !strings.Contains(out, "2026-04-26") {
		t.Errorf("output should contain date, got:\n%s", out)
	}
}

func TestRenderCheckResultPass(t *testing.T) {
	line := RenderCheckResult("Node.js", true, "v22.0.0")
	if !strings.Contains(line, "Node.js") {
		t.Errorf("check result should contain label")
	}
	if !strings.Contains(line, "v22.0.0") {
		t.Errorf("check result should contain detail")
	}
}

func TestRenderCheckResultFail(t *testing.T) {
	line := RenderCheckResult("Claude CLI", false, "")
	if !strings.Contains(line, "Claude CLI") {
		t.Errorf("check result should contain label even on failure")
	}
}

func TestRenderCheckResultNoDetail(t *testing.T) {
	line := RenderCheckResult("state.json", true, "")
	if !strings.Contains(line, "state.json") {
		t.Error("check result without detail should still contain label")
	}
}
