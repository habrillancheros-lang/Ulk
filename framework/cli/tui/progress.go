package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Styles ───────────────────────────��──────────────────────────��────────────

var (
	styleStep    = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	styleDetail  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	styleDone    = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	styleBar     = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	styleBarBg   = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
)

const barWidth = 30

// ── Messages ─────────────────────────────────────────────────────────────────

// StepMsg advances the progress display to a new step.
type StepMsg struct {
	Step   string
	Detail string
}

// DoneMsg signals that all steps are complete.
type DoneMsg struct{ Summary string }

// ── Model ─────────────────────────────────────────────────────────────────────

type progressModel struct {
	total   int
	current int
	step    string
	detail  string
	done    bool
	summary string
}

// NewProgressModel creates a progress model with a known total step count.
func NewProgressModel(total int) progressModel {
	return progressModel{total: total}
}

func (m progressModel) Init() tea.Cmd { return nil }

func (m progressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case StepMsg:
		m.current++
		m.step = msg.Step
		m.detail = msg.Detail
	case DoneMsg:
		m.done = true
		m.summary = msg.Summary
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m progressModel) View() string {
	if m.done {
		return styleDone.Render("✓ "+m.summary) + "\n"
	}

	var b strings.Builder

	// Progress bar
	pct := 0.0
	if m.total > 0 {
		pct = float64(m.current) / float64(m.total)
	}
	filled := int(pct * barWidth)
	bar := styleBar.Render(strings.Repeat("█", filled)) +
		styleBarBg.Render(strings.Repeat("░", barWidth-filled))
	b.WriteString(fmt.Sprintf("  %s  %d/%d\n", bar, m.current, m.total))

	// Current step
	if m.step != "" {
		b.WriteString(styleStep.Render("  "+m.step) + "\n")
	}
	if m.detail != "" {
		b.WriteString(styleDetail.Render("    "+m.detail) + "\n")
	}

	return b.String()
}

// ── Printer (non-interactive fallback) ───────────────────────────────────────

// ProgressPrinter is a simple stdout progress reporter used when TUI is
// disabled (--no-tui) or when the terminal is not interactive.
type ProgressPrinter struct {
	current int
	total   int
}

// NewProgressPrinter creates a printer for total steps.
func NewProgressPrinter(total int) *ProgressPrinter {
	return &ProgressPrinter{total: total}
}

// Step prints a single progress line.
func (p *ProgressPrinter) Step(step, detail string) {
	p.current++
	pct := 0
	if p.total > 0 {
		pct = p.current * 100 / p.total
	}
	if detail != "" {
		fmt.Printf("  [%3d%%] %s — %s\n", pct, step, detail)
	} else {
		fmt.Printf("  [%3d%%] %s\n", pct, step)
	}
}
