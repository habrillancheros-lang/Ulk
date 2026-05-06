package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/izo/ulk/internal/installer"
)

func defaultModules() map[string]bool {
	return installer.DefaultModules()
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func pressKey(m wizardModel, key string) wizardModel {
	u, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	return u.(wizardModel)
}

func pressSpecial(m wizardModel, t tea.KeyType) wizardModel {
	u, _ := m.Update(tea.KeyMsg{Type: t})
	return u.(wizardModel)
}

func advanceToSections(t *testing.T) wizardModel {
	t.Helper()
	m := newWizardModel(defaultModules())
	// cursor 1 = Avancé
	m = pressKey(m, "j")
	m = pressSpecial(m, tea.KeyEnter)
	if m.step != stepSections {
		t.Fatalf("expected stepSections, got %d", m.step)
	}
	return m
}

func advanceToConfirm(t *testing.T) wizardModel {
	t.Helper()
	m := newWizardModel(defaultModules())
	// Rapide → confirm directly
	m = pressSpecial(m, tea.KeyEnter)
	if m.step != stepConfirm {
		t.Fatalf("expected stepConfirm, got %d", m.step)
	}
	return m
}

// ── Initial state ─────────────────────────────────────────────────────────────

func TestWizardInitialState(t *testing.T) {
	m := newWizardModel(defaultModules())
	if m.step != stepProfile {
		t.Errorf("expected stepProfile, got %d", m.step)
	}
	if m.cursor != 0 {
		t.Error("cursor should start at 0")
	}
	if m.done || m.canceled {
		t.Error("model should not be done or canceled on init")
	}
	if len(m.sections) == 0 {
		t.Error("sections should not be empty")
	}
	if m.defaults == 0 {
		t.Error("defaults count should be > 0")
	}
}

func TestWizardInit(t *testing.T) {
	m := newWizardModel(defaultModules())
	if m.Init() != nil {
		t.Error("Init should return nil cmd")
	}
}

// ── Profile step ──────────────────────────────────────────────────────────────

func TestWizardProfileNavigationDown(t *testing.T) {
	m := newWizardModel(defaultModules())
	m = pressKey(m, "j")
	if m.cursor != 1 {
		t.Errorf("cursor after down: got %d, want 1", m.cursor)
	}
}

func TestWizardProfileNavigationUp(t *testing.T) {
	m := newWizardModel(defaultModules())
	m = pressKey(m, "j")
	m = pressKey(m, "k")
	if m.cursor != 0 {
		t.Errorf("cursor after up: got %d, want 0", m.cursor)
	}
}

func TestWizardProfileCursorClamp(t *testing.T) {
	m := newWizardModel(defaultModules())
	m = pressKey(m, "k") // up from 0 — should stay 0
	if m.cursor != 0 {
		t.Errorf("cursor should stay 0 at top, got %d", m.cursor)
	}
	m2 := newWizardModel(defaultModules())
	for i := 0; i < 10; i++ {
		m2 = pressKey(m2, "j")
	}
	if m2.cursor > 1 {
		t.Errorf("cursor should clamp at 1 (max profile options), got %d", m2.cursor)
	}
}

func TestWizardProfileRapideGoesToConfirm(t *testing.T) {
	m := newWizardModel(defaultModules())
	// cursor=0 = Rapide
	m = pressSpecial(m, tea.KeyEnter)
	if m.step != stepConfirm {
		t.Errorf("Rapide + Enter should go to stepConfirm, got %d", m.step)
	}
	if m.profile != profileRapide {
		t.Error("profile should be Rapide")
	}
}

func TestWizardProfileAvanceGoesToSections(t *testing.T) {
	m := newWizardModel(defaultModules())
	m = pressKey(m, "j") // cursor=1 = Avancé
	m = pressSpecial(m, tea.KeyEnter)
	if m.step != stepSections {
		t.Errorf("Avancé + Enter should go to stepSections, got %d", m.step)
	}
	if m.profile != profileAvance {
		t.Error("profile should be Avancé")
	}
}

func TestWizardQuitCancelsFromProfile(t *testing.T) {
	m := newWizardModel(defaultModules())
	m = pressKey(m, "q")
	if !m.canceled {
		t.Error("q should set canceled=true")
	}
}

// ── Sections step ─────────────────────────────────────────────────────────────

func TestWizardSectionsNavigation(t *testing.T) {
	m := advanceToSections(t)
	m = pressKey(m, "j")
	if m.cursor != 1 {
		t.Errorf("cursor after down: got %d, want 1", m.cursor)
	}
	m = pressKey(m, "k")
	if m.cursor != 0 {
		t.Errorf("cursor after up: got %d, want 0", m.cursor)
	}
}

func TestWizardSectionsCursorClamp(t *testing.T) {
	m := advanceToSections(t)
	m = pressKey(m, "k") // up from 0
	if m.cursor != 0 {
		t.Errorf("cursor should stay 0 at top, got %d", m.cursor)
	}
	for i := 0; i < len(m.sections)+5; i++ {
		m = pressKey(m, "j")
	}
	if m.cursor != len(m.sections)-1 {
		t.Errorf("cursor should clamp at %d, got %d", len(m.sections)-1, m.cursor)
	}
}

func TestWizardSectionsHomeEnd(t *testing.T) {
	m := advanceToSections(t)
	m = pressKey(m, "G")
	if m.cursor != len(m.sections)-1 {
		t.Errorf("G: got %d, want %d", m.cursor, len(m.sections)-1)
	}
	m = pressKey(m, "g")
	if m.cursor != 0 {
		t.Errorf("g: got %d, want 0", m.cursor)
	}
}

func TestWizardSectionsToggle(t *testing.T) {
	m := advanceToSections(t)
	before := m.sections[0].countOn

	// First toggle: if partial/all-off → all on; if all-on → all off
	m = pressKey(m, " ")
	sec := m.sections[0]
	if before < sec.total {
		// was not all-on → should now be all-on
		if sec.countOn != sec.total {
			t.Errorf("toggle should select all in section (was %d/%d), got %d", before, sec.total, sec.countOn)
		}
	} else {
		// was all-on → should now be all-off
		if sec.countOn != 0 {
			t.Errorf("toggle should deselect all in section, got %d", sec.countOn)
		}
	}
}

func TestWizardSectionsToggleAll(t *testing.T) {
	m := advanceToSections(t)
	// 'a' should enable all sections
	m = pressKey(m, "a")
	for _, sec := range m.sections {
		if sec.countOn != sec.total {
			t.Errorf("after 'a', section %q should be fully selected (%d/%d)", sec.group.title, sec.countOn, sec.total)
		}
	}
	// 'a' again should disable all
	m = pressKey(m, "a")
	for _, sec := range m.sections {
		if sec.countOn != 0 {
			t.Errorf("after second 'a', section %q should be deselected", sec.group.title)
		}
	}
}

func TestWizardSectionsEnterGoesToConfirm(t *testing.T) {
	m := advanceToSections(t)
	m = pressSpecial(m, tea.KeyEnter)
	if m.step != stepConfirm {
		t.Errorf("Enter in sections should go to stepConfirm, got %d", m.step)
	}
}

func TestWizardSectionsBackToProfile(t *testing.T) {
	m := advanceToSections(t)
	m = pressSpecial(m, tea.KeyLeft)
	if m.step != stepProfile {
		t.Errorf("← in sections should go back to stepProfile, got %d", m.step)
	}
}

func TestWizardQuitCancelsFromSections(t *testing.T) {
	m := advanceToSections(t)
	m = pressKey(m, "q")
	if !m.canceled {
		t.Error("q should set canceled=true in sections step")
	}
}

// ── Confirm step ──────────────────────────────────────────────────────────────

func TestWizardConfirmEnterSetssDone(t *testing.T) {
	m := advanceToConfirm(t)
	u, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 := u.(wizardModel)
	if !m2.done {
		t.Error("Enter in confirm should set done=true")
	}
	if m2.canceled {
		t.Error("Enter in confirm should not set canceled")
	}
	if cmd == nil {
		t.Error("Enter in confirm should return a tea.Cmd")
	}
}

func TestWizardConfirmRapideBackToProfile(t *testing.T) {
	m := advanceToConfirm(t)
	m = pressSpecial(m, tea.KeyLeft)
	if m.step != stepProfile {
		t.Errorf("← in confirm (Rapide) should go to stepProfile, got %d", m.step)
	}
}

func TestWizardConfirmAvanceBackToSections(t *testing.T) {
	m := advanceToSections(t)
	m = pressSpecial(m, tea.KeyEnter) // go to confirm
	m = pressSpecial(m, tea.KeyLeft)  // back
	if m.step != stepSections {
		t.Errorf("← in confirm (Avancé) should go to stepSections, got %d", m.step)
	}
}

func TestWizardQuitCancelsFromConfirm(t *testing.T) {
	m := advanceToConfirm(t)
	m = pressKey(m, "q")
	if !m.canceled {
		t.Error("q should set canceled=true in confirm step")
	}
}

// ── View ──────────────────────────────────────────────────────────────────────

func TestWizardViewNonEmpty(t *testing.T) {
	m := newWizardModel(defaultModules())
	for _, step := range []wizardStep{stepProfile, stepSections, stepConfirm} {
		m.step = step
		if m.cursor >= len(m.sections) {
			m.cursor = 0
		}
		v := m.View()
		if strings.TrimSpace(v) == "" {
			t.Errorf("View() should not be empty for step %d", step)
		}
	}
}

func TestWizardViewProfileContainsOptions(t *testing.T) {
	m := newWizardModel(defaultModules())
	v := m.View()
	if !strings.Contains(v, "Rapide") {
		t.Error("profile view should contain 'Rapide'")
	}
	if !strings.Contains(v, "Avancé") {
		t.Error("profile view should contain 'Avancé'")
	}
}

func TestWizardViewSectionsContainsAllSections(t *testing.T) {
	m := advanceToSections(t)
	v := m.View()
	for _, sec := range m.sections {
		if !strings.Contains(v, sec.group.title) {
			t.Errorf("sections view should contain %q", sec.group.title)
		}
	}
}

// ── Total selected ────────────────────────────────────────────────────────────

func TestWizardTotalSelected(t *testing.T) {
	m := newWizardModel(defaultModules())
	total := m.totalSelected()
	if total != m.defaults {
		t.Errorf("totalSelected after init: got %d, want %d (defaults)", total, m.defaults)
	}
}

// ── Groups ────────────────────────────────────────────────────────────────────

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
