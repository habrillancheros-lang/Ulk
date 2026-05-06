package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestProgressModelInit(t *testing.T) {
	m := NewProgressModel(5)
	if m.total != 5 {
		t.Errorf("total: got %d, want 5", m.total)
	}
	if m.Init() == nil {
		t.Error("Init should return a spinner tick cmd")
	}
}

func TestProgressModelStep(t *testing.T) {
	m := NewProgressModel(3)
	updated, _ := m.Update(StepMsg{Step: "Copying agents", Detail: "ulk-bruce.md"})
	m2 := updated.(progressModel)
	if m2.current != 1 {
		t.Errorf("current after step: got %d, want 1", m2.current)
	}
	if m2.step != "Copying agents" {
		t.Errorf("step: got %q", m2.step)
	}
	if m2.detail != "ulk-bruce.md" {
		t.Errorf("detail: got %q", m2.detail)
	}
}

func TestProgressModelDone(t *testing.T) {
	m := NewProgressModel(3)
	updated, _ := m.Update(DoneMsg{Summary: "3 agents installed"})
	m2 := updated.(progressModel)
	if !m2.done {
		t.Error("DoneMsg should set done=true")
	}
	if m2.summary != "3 agents installed" {
		t.Errorf("summary: got %q", m2.summary)
	}
	// done view shows full bar + history; summary is stored in model, not in view
	if m2.summary != "3 agents installed" {
		t.Errorf("summary: got %q, want %q", m2.summary, "3 agents installed")
	}
}

func TestProgressModelView(t *testing.T) {
	m := NewProgressModel(4)
	m.Update(StepMsg{Step: "Installing", Detail: "skills"})
	m2, _ := m.Update(StepMsg{Step: "Installing", Detail: "skills"})
	view := m2.(progressModel).View()
	if view == "" {
		t.Error("view should not be empty")
	}
}

func TestProgressModelCtrlC(t *testing.T) {
	m := NewProgressModel(5)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Error("ctrl+c should return quit cmd")
	}
}

func TestProgressPrinter(t *testing.T) {
	p := NewProgressPrinter(4)
	if p.total != 4 {
		t.Errorf("total: got %d, want 4", p.total)
	}
	if p.current != 0 {
		t.Errorf("current: got %d, want 0", p.current)
	}
	// Step advances the counter (output goes to stdout, just verify no panic)
	p.Step("test step", "detail")
	if p.current != 1 {
		t.Errorf("current after Step: got %d, want 1", p.current)
	}
	p.Step("step 2", "")
	if p.current != 2 {
		t.Errorf("current after 2nd Step: got %d, want 2", p.current)
	}
}
