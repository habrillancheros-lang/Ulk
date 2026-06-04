package dashboard

import (
	"testing"
	"time"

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

	// direct key 6 → agents tab
	m5 := next(m, "6")
	if m5.tab != tabAgents {
		t.Fatalf("expected tabAgents after 6, got %d", m5.tab)
	}
}

func TestAgentsTab(t *testing.T) {
	agents := []agentEntry{
		{Number: "25", Name: "bruce", Category: "orchestrators", Model: "opus", Invocation: `/ulk:bruce or "bruce"`},
		{Number: "01", Name: "shuri", Category: "docs", Model: "sonnet", Invocation: "/ulk:shuri"},
		{Number: "00", Name: "godspeed", Category: "session", Model: "haiku", Invocation: "/ulk:godspeed"},
	}
	snap := &Snapshot{
		Status: statusJSON{Installed: true, Version: "test"},
		Agents: agents,
	}

	// render with cursor on first agent, height 24, no filter
	view := renderAgents(snap, 0, 24, "")
	if !containsStr(view, "bruce") {
		t.Error("expected bruce in agents view")
	}
	if !containsStr(view, "shuri") {
		t.Error("expected shuri in agents view")
	}
	if !containsStr(view, "opus") {
		t.Error("expected model in agents view")
	}

	// empty registry → fallback message
	empty := renderAgents(&Snapshot{}, 0, 24, "")
	if !containsStr(empty, "Registry not found") {
		t.Error("expected fallback message for empty agents")
	}
}

func TestMaxCursor(t *testing.T) {
	m := New()
	m.loading = false
	m.snap = &Snapshot{
		Status: statusJSON{Installed: true},
		Skills: []string{"skill-a", "skill-b"},
		Agents: []agentEntry{
			{Name: "bruce"}, {Name: "shuri"}, {Name: "godspeed"},
		},
	}

	m.tab = tabSkills
	if m.maxCursor() != 1 {
		t.Fatalf("expected maxCursor 1 for 2 skills, got %d", m.maxCursor())
	}

	m.tab = tabAgents
	if m.maxCursor() != 2 {
		t.Fatalf("expected maxCursor 2 for 3 agents, got %d", m.maxCursor())
	}

	// down key respects bound
	next := func(mm Model, key string) Model {
		updated, _ := mm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		return updated.(Model)
	}
	m2 := next(next(next(next(m, "j"), "j"), "j"), "j") // press j 4 times
	if m2.cursor > 2 {
		t.Fatalf("cursor should be capped at 2, got %d", m2.cursor)
	}
}

func TestFiltering(t *testing.T) {
	// CLIs
	clis := []cliEntry{
		{Cmd: "gh", Name: "GitHub CLI", Priority: "required", Installed: true},
		{Cmd: "rtk", Name: "RTK", Priority: "required", Installed: false},
		{Cmd: "pandoc", Name: "Pandoc", Priority: "required", Installed: true},
	}
	got := filteredCLIs(clis, "rt")
	if len(got) != 1 || got[0].Cmd != "rtk" {
		t.Fatalf("filteredCLIs: expected [rtk], got %v", got)
	}
	if len(filteredCLIs(clis, "")) != 3 {
		t.Fatal("empty query should return all")
	}

	// Skills
	skills := []string{"figma-use", "swift-pro", "figma-code-connect"}
	fs := filteredSkills(skills, "figma")
	if len(fs) != 2 {
		t.Fatalf("filteredSkills: expected 2 figma skills, got %d", len(fs))
	}

	// Agents
	agents := []agentEntry{
		{Name: "bruce", Category: "orchestrators", Description: "banner masterpiece", Invocation: `/ulk:bruce`},
		{Name: "shuri", Category: "docs", Description: "documentation pipeline", Invocation: "/ulk:shuri"},
		{Name: "godspeed", Category: "session", Description: "diagnostic", Invocation: "/ulk:godspeed"},
	}
	fa := filteredAgents(agents, "doc")
	if len(fa) != 1 || fa[0].Name != "shuri" {
		t.Fatalf("filteredAgents: expected [shuri], got %v", fa)
	}
	fa2 := filteredAgents(agents, "ULK")
	if len(fa2) != 3 {
		t.Fatal("case-insensitive: all agents have /ulk: in invocation")
	}
}

func TestFilterStateKeyHandling(t *testing.T) {
	m := New()
	m.loading = false
	m.tab = tabAgents
	m.snap = &Snapshot{
		Status: statusJSON{Installed: true},
		Agents: []agentEntry{
			{Name: "bruce", Invocation: `/ulk:bruce`},
			{Name: "shuri", Invocation: "/ulk:shuri"},
		},
	}

	press := func(mm Model, key string) Model {
		updated, _ := mm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		return updated.(Model)
	}
	pressSpecial := func(mm Model, t tea.KeyType) Model {
		updated, _ := mm.Update(tea.KeyMsg{Type: t})
		return updated.(Model)
	}

	// activate filter with /
	m2 := press(m, "/")
	if !m2.filter.active {
		t.Fatal("/ should activate filter")
	}

	// type query
	m3 := press(press(m2, "b"), "r")
	if m3.filter.query != "br" {
		t.Fatalf("expected query 'br', got %q", m3.filter.query)
	}

	// backspace
	m4 := pressSpecial(m3, tea.KeyBackspace)
	if m4.filter.query != "b" {
		t.Fatalf("expected query 'b' after backspace, got %q", m4.filter.query)
	}

	// enter closes bar but keeps query
	m5 := pressSpecial(m4, tea.KeyEnter)
	if m5.filter.active {
		t.Fatal("Enter should close filter bar")
	}
	if m5.filter.query != "b" {
		t.Fatal("Enter should preserve query")
	}

	// esc clears everything
	m6 := pressSpecial(m5, tea.KeyEsc)
	if m6.filter.query != "" || m6.filter.active {
		t.Fatal("Esc should clear filter")
	}
}

