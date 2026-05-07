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

	styleChildOK    = lipgloss.NewStyle().Foreground(cGreen)
	styleChildSkip  = lipgloss.NewStyle().Foreground(cOverlay0)
	styleChildFail  = lipgloss.NewStyle().Foreground(cPeach)
	styleChildLive  = lipgloss.NewStyle().Foreground(cMauve)
	styleChildLabel = lipgloss.NewStyle().Foreground(cSurface1)
)

// Sub-step statuses emitted by modules per-item (e.g. one tool inside a bundle).
const (
	SubStatusInstalling = "installing"
	SubStatusInstalled  = "installed"
	SubStatusSkipped    = "skipped"
	SubStatusFailed     = "failed"
)

const barWidth = 40

// ── Messages ──────────────────────────────────────────────────────────────────

// StepMsg advances the progress display to a new step.
type StepMsg struct {
	Step   string
	Detail string
}

// SubStepMsg reports a per-item event inside the current step (e.g. one tool
// in a bundle). It does NOT advance the global step counter — it appends or
// updates a child entry rendered indented under the active step.
type SubStepMsg struct {
	Tool   string // unique name within the current step
	Status string // installing, installed, skipped, failed
	Detail string // optional reason (timeout, "already present", …)
}

// DoneMsg signals that all steps are complete.
type DoneMsg struct{ Summary string }

// ── Completed step record ─────────────────────────────────────────────────────

type toolStatus struct {
	name   string
	status string
	detail string
}

type completedStep struct {
	name     string
	detail   string
	children []toolStatus
}

// ── Model ─────────────────────────────────────────────────────────────────────

type progressModel struct {
	bar      progress.Model
	spin     spinner.Model
	total    int
	current  int
	step     string
	detail   string
	children []toolStatus
	done     bool
	summary  string
	history  []completedStep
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
			m.history = append(m.history, completedStep{name: m.step, detail: m.detail, children: m.children})
		}
		m.current++
		m.step = msg.Step
		m.detail = msg.Detail
		m.children = nil
	case SubStepMsg:
		// Update in place if the tool already has an entry (e.g. installing → installed),
		// otherwise append. This lets a bundle stream live transitions without growing
		// the list past one entry per tool.
		updated := false
		for i := range m.children {
			if m.children[i].name == msg.Tool {
				m.children[i].status = msg.Status
				m.children[i].detail = msg.Detail
				updated = true
				break
			}
		}
		if !updated {
			m.children = append(m.children, toolStatus{name: msg.Tool, status: msg.Status, detail: msg.Detail})
		}
	case DoneMsg:
		if m.step != "" {
			m.history = append(m.history, completedStep{name: m.step, detail: m.detail, children: m.children})
			m.step = ""
			m.children = nil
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
			b.WriteString(renderChildren(s.children))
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
		b.WriteString(renderChildren(s.children))
	}

	// ── Current step ────────────────────────────────────────────────────────
	if m.step != "" {
		b.WriteString("  " + m.spin.View() + " " + styleStep.Render(m.step))
		if m.detail != "" {
			b.WriteString(styleStepDetail.Render("  " + m.detail))
		}
		b.WriteString("\n")
		b.WriteString(renderChildren(m.children))
	}

	return b.String()
}

// renderChildren prints sub-tools indented under their parent step.
// Live entries (status=installing) get a dim arrow; final states get a
// colored glyph matching their outcome.
func renderChildren(children []toolStatus) string {
	if len(children) == 0 {
		return ""
	}
	var b strings.Builder
	for _, c := range children {
		var glyph, name string
		switch c.status {
		case SubStatusInstalled:
			glyph = styleChildOK.Render("✓")
			name = styleChildLabel.Render(c.name)
		case SubStatusSkipped:
			glyph = styleChildSkip.Render("⊘")
			name = styleChildSkip.Render(c.name)
		case SubStatusFailed:
			glyph = styleChildFail.Render("✗")
			name = styleChildLabel.Render(c.name)
		case SubStatusInstalling:
			glyph = styleChildLive.Render("→")
			name = styleChildLive.Render(c.name)
		default:
			glyph = styleChildLabel.Render("·")
			name = styleChildLabel.Render(c.name)
		}
		line := "         " + glyph + " " + name
		if c.detail != "" {
			line += styleStepDetail.Render(" — " + c.detail)
		}
		b.WriteString(line + "\n")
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

// SubStep prints a per-tool line indented under the current step.
// In non-TUI mode we skip "installing" lines (they would be replaced by the
// final state and add noise on a flat stdout) and only print final outcomes.
func (p *ProgressPrinter) SubStep(tool, status, detail string) {
	if status == SubStatusInstalling {
		return
	}
	var glyph string
	switch status {
	case SubStatusInstalled:
		glyph = "✓"
	case SubStatusSkipped:
		glyph = "⊘"
	case SubStatusFailed:
		glyph = "✗"
	default:
		glyph = "·"
	}
	if detail != "" {
		fmt.Printf("         %s %s — %s\n", glyph, tool, detail)
	} else {
		fmt.Printf("         %s %s\n", glyph, tool)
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
