package tui

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// Output capture (these helpers print directly to fmt.Print*).

func captureOut(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	fn()
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

func TestPrintSplashShowsVersionAndCount(t *testing.T) {
	out := captureOut(func() { PrintSplash("v6.4.2", 12) })
	if !strings.Contains(out, "6.4.2") {
		t.Errorf("splash must include version, got: %s", out)
	}
	// The number of modules should appear (somewhere) in the meta line.
	if !strings.Contains(out, "12") {
		t.Errorf("splash must include module count, got: %s", out)
	}
}

func TestPrintFastHeader(t *testing.T) {
	out := captureOut(func() { PrintFastHeader("v6.4.2", 8) })
	if !strings.Contains(out, "6.4.2") {
		t.Errorf("fast header must include version, got: %s", out)
	}
	if !strings.Contains(out, "8") {
		t.Errorf("fast header must include module count, got: %s", out)
	}
}

func TestPrintDoneReportsCounts(t *testing.T) {
	r := DoneResult{
		Commands: 12,
		Agents:   85,
		Skills:   21,
		Modules:  4,
		Version:  "v6.4.2",
	}
	out := captureOut(func() { PrintDone(r) })
	for _, want := range []string{"12 commandes", "85 agents", "21 skills", "4 modules"} {
		if !strings.Contains(out, want) {
			t.Errorf("done screen missing %q in output: %s", want, out)
		}
	}
}

// TestPrintDoneShowsUnlockedSection (J4): when DoneResult carries enabled
// modules, the Done screen renders the « débloqué » section grouped by family.
func TestPrintDoneShowsUnlockedSection(t *testing.T) {
	r := DoneResult{
		Commands: 12, Agents: 85, Skills: 21, Modules: 3, Version: "v6.5.0",
		Outcomes: []ModuleOutcome{
			{Key: "swift-skills", Label: "swift-skills", Category: "skills"},
			{Key: "vps", Label: "vps", Category: "infra"},
			{Key: "accountability", Label: "accountability", Category: "hooks"},
			{Key: "context-audit", Label: "context-audit", Category: "skills"},
			{Key: "cloud-clis", Label: "cloud-clis", Category: "clis"},
			{Key: "obscura", Label: "obscura", Category: "tools"},
		},
	}
	out := captureOut(func() { PrintDone(r) })

	if !strings.Contains(out, "Ce que vous venez de débloquer") {
		t.Errorf("done screen missing « débloqué » section: %s", out)
	}
	for _, fam := range []string{"Orchestration", "Audits", "Outils réels"} {
		if !strings.Contains(out, fam) {
			t.Errorf("done screen missing family %q: %s", fam, out)
		}
	}
	// 3 starter steps must surface the cd / claude / bruce path.
	for _, want := range []string{"3 pas pour démarrer", "cd mon-projet", "claude", "bruce"} {
		if !strings.Contains(out, want) {
			t.Errorf("done screen missing starter step %q: %s", want, out)
		}
	}
}

// TestPrintDoneStarterSeparator (D4): each starter step separates the text
// from the command with an explicit « → » so the line stays readable when
// styles are stripped (NO_COLOR): `01  Placez-vous…  →  cd mon-projet`.
func TestPrintDoneStarterSeparator(t *testing.T) {
	r := DoneResult{Commands: 1, Agents: 1, Skills: 1, Modules: 1, Version: "v6.6.0"}
	out := captureOut(func() { PrintDone(r) })
	// styleDoneCmd pads the command with one space on each side.
	for _, want := range []string{
		"Placez-vous dans votre projet  →   cd mon-projet ",
		"Lancez Claude Code  →   claude ",
		"Démarrez l'orchestrateur  →   bruce ",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("done screen missing separated step %q in:\n%s", want, out)
		}
	}
}

// TestPrintDoneNoUnlockedSectionWhenEmpty: with no enabled modules the
// « débloqué » section is skipped entirely (no empty header).
func TestPrintDoneNoUnlockedSectionWhenEmpty(t *testing.T) {
	r := DoneResult{Commands: 1, Agents: 1, Skills: 1, Modules: 0, Version: "v6.5.0"}
	out := captureOut(func() { PrintDone(r) })
	if strings.Contains(out, "Ce que vous venez de débloquer") {
		t.Errorf("« débloqué » section must not render with zero modules: %s", out)
	}
}

// TestPrintDoneNotesSurfaceFailures (J4): skipped and failed tools land in the
// « À noter » section — never hidden behind an all-green recap.
func TestPrintDoneNotesSurfaceFailures(t *testing.T) {
	r := DoneResult{
		Commands: 1, Agents: 1, Skills: 1, Modules: 1, Version: "v6.5.0",
		Tools: []ToolOutcome{
			{Bundle: "container-clis", Tool: "docker", Status: "installed"},
			{Bundle: "container-clis", Tool: "ranger", Status: "skipped"},
			{Bundle: "container-clis", Tool: "lazydocker", Status: "failed", Detail: "timeout after 5m0s"},
		},
	}
	out := captureOut(func() { PrintDone(r) })

	if !strings.Contains(out, "À noter") {
		t.Errorf("done screen missing « À noter » section despite a failure: %s", out)
	}
	if !strings.Contains(out, "lazydocker") || !strings.Contains(out, "timeout after 5m0s") {
		t.Errorf("« À noter » must surface the failed tool and its detail: %s", out)
	}
	if !strings.Contains(out, "ranger") {
		t.Errorf("« À noter » must surface skipped tools: %s", out)
	}
}

// TestPrintDoneNoNotesWhenAllGreen: a clean install shows no « À noter ».
func TestPrintDoneNoNotesWhenAllGreen(t *testing.T) {
	r := DoneResult{
		Commands: 1, Agents: 1, Skills: 1, Modules: 1, Version: "v6.5.0",
		Tools: []ToolOutcome{
			{Bundle: "container-clis", Tool: "docker", Status: "installed"},
		},
	}
	out := captureOut(func() { PrintDone(r) })
	if strings.Contains(out, "À noter") {
		t.Errorf("« À noter » must not render when nothing failed: %s", out)
	}
}

// TestUnlockFamilyClassification locks the family routing: the *-audit skills
// must land in Audits even though their catalog category is "skills".
func TestUnlockFamilyClassification(t *testing.T) {
	cases := []struct {
		o    ModuleOutcome
		want string
	}{
		{ModuleOutcome{Key: "swift-skills", Category: "skills"}, "orchestration"},
		{ModuleOutcome{Key: "vps", Category: "infra"}, "orchestration"},
		{ModuleOutcome{Key: "hue", Category: "skills-opt"}, "orchestration"},
		{ModuleOutcome{Key: "accountability", Category: "hooks"}, "audits"},
		{ModuleOutcome{Key: "context-audit", Category: "skills"}, "audits"},
		{ModuleOutcome{Key: "tech-debt-audit", Category: "skills-opt"}, "audits"},
		{ModuleOutcome{Key: "cloud-clis", Category: "clis"}, "tools"},
		{ModuleOutcome{Key: "obscura", Category: "tools"}, "tools"},
	}
	for _, c := range cases {
		if got := unlockFamily(c.o); got != c.want {
			t.Errorf("unlockFamily(%s) = %q, want %q", c.o.Key, got, c.want)
		}
	}
}