func TestRefreshInterval(t *testing.T) {
	t.Setenv("ULK_DASHBOARD_REFRESH", "")
	if refreshInterval() != 30*time.Second {
		t.Fatal("expected 30s default")
	}
	t.Setenv("ULK_DASHBOARD_REFRESH", "1m")
	if refreshInterval() != time.Minute {
		t.Fatal("expected 1m from env")
	}
	t.Setenv("ULK_DASHBOARD_REFRESH", "0")
	if refreshInterval() != 0 {
		t.Fatal("expected 0 (disabled) for '0'")
	}
	t.Setenv("ULK_DASHBOARD_REFRESH", "invalid")
	if refreshInterval() != 0 {
		t.Fatal("expected 0 (disabled) for invalid value")
	}
}

func TestExtractAgentNumber(t *testing.T) {
	cases := [][2]string{
		{"agents/orchestrators/18-blackemperor.md", "18"},
		{"agents/session/08-2b3.md", "08"},
		{"agents/docs/01-shuri.md", "01"},
	}
	for _, c := range cases {
		got := extractAgentNumber(c[0])
		if got != c[1] {
			t.Errorf("extractAgentNumber(%q) = %q, want %q", c[0], got, c[1])
		}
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
	cache := &updateCache{
		Ulk: &updateStatus{HasUpdate: true, Current: "5.0.0", Latest: "5.1.0"},
		CLIs: map[string]*updateStatus{
			"gh": {HasUpdate: true, Current: "2.0.0", Latest: "2.1.0"},
		},
	}
	snap := &Snapshot{
		Status: statusJSON{
			Installed: true, Version: "test",
			Agents: 5, Skills: 3, Commands: 10,
			Modules: map[string]bool{"vps": true, "teams": false},
		},
		Skills: []string{"figma-use", "swift-pro"},
		Agents: []agentEntry{
			{Number: "25", Name: "bruce", Category: "orchestrators", Model: "opus", Invocation: `/ulk:bruce`},
			{Number: "00", Name: "godspeed", Category: "session", Model: "haiku", Invocation: "/ulk:godspeed"},
		},
		Cache: cache,
	}
	html, err := renderHTML(snap)
	if err != nil {
		t.Fatalf("renderHTML error: %v", err)
	}
	for _, want := range []string{
		"ulk dashboard", "Modules", "CLIs", "vps", "teams",
		// Skills section
		"figma-use", "swift-pro",
		// Agents section
		"bruce", "godspeed", "orchestrators", "haiku",
		// Update badges
		"5.1.0",
	} {
		if !containsStr(html, want) {
			t.Errorf("HTML missing expected string %q", want)
		}
	}
}

func TestToggleModule(t *testing.T) {
	m := New()
	m.loading = false
	m.tab = tabModules
	m.snap = &Snapshot{
		Status: statusJSON{
			Installed: true,
			Modules:   map[string]bool{"swift-skills": true, "figma-skills": false},
		},
	}

	// cursor 0 = first enabled module (swift-skills, sorted)
	m.cursor = 0
	m2, _ := m.handleToggle()
	mm := m2.(Model)
	if mm.confirm == nil {
		t.Fatal("expected confirm dialog after t on enabled module")
	}
	if mm.confirm.kind != confirmToggleOff {
		t.Errorf("expected confirmToggleOff, got %v", mm.confirm.kind)
	}
	if mm.confirm.target != "swift-skills" {
		t.Errorf("expected target swift-skills, got %s", mm.confirm.target)
	}
	if len(mm.confirm.cmd) != 5 || mm.confirm.cmd[4] != "off" {
		t.Errorf("unexpected cmd: %v", mm.confirm.cmd)
	}

	// cursor 1 = first disabled module (figma-skills, sorted)
	m.cursor = 1
	m3, _ := m.handleToggle()
	mm3 := m3.(Model)
	if mm3.confirm == nil {
		t.Fatal("expected confirm dialog after t on disabled module")
	}
	if mm3.confirm.kind != confirmToggleOn {
		t.Errorf("expected confirmToggleOn, got %v", mm3.confirm.kind)
	}
	if mm3.confirm.cmd[4] != "on" {
		t.Errorf("expected cmd 'on', got %s", mm3.confirm.cmd[4])
	}

	// t on non-modules tab = no-op
	m.tab = tabCLIs
	m4, _ := m.handleToggle()
	mm4 := m4.(Model)
	if mm4.confirm != nil {
		t.Error("handleToggle should be no-op outside tabModules")
	}
}

func TestToggleModuleMaxCursor(t *testing.T) {
	m := New()
	m.loading = false
	m.tab = tabModules
	m.snap = &Snapshot{
		Status: statusJSON{
			Modules: map[string]bool{"swift-skills": true, "figma-skills": false, "addy-skills": false},
		},
	}
	max := m.maxCursor()
	if max != 2 { // 1 enabled + 2 disabled = 3 items, max index = 2
		t.Errorf("expected maxCursor=2, got %d", max)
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
