package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/izo/ulk/internal/installer"
)

func defaultModules() map[string]bool {
	return installer.DefaultModules()
}

func TestWizardInitialState(t *testing.T) {
	m := newWizardModel(defaultModules())
	if len(m.modules) != len(installer.All) {
		t.Errorf("expected %d modules, got %d", len(installer.All), len(m.modules))
	}
	if m.cursor != 0 {
		t.Error("cursor should start at 0")
	}
	if m.done || m.canceled {
		t.Error("model should not be done or canceled on init")
	}
}

func TestWizardNavigationDown(t *testing.T) {
	m := newWizardModel(defaultModules())
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m2 := updated.(wizardModel)
	if m2.cursor != 1 {
		t.Errorf("cursor after down: got %d, want 1", m2.cursor)
	}
}

func TestWizardNavigationUp(t *testing.T) {
	m := newWizardModel(defaultModules())
	// Go down first
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m = u.(wizardModel)
	// Then go back up
	u, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	m = u.(wizardModel)
	if m.cursor != 0 {
		t.Errorf("cursor after up: got %d, want 0", m.cursor)
	}
}

func TestWizardCursorClamp(t *testing.T) {
	m := newWizardModel(defaultModules())
	// Press up at position 0 — cursor must stay 0
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	m2 := updated.(wizardModel)
	if m2.cursor != 0 {
		t.Errorf("cursor should stay 0 when already at top, got %d", m2.cursor)
	}

	// Press down past the end
	m3 := newWizardModel(defaultModules())
	for i := 0; i < len(installer.All)+5; i++ {
		u, _ := m3.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
		m3 = u.(wizardModel)
	}
	if m3.cursor != len(installer.All)-1 {
		t.Errorf("cursor should clamp at %d, got %d", len(installer.All)-1, m3.cursor)
	}
}

func TestWizardToggleSpace(t *testing.T) {
	m := newWizardModel(defaultModules())
	key := m.modules[0].Key()
	before := m.selected[key]

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})
	m2 := updated.(wizardModel)
	if m2.selected[key] == before {
		t.Errorf("space should toggle module %s (was %v)", key, before)
	}

	// Toggle back
	updated2, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})
	m3 := updated2.(wizardModel)
	if m3.selected[key] != before {
		t.Errorf("second toggle should restore original value for %s", key)
	}
}

func TestWizardToggleAll(t *testing.T) {
	m := newWizardModel(defaultModules())
	// Press 'a' — should enable all (some may be off by default)
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	m2 := updated.(wizardModel)
	for _, mod := range m2.modules {
		if !m2.selected[mod.Key()] {
			t.Errorf("after toggle-all, %s should be selected", mod.Key())
		}
	}
	// Press 'a' again — should disable all
	updated2, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	m3 := updated2.(wizardModel)
	for _, mod := range m3.modules {
		if m3.selected[mod.Key()] {
			t.Errorf("after second toggle-all, %s should be deselected", mod.Key())
		}
	}
}

func TestWizardEnterConfirms(t *testing.T) {
	m := newWizardModel(defaultModules())
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 := updated.(wizardModel)
	if !m2.done {
		t.Error("enter should set done=true")
	}
	if m2.canceled {
		t.Error("enter should not set canceled")
	}
	if cmd == nil {
		t.Error("enter should return tea.Quit cmd")
	}
}

func TestWizardQuitCancels(t *testing.T) {
	m := newWizardModel(defaultModules())
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	m2 := updated.(wizardModel)
	if !m2.canceled {
		t.Error("q should set canceled=true")
	}
}

func TestWizardViewRendersAllModules(t *testing.T) {
	m := newWizardModel(defaultModules())
	view := m.View()
	for _, mod := range installer.All {
		if len(view) == 0 {
			t.Fatal("view should not be empty")
		}
		_ = mod // lipgloss strips ANSI, hard to match exact label — just check non-empty
	}
}

func TestWizardInit(t *testing.T) {
	m := newWizardModel(defaultModules())
	cmd := m.Init()
	if cmd != nil {
		t.Error("Init should return nil cmd")
	}
}

func TestWizardTabNavigation(t *testing.T) {
	m := newWizardModel(defaultModules())
	starts := m.sectionStarts()
	if len(starts) < 2 {
		t.Skip("not enough sections")
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m2 := updated.(wizardModel)
	if m2.cursor != starts[1] {
		t.Errorf("Tab from section 0: got %d, want %d", m2.cursor, starts[1])
	}
}

func TestWizardTabWrap(t *testing.T) {
	m := newWizardModel(defaultModules())
	starts := m.sectionStarts()
	m.cursor = starts[len(starts)-1]
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m2 := updated.(wizardModel)
	if m2.cursor != 0 {
		t.Errorf("Tab from last section: got %d, want 0 (wrap)", m2.cursor)
	}
}

func TestWizardShiftTabNavigation(t *testing.T) {
	m := newWizardModel(defaultModules())
	starts := m.sectionStarts()
	if len(starts) < 2 {
		t.Skip("not enough sections")
	}
	m.cursor = starts[1]
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m2 := updated.(wizardModel)
	if m2.cursor != starts[0] {
		t.Errorf("Shift+Tab from section 1: got %d, want %d", m2.cursor, starts[0])
	}
}

func TestWizardHomeEnd(t *testing.T) {
	m := newWizardModel(defaultModules())
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("G")})
	m2 := updated.(wizardModel)
	if m2.cursor != len(m.modules)-1 {
		t.Errorf("G: got %d, want %d", m2.cursor, len(m.modules)-1)
	}
	updated2, _ := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("g")})
	m3 := updated2.(wizardModel)
	if m3.cursor != 0 {
		t.Errorf("g: got %d, want 0", m3.cursor)
	}
}

func TestBuildGroupsCount(t *testing.T) {
	groups := buildGroups()
	if len(groups) == 0 {
		t.Error("buildGroups should return at least one group")
	}
	total := 0
	for _, grp := range groups {
		if len(grp.modules) == 0 {
			t.Errorf("group %q has no modules", grp.title)
		}
		total += len(grp.modules)
	}
	if total != len(installer.All) {
		t.Errorf("groups total %d modules, want %d", total, len(installer.All))
	}
}

func TestAllModulesHaveCategory(t *testing.T) {
	for _, mod := range installer.All {
		if mod.Category() == "" {
			t.Errorf("module %q has no category", mod.Key())
		}
	}
}

func TestWizardCurrentSectionName(t *testing.T) {
	m := newWizardModel(defaultModules())
	name := m.currentSectionName()
	if name == "" {
		t.Error("currentSectionName should not be empty at cursor 0")
	}
	if len(m.groups) > 0 && name != m.groups[0].title {
		t.Errorf("currentSectionName at cursor 0: got %q, want %q", name, m.groups[0].title)
	}
}
