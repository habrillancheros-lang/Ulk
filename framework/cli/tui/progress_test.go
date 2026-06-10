package tui

import (
	"bytes"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/izo/ulk/internal/installer"
)

func TestProgressModelInit(t *testing.T) {
	m := NewProgressModel(5, nil)
	if m.total != 5 {
		t.Errorf("total: got %d, want 5", m.total)
	}
	if m.Init() == nil {
		t.Error("Init should return a spinner tick cmd")
	}
}

func TestProgressModelStep(t *testing.T) {
	m := NewProgressModel(3, nil)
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
	m := NewProgressModel(3, nil)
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
	m := NewProgressModel(4, nil)
	m.Update(StepMsg{Step: "Installing", Detail: "skills"})
	m2, _ := m.Update(StepMsg{Step: "Installing", Detail: "skills"})
	view := m2.(progressModel).View()
	if view == "" {
		t.Error("view should not be empty")
	}
}

func TestProgressModelCtrlC(t *testing.T) {
	m := NewProgressModel(5, nil)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Error("ctrl+c should return quit cmd")
	}
}

func TestProgressModelSubStepAppendsAndUpdatesInPlace(t *testing.T) {
	m := NewProgressModel(2, nil)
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
		"installés   (2)",
		"docker",
		"imagemagick",
		"déjà là",
		"k9s",
		"échecs      (1)",
		"lazydocker",
		"timeout after 5m0s",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("recap missing %q\nfull recap:\n%s", want, got)
		}
	}
}

