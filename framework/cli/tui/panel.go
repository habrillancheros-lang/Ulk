package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	xterm "github.com/charmbracelet/x/term"
)

// ── Panel styles ─────────────────────────────────────────────────────────────

var (
	stylePanelTitle   = lipgloss.NewStyle().Foreground(cMauve).Bold(true)
	stylePanelPercent = lipgloss.NewStyle().Foreground(cOverlay0)
)

// ── Model ─────────────────────────────────────────────────────────────────────

type panelModel struct {
	title   string
	content string
	vp      viewport.Model
	width   int
	height  int
	ready   bool
}

func (m panelModel) Init() tea.Cmd { return nil }

func (m panelModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		const headerH = 3 // title + divider + blank
		const footerH = 2 // divider + hints
		vpH := msg.Height - headerH - footerH
		if vpH < 1 {
			vpH = 1
		}
		vpW := msg.Width - 4
		if vpW < 1 {
			vpW = 1
		}
		if !m.ready {
			m.vp = viewport.New(vpW, vpH)
			m.vp.SetContent(m.content)
			m.ready = true
		} else {
			m.vp.Width = vpW
			m.vp.Height = vpH
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	}
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m panelModel) View() string {
	if !m.ready {
		return "\n  Chargement…\n"
	}

	var b strings.Builder
	w := m.width
	if w < 8 {
		w = 80
	}

	// Title bar with right-aligned scroll %
	pct := int(m.vp.ScrollPercent() * 100)
	left := "  " + stylePanelTitle.Render(m.title)
	right := stylePanelPercent.Render(fmt.Sprintf("%3d%%", pct))
	gap := w - lipgloss.Width(left) - lipgloss.Width(right) - 2
	if gap < 1 {
		gap = 1
	}
	fmt.Fprintln(&b, left+strings.Repeat(" ", gap)+right)
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", w-4)))
	fmt.Fprintln(&b) // blank line before content

	// Viewport
	fmt.Fprint(&b, m.vp.View())
	fmt.Fprintln(&b)

	// Footer
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", w-4)))
	hints := "  " +
		styleHelpKey.Render("↑↓") + " " + styleHelpDesc.Render("défiler") + "     " +
		styleHelpKey.Render("pgup/pgdn") + " " + styleHelpDesc.Render("page") + "     " +
		styleHelpKey.Render("q") + " " + styleHelpDesc.Render("quitter")
	fmt.Fprint(&b, hints)

	return b.String()
}

// RunPanel renders content in a scrollable Bubble Tea viewport.
// Falls back to plain fmt.Print in non-interactive / CI environments.
func RunPanel(title, content string) error {
	if !isTTY() {
		fmt.Print(content)
		return nil
	}
	_, err := tea.NewProgram(
		panelModel{title: title, content: content},
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	).Run()
	return err
}

func isTTY() bool {
	return xterm.IsTerminal(os.Stdout.Fd())
}
