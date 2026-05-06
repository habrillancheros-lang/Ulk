package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	styleStep      = lipgloss.NewStyle().Foreground(cMauve)
	styleStepDone  = lipgloss.NewStyle().Foreground(cGreen)
	styleStepPend  = lipgloss.NewStyle().Foreground(cSurface1)
	styleStepDetail = lipgloss.NewStyle().Foreground(cOverlay0)
	styleDoneBig   = lipgloss.NewStyle().Bold(true).Foreground(cGreen)
	styleBarLabel  = lipgloss.NewStyle().Foreground(cOverlay0)
)

const barWidth = 40

// ── Messages ──────────────────────────────────────────────────────────────────

// StepMsg advances the progress display to a new step.
type StepMsg struct {
	Step   string
	Detail string
}

// DoneMsg signals that all steps are complete.
type DoneMsg struct{ Summary string }

// ── Completed step record ─────────────────────────────────────────────────────

type completedStep struct {
	name   string
	detail string
}

// ── Model ─────────────────────────────────────────────────────────────────────

type progressModel struct {
	bar     progress.Model
	spin    spinner.Model
	total   int
	current int
	step    string
	detail  string
	done    bool
	summary string
	history []completedStep
}

// NewProgressModel creates a progress model with a known total step count.
func NewProgressModel(total int) progressModel {
	bar := progress.New(
		progress.WithGradient(string(cMauve), string(cGreen)),
		progress.WithWidth(barWidth),
		progress.WithoutPercentage(),
	)
	spin := spinner.New()
	spin.Spinner = spinner.Dot
	spin.Style = lipgloss.NewStyle().Foreground(cMauve)
	return progressModel{total: total, bar: bar, spin: spin}
}

func (m progressModel) Init() tea.Cmd { return m.spin.Tick }

func (m progressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case StepMsg:
		if m.step != "" {
			m.history = append(m.history, completedStep{name: m.step, detail: m.detail})
		}
		m.current++
		m.step = msg.Step
		m.detail = msg.Detail
	case DoneMsg:
		if m.step != "" {
			m.history = append(m.history, completedStep{name: m.step, detail: m.detail})
			m.step = ""
		}
		m.done = true
		m.summary = msg.Summary
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case progress.FrameMsg:
		pm, cmd := m.bar.Update(msg)
		m.bar = pm.(progress.Model)
		return m, cmd
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m progressModel) View() string {
	if m.done {
		var b strings.Builder
		b.WriteString("\n")
		b.WriteString("  " + m.bar.ViewAs(1.0) + "\n\n")
		for _, s := range m.history {
			line := styleStepDone.Render("  ✓  " + s.name)
			if s.detail != "" {
				line += styleStepDetail.Render("  " + s.detail)
			}
			b.WriteString(line + "\n")
		}
		b.WriteString("\n")
		return b.String()
	}

	var b strings.Builder

	// ── Progress bar ────────────────────────────────────────────────────────
	pct := 0.0
	if m.total > 0 {
		pct = float64(m.current) / float64(m.total)
	}
	b.WriteString("\n")
	b.WriteString("  " + m.bar.ViewAs(pct))
	b.WriteString("  " + styleBarLabel.Render(fmt.Sprintf("%d / %d", m.current, m.total)))
	b.WriteString("\n\n")

	// ── Completed steps ─────────────────────────────────────────────────────
	for _, s := range m.history {
		line := styleStepDone.Render("  ✓  "+s.name)
		if s.detail != "" {
			line += styleStepDetail.Render("  " + s.detail)
		}
		b.WriteString(line + "\n")
	}

	// ── Current step ────────────────────────────────────────────────────────
	if m.step != "" {
		b.WriteString("  " + m.spin.View() + " " + styleStep.Render(m.step))
		if m.detail != "" {
			b.WriteString(styleStepDetail.Render("  " + m.detail))
		}
		b.WriteString("\n")
	}

	return b.String()
}

// ── Printer (non-interactive fallback) ────────────────────────────────────────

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
	bar := buildTextBar(pct, 20)
	if detail != "" {
		fmt.Printf("  %s  %s — %s\n", bar, step, detail)
	} else {
		fmt.Printf("  %s  %s\n", bar, step)
	}
}

func buildTextBar(pct, width int) string {
	filled := pct * width / 100
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

// ── Styled print helpers (non-TUI) ────────────────────────────────────────────

var (
	sprintGreen  = lipgloss.NewStyle().Foreground(cGreen).Render
	sprintMauve  = lipgloss.NewStyle().Foreground(cMauve).Render
	sprintDim    = lipgloss.NewStyle().Foreground(cOverlay0).Render
	sprintPeach  = lipgloss.NewStyle().Foreground(cPeach).Render
	sprintYellow = lipgloss.NewStyle().Foreground(cYellow).Render
)