func TestProgressPrinter(t *testing.T) {
	p := NewProgressPrinter(4, nil)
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

// TestProgressPrinterStepShowsPosition (D5): the printed line carries the
// `current/total` position before the bar.
func TestProgressPrinterStepShowsPosition(t *testing.T) {
	out := captureStdout(t, func() {
		p := NewProgressPrinter(5, nil)
		p.Step("agents", "87 fichiers")
		p.Step("skills", "")
	})
	for _, want := range []string{"1/5", "2/5"} {
		if !strings.Contains(out, want) {
			t.Errorf("printer output missing position %q:\n%s", want, out)
		}
	}
}

// TestProgressModelViewShowsPosition (D5): the TUI bar is prefixed by the
// `current/total` position.
func TestProgressModelViewShowsPosition(t *testing.T) {
	m := NewProgressModel(5, nil)
	updated, _ := m.Update(StepMsg{Step: "agents"})
	updated, _ = updated.(progressModel).Update(StepMsg{Step: "skills"})
	view := updated.(progressModel).View()
	if !strings.Contains(view, "2/5") {
		t.Errorf("progress view missing 2/5 position:\n%s", view)
	}
}

// ── Pedagogy surfacing (J3) ───────────────────────────────────────────────────

// TestProgressModelStepShowsWhy is the J3 lock: a StepMsg whose Step matches a
// known pedagogy key must surface that module's Why in View().
func TestProgressModelStepShowsWhy(t *testing.T) {
	ped := map[string]installer.Pedagogy{
		"hue": {Why: "Génère un design system complet à partir d'une marque."},
	}
	m := NewProgressModel(3, ped)
	updated, _ := m.Update(StepMsg{Step: "hue", Detail: "1 skill"})
	view := updated.(progressModel).View()
	if !strings.Contains(view, "Génère un design system complet à partir d'une marque.") {
		t.Errorf("View() should contain the module Why\nfull view:\n%s", view)
	}
}

// TestProgressModelUnknownStepNoWhy: a StepMsg with no matching pedagogy entry
// (e.g. an installer-level step like "Agents") degrades to no didactic line.
func TestProgressModelUnknownStepNoWhy(t *testing.T) {
	ped := map[string]installer.Pedagogy{
		"hue": {Why: "Génère un design system."},
	}
	m := NewProgressModel(3, ped)
	updated, _ := m.Update(StepMsg{Step: "Agents", Detail: "87 commandes"})
	m2 := updated.(progressModel)
	if m2.why != "" {
		t.Errorf("unknown step should carry no Why, got %q", m2.why)
	}
}

// TestProgressModelDisplayFloorParksNextStep verifies the ≥1.2s display floor:
// while a Why is inside its floor window, a following StepMsg is parked and
// only applied when pedagogyFloorMsg fires.
func TestProgressModelDisplayFloorParksNextStep(t *testing.T) {
	ped := map[string]installer.Pedagogy{
		"hue":  {Why: "Premier module."},
		"faru": {Why: "Second module."},
	}
	m := NewProgressModel(3, ped)

	// First step starts the floor timer.
	updated, cmd := m.Update(StepMsg{Step: "hue", Detail: ""})
	m1 := updated.(progressModel)
	if cmd == nil {
		t.Fatal("a step with a Why should start a floor-timer cmd")
	}
	if !m1.floorActive {
		t.Fatal("floor should be active after a step with a Why")
	}

	// Second step arrives during the floor → parked, current step unchanged.
	updated, _ = m1.Update(StepMsg{Step: "faru", Detail: ""})
	m2 := updated.(progressModel)
	if m2.step != "hue" {
		t.Errorf("step should still be 'hue' during the floor, got %q", m2.step)
	}
	if m2.pending == nil || m2.pending.Step != "faru" {
		t.Fatalf("'faru' should be parked as pending, got %+v", m2.pending)
	}

	// Floor elapses → parked step is applied.
	updated, _ = m2.Update(pedagogyFloorMsg{})
	m3 := updated.(progressModel)
	if m3.step != "faru" {
		t.Errorf("after floor elapsed step should be 'faru', got %q", m3.step)
	}
	if m3.why != "Second module." {
		t.Errorf("why should follow the released step, got %q", m3.why)
	}
	if m3.pending != nil {
		t.Error("pending should be cleared after release")
	}
	// 'hue' must have been archived into history when 'faru' was applied.
	if len(m3.history) != 1 || m3.history[0].name != "hue" {
		t.Errorf("'hue' should be in history, got %+v", m3.history)
	}
}

// TestProgressModelDoneFlushesPendingStep: DoneMsg arriving while a step is
// parked behind the floor must still archive that step into history.
func TestProgressModelDoneFlushesPendingStep(t *testing.T) {
	ped := map[string]installer.Pedagogy{
		"hue":  {Why: "Premier module."},
		"faru": {Why: "Second module."},
	}
	m := NewProgressModel(2, ped)
	updated, _ := m.Update(StepMsg{Step: "hue"})
	m1 := updated.(progressModel)
	updated, _ = m1.Update(StepMsg{Step: "faru"}) // parked
	m2 := updated.(progressModel)
	updated, _ = m2.Update(DoneMsg{Summary: "done"})
	m3 := updated.(progressModel)
	if !m3.done {
		t.Fatal("DoneMsg should mark the model done")
	}
	names := make([]string, len(m3.history))
	for i, h := range m3.history {
		names[i] = h.name
	}
	if len(m3.history) != 2 {
		t.Fatalf("both 'hue' and 'faru' should be archived, got history=%v", names)
	}
}

// TestProgressPrinterStepPrintsWhy: in --no-tui mode, Step prints the compact
// didactic line when the module has a Why. Output goes to stdout — we capture
// it to assert the line is present.
func TestProgressPrinterStepPrintsWhy(t *testing.T) {
	ped := map[string]installer.Pedagogy{
		"hue": {Why: "Génère un design system complet."},
	}
	out := captureStdout(t, func() {
		p := NewProgressPrinter(2, ped)
		p.Step("hue", "1 skill")
	})
	if !strings.Contains(out, "Génère un design system complet.") {
		t.Errorf("ProgressPrinter.Step output should contain the Why\ngot:\n%s", out)
	}
}

// TestProgressPrinterStepNoWhyForUnknownStep: an installer-level step with no
// backing module prints no didactic line.
func TestProgressPrinterStepNoWhyForUnknownStep(t *testing.T) {
	ped := map[string]installer.Pedagogy{
		"hue": {Why: "Génère un design system."},
	}
	out := captureStdout(t, func() {
		p := NewProgressPrinter(2, ped)
		p.Step("Agents", "87 commandes")
	})
	if strings.Contains(out, "↳") {
		t.Errorf("unknown step should print no didactic line, got:\n%s", out)
	}
}

// captureStdout runs fn and returns everything it wrote to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	orig := os.Stdout
	os.Stdout = w
	fn()
	w.Close()
	os.Stdout = orig
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatalf("read captured stdout: %v", err)
	}
	return buf.String()
}
