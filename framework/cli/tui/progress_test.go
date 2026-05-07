package tui

import (
	"strings"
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

func TestProgressModelSubStepAppendsAndUpdatesInPlace(t *testing.T) {
	m := NewProgressModel(2)
	updated, _ := m.Update(StepMsg{Step: "container-clis", Detail: ""})
	m1 := updated.(progressModel)

	// First sub-step: docker installing
	updated, _ = m1.Update(SubStepMsg{Tool: "docker", Status: SubStatusInstalling})
	m2 := updated.(progressModel)
	if len(m2.children) != 1 || m2.children[0].name != "docker" || m2.children[0].status != SubStatusInstalling {
		t.Fatalf("expected one installing child for docker, got %+v", m2.children)
	}

	// Same tool transitions to installed → in-place update, still one entry
	updated, _ = m2.Update(SubStepMsg{Tool: "docker", Status: SubStatusInstalled})
	m3 := updated.(progressModel)
	if len(m3.children) != 1 || m3.children[0].status != SubStatusInstalled {
		t.Fatalf("expected docker to flip to installed in place, got %+v", m3.children)
	}

	// New tool appends
	updated, _ = m3.Update(SubStepMsg{Tool: "lazydocker", Status: SubStatusFailed, Detail: "timeout"})
	m4 := updated.(progressModel)
	if len(m4.children) != 2 || m4.children[1].name != "lazydocker" || m4.children[1].detail != "timeout" {
		t.Fatalf("expected lazydocker failed entry appended, got %+v", m4.children)
	}

	// Next StepMsg captures the children into history and resets the slice
	updated, _ = m4.Update(StepMsg{Step: "next-bundle", Detail: ""})
	m5 := updated.(progressModel)
	if len(m5.history) != 1 || len(m5.history[0].children) != 2 {
		t.Fatalf("expected previous step to be archived with 2 children, got history=%+v", m5.history)
	}
	if len(m5.children) != 0 {
		t.Fatalf("expected children to reset on new step, got %+v", m5.children)
	}
}

func TestBuildToolRecapEmpty(t *testing.T) {
	if got := buildToolRecap(nil); got != "" {
		t.Errorf("expected empty recap for nil tools, got %q", got)
	}
}

func TestBuildToolRecapGroupsByStatus(t *testing.T) {
	tools := []ToolOutcome{
		{Bundle: "container-clis", Tool: "docker", Status: "installed"},
		{Bundle: "container-clis", Tool: "k9s", Status: "skipped", Detail: "already present"},
		{Bundle: "container-clis", Tool: "lazydocker", Status: "failed", Detail: "timeout after 5m0s"},
		{Bundle: "design-clis", Tool: "imagemagick", Status: "installed"},
	}
	got := buildToolRecap(tools)
	for _, want := range []string{
		"Outils CLI",
		"installed (2)",
		"docker",
		"imagemagick",
		"skipped",
		"k9s",
		"failed    (1)",
		"lazydocker",
		"timeout after 5m0s",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("recap missing %q\nfull recap:\n%s", want, got)
		}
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
