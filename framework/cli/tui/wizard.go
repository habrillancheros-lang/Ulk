package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/installer"
)

// ── Styles ──────────────────────────────────────────────────────────────────

var (
	styleTitle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	styleChecked  = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	styleUnchecked = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleCursor   = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	stylePreview  = lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Italic(true).PaddingLeft(4)
	styleHelp     = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	styleExperimental = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
)

// ── Model ────────────────────────────────────────────────────────────────────

// WizardResult is returned when the user confirms the wizard selection.
type WizardResult struct {
	Modules  map[string]bool
	Canceled bool
}

type wizardModel struct {
	modules  []installer.Installable
	selected map[string]bool
	cursor   int
	done     bool
	canceled bool
}

func newWizardModel(defaults map[string]bool) wizardModel {
	// Show only modules that have a UI-meaningful description (skip hook-only)
	var mods []installer.Installable
	for _, m := range installer.All {
		mods = append(mods, m)
	}
	sel := make(map[string]bool, len(mods))
	for _, m := range mods {
		if v, ok := defaults[m.Key()]; ok {
			sel[m.Key()] = v
		} else {
			sel[m.Key()] = m.EnabledByDefault()
		}
	}
	return wizardModel{modules: mods, selected: sel}
}

func (m wizardModel) Init() tea.Cmd { return nil }

func (m wizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.canceled = true
			return m, tea.Quit
		case "enter":
			m.done = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.modules)-1 {
				m.cursor++
			}
		case " ":
			key := m.modules[m.cursor].Key()
			m.selected[key] = !m.selected[key]
		case "a":
			// Toggle all
			anyOff := false
			for _, mod := range m.modules {
				if !m.selected[mod.Key()] {
					anyOff = true
					break
				}
			}
			for _, mod := range m.modules {
				m.selected[mod.Key()] = anyOff
			}
		}
	}
	return m, nil
}

func (m wizardModel) View() string {
	var b strings.Builder

	b.WriteString(styleTitle.Render("ulk — Select modules to install") + "\n\n")

	for i, mod := range m.modules {
		cursor := "  "
		if i == m.cursor {
			cursor = styleCursor.Render("▶ ")
		}

		checkbox := styleUnchecked.Render("○")
		if m.selected[mod.Key()] {
			checkbox = styleChecked.Render("●")
		}

		label := mod.Label()
		if mod.Experimental() {
			label += styleExperimental.Render(" (exp)")
		}

		b.WriteString(fmt.Sprintf("%s%s  %s\n", cursor, checkbox, label))

		if i == m.cursor {
			b.WriteString(stylePreview.Render(mod.Description()) + "\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(styleHelp.Render("↑/↓  navigate   space  toggle   a  toggle all   enter  confirm   q  cancel"))
	b.WriteString("\n")

	return b.String()
}

// ── Public API ───────────────────────────────────────────────────────────────

// RunWizard launches the interactive module selector TUI.
// Returns the user's selection, or Canceled=true if the user quit.
func RunWizard(defaults map[string]bool) (*WizardResult, error) {
	m := newWizardModel(defaults)
	p := tea.NewProgram(m)
	final, err := p.Run()
	if err != nil {
		return nil, err
	}
	result := final.(wizardModel)
	return &WizardResult{
		Modules:  result.selected,
		Canceled: result.canceled,
	}, nil
}
