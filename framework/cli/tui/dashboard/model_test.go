package dashboard

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestTabNavigation(t *testing.T) {
	m := New()
	m.loading = false
	m.snap = &Snapshot{
		Status: statusJSON{Installed: true, Version: "test", Agents: 90, Skills: 5},
	}

	next := func(m Model, key string) Model {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		return updated.(Model)
	}

	// tab forward
	m2 := next(m, "l")
	if m2.tab != tabModules {
		t.Fatalf("expected tabModules after l, got %d", m2.tab)
	}

	// tab backward
	m3 := next(m2, "h")
	if m3.tab != tabOverview {
		t.Fatalf("expected tabOverview after h, got %d", m3.tab)
	}

	// direct number
	m4 := next(m, "3")
	if m4.tab != tabCLIs {
		t.Fatalf("expected tabCLIs after 3, got %d", m4.tab)
	}
}

func TestViewNoSnap(t *testing.T) {
	m := New()
	m.loading = false
	m.err = "ulk not installed"
	view := m.View()
	if view == "" {
		t.Fatal("expected non-empty error view")
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[string]bool{"beta": true, "alpha": true, "gamma": false}
	enabled := sortedKeys(m, true)
	if len(enabled) != 2 {
		t.Fatalf("expected 2 enabled, got %d", len(enabled))
	}
	if enabled[0] != "alpha" {
		t.Fatalf("expected alpha first, got %s", enabled[0])
	}
}

func TestHTMLGeneration(t *testing.T) {
	snap := &Snapshot{
		Status: statusJSON{
			Installed: true, Version: "test",
			Agents: 5, Skills: 3, Commands: 10,
			Modules: map[string]bool{"vps": true, "teams": false},
		},
	}
	html, err := renderHTML(snap)
	if err != nil {
		t.Fatalf("renderHTML error: %v", err)
	}
	for _, want := range []string{"ulk dashboard", "Modules", "CLIs", "vps", "teams"} {
		if !containsStr(html, want) {
			t.Errorf("HTML missing expected string %q", want)
		}
	}
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && func() bool {
		for i := 0; i <= len(s)-len(sub); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	}())
}
