package tui

import (
	"bytes"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// ── NO_COLOR ──────────────────────────────────────────────────────────────────

// testEnviron implements termenv.Environ so the color-profile detection can be
// exercised against a controlled environment (instead of the test runner's).
type testEnviron map[string]string

func (e testEnviron) Environ() []string {
	out := make([]string, 0, len(e))
	for k, v := range e {
		out = append(out, k+"="+v)
	}
	return out
}

func (e testEnviron) Getenv(k string) string { return e[k] }

// TestNoColorDisablesANSI proves that lipgloss (via termenv.EnvColorProfile)
// honours NO_COLOR even on a color-capable TTY: the rendered output carries no
// ANSI escape sequence. The control case (same TTY, no NO_COLOR) must emit
// ANSI — guaranteeing the assertion actually bites.
func TestNoColorDisablesANSI(t *testing.T) {
	style := func(r *lipgloss.Renderer) string {
		return r.NewStyle().Foreground(lipgloss.Color("#74ADE8")).Bold(true).Render("ulk")
	}

	// NO_COLOR=1 on a forced TTY → Ascii profile, zero escape sequences.
	noColor := lipgloss.NewRenderer(&bytes.Buffer{},
		termenv.WithEnvironment(testEnviron{"TERM": "xterm-256color", "NO_COLOR": "1"}),
		termenv.WithTTY(true),
	)
	if p := noColor.ColorProfile(); p != termenv.Ascii {
		t.Errorf("NO_COLOR=1 should force the Ascii profile, got %v", p)
	}
	if out := style(noColor); strings.Contains(out, "\x1b[") {
		t.Errorf("NO_COLOR=1 output must contain no ANSI sequences, got %q", out)
	}

	// Control: same terminal without NO_COLOR must produce ANSI.
	color := lipgloss.NewRenderer(&bytes.Buffer{},
		termenv.WithEnvironment(testEnviron{"TERM": "xterm-256color"}),
		termenv.WithTTY(true),
	)
	if out := style(color); !strings.Contains(out, "\x1b[") {
		t.Errorf("control case without NO_COLOR should emit ANSI, got %q", out)
	}
}

// TestWizardViewNoANSIInTestEnv locks the full-surface invariant: with the
// default renderer on a non-color environment (test runner), every wizard step
// renders without escape sequences — the same degradation NO_COLOR triggers.
func TestWizardViewNoANSIInTestEnv(t *testing.T) {
	if lipgloss.ColorProfile() != termenv.Ascii {
		t.Skip("test runner unexpectedly has a color profile")
	}
	m := newWizardModel(defaultModules())
	for _, step := range []wizardStep{stepProfile, stepSections, stepModules, stepConfirm} {
		m.step = step
		if v := m.View(); strings.Contains(v, "\x1b[") {
			t.Errorf("step %d renders ANSI sequences under the Ascii profile", step)
		}
	}
}

// ── Resize ────────────────────────────────────────────────────────────────────

// TestWizardViewResize renders every step at 40 and 160 columns: no panic, and
// no line wider than the terminal plus a small border margin. Narrow terminals
// hit the layout floors (60-col list, help bar) — the bound documents them.
func TestWizardViewResize(t *testing.T) {
	for _, width := range []int{40, 160} {
		m := newWizardModel(defaultModules())
		updated, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 40})
		m = updated.(wizardModel)

		for _, step := range []wizardStep{stepProfile, stepSections, stepModules, stepConfirm} {
			m.step = step
			m.cursor = 0
			v := m.View() // must not panic
			if strings.TrimSpace(v) == "" {
				t.Errorf("width=%d step=%d: empty view", width, step)
			}

			allowed := width + 8
			if floor := 100; allowed < floor {
				// Layout floors below ~100 cols (section list min 60, static
				// help bar). Anything past 100 on a narrow terminal is a bug.
				allowed = floor
			}
			for _, line := range strings.Split(v, "\n") {
				if w := lipgloss.Width(line); w > allowed {
					t.Errorf("width=%d step=%d: line %d cols exceeds %d: %q",
						width, step, w, allowed, line)
				}
			}
		}
	}
}

// ── Helpers (D2/D3) ───────────────────────────────────────────────────────────

func TestTruncateWords(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"court", 20, "court"},
		{"reste entier", 12, "reste entier"},
		{"coupe au dernier mot entier", 14, "coupe au…"},
		{"coupe au dernier mot entier", 16, "coupe au…"},
		{"coupe au dernier mot entier", 17, "coupe au dernier…"},
		// Premier mot plus long que la limite → repli sur la coupe par runes.
		{"supercalifragilistic", 10, "supercali…"},
		{"café crème sucré", 11, "café crème…"},
		{"abc", 0, ""},
	}
	for _, c := range cases {
		if got := TruncateWords(c.in, c.max); got != c.want {
			t.Errorf("TruncateWords(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
	// Invariant : jamais plus long que max.
	for _, c := range cases {
		if got := TruncateWords(c.in, c.max); len([]rune(got)) > c.max {
			t.Errorf("TruncateWords(%q, %d) = %q exceeds max", c.in, c.max, got)
		}
	}
}

func TestPluralize(t *testing.T) {
	if got := pluralize(1, "module actif", "modules actifs"); got != "1 module actif" {
		t.Errorf("singular: got %q", got)
	}
	if got := pluralize(6, "module actif", "modules actifs"); got != "6 modules actifs" {
		t.Errorf("plural: got %q", got)
	}
	if got := pluralize(0, "module", "modules"); got != "0 modules" {
		t.Errorf("zero takes plural form: got %q", got)
	}
}
