package tui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Styles launcher ──────────────────────────────────────────────────────────

var (
	styleLaunchNum      = lipgloss.NewStyle().Foreground(cSurface2).Width(3)
	styleLaunchNumSel   = lipgloss.NewStyle().Foreground(cMauve).Bold(true).Width(3)
	styleLaunchName     = lipgloss.NewStyle().Foreground(cText).Width(16)
	styleLaunchNameSel  = lipgloss.NewStyle().Foreground(cMauve).Bold(true).Width(16)
	styleLaunchDesc     = lipgloss.NewStyle().Foreground(cSubtext0)
	styleLaunchDescSel  = lipgloss.NewStyle().Foreground(cText)
	styleLaunchCursor   = lipgloss.NewStyle().Foreground(cMauve).Bold(true)
	styleLaunchCursorNo = lipgloss.NewStyle().Foreground(cSurface0)
	styleLaunchMeta     = lipgloss.NewStyle().Foreground(cSubtext0)
	styleLaunchVersion  = lipgloss.NewStyle().Foreground(cMauve).Bold(true)
	styleLaunchDot      = lipgloss.NewStyle().Foreground(cSurface2)
)

// ── Menu items ────────────────────────────────────────────────────────────────

type launcherItem struct {
	num  string
	name string
	desc string
	args []string // cobra subcommand args, nil = quit
}

var launcherItems = []launcherItem{
	{"1", "Installer", "Installer agents, skills et CLIs", []string{"install"}},
	{"2", "Skills", "Gérer les sources de skills", []string{"skills", "list"}},
	{"3", "Doctor", "Diagnostiquer l'installation", []string{"doctor"}},
	{"4", "Status", "État et inventaire complet", []string{"status"}},
	{"5", "Clean", "Supprimer les fichiers orphelins", []string{"clean"}},
	{"6", "Check", "Vérifier les impacts avant install", []string{"check"}},
	{"7", "Rollback", "Revenir à la version précédente", []string{"rollback"}},
	{"8", "Mise à jour", "Mettre ulk à jour", []string{"update"}},
}

// ── Model ─────────────────────────────────────────────────────────────────────

type launcherModel struct {
	cursor      int
	version     string
	moduleCount int
	selected    []string // nil until confirmed
	quitting    bool
}

func newLauncherModel(version string, moduleCount int) launcherModel {
	return launcherModel{version: version, moduleCount: moduleCount}
}

func (m launcherModel) Init() tea.Cmd { return nil }

func (m launcherModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(launcherItems)-1 {
				m.cursor++
			}
		case "1", "2", "3", "4", "5", "6", "7", "8":
			idx := int(msg.String()[0] - '1')
			if idx >= 0 && idx < len(launcherItems) {
				m.cursor = idx
				m.selected = launcherItems[idx].args
				return m, tea.Quit
			}
		case "enter":
			m.selected = launcherItems[m.cursor].args
			return m, tea.Quit
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m launcherModel) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Logo
	fmt.Fprintln(&b, styleSplashLogo.Render(splashLogo))
	fmt.Fprintln(&b)

	// Meta line
	dot := styleLaunchDot.Render("  ·  ")
	fmt.Fprintln(&b, "  "+
		styleLaunchVersion.Render("v"+m.version)+
		dot+
		styleLaunchMeta.Render(fmt.Sprintf("%d modules", m.moduleCount))+
		dot+
		styleLaunchMeta.Render("~/.claude/"))

	fmt.Fprintln(&b)
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", 54)))
	fmt.Fprintln(&b)

	// Menu items
	for i, item := range launcherItems {
		sel := i == m.cursor

		cursor := styleLaunchCursorNo.Render("  ")
		if sel {
			cursor = styleLaunchCursor.Render("▸ ")
		}

		var num, name, desc string
		if sel {
			num = styleLaunchNumSel.Render(item.num)
			name = styleLaunchNameSel.Render(item.name)
			desc = styleLaunchDescSel.Render(item.desc)
		} else {
			num = styleLaunchNum.Render(item.num)
			name = styleLaunchName.Render(item.name)
			desc = styleLaunchDesc.Render(item.desc)
		}

		fmt.Fprintf(&b, "%s%s%s%s\n", cursor, num, name, desc)
	}

	fmt.Fprintln(&b)
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", 54)))
	fmt.Fprintln(&b)

	// Key bar
	fmt.Fprint(&b, "  ")
	fmt.Fprint(&b, styleHelpKey.Render("↑↓"))
	fmt.Fprint(&b, "  ")
	fmt.Fprint(&b, styleHelpDesc.Render("naviguer"))
	fmt.Fprint(&b, "     ")
	fmt.Fprint(&b, styleHelpKey.Render("1-8"))
	fmt.Fprint(&b, "  ")
	fmt.Fprint(&b, styleHelpDesc.Render("sélection rapide"))
	fmt.Fprint(&b, "     ")
	fmt.Fprint(&b, styleHelpKey.Render("enter"))
	fmt.Fprint(&b, "  ")
	fmt.Fprint(&b, styleHelpDesc.Render("lancer"))
	fmt.Fprint(&b, "     ")
	fmt.Fprint(&b, styleHelpKey.Render("q"))
	fmt.Fprint(&b, "  ")
	fmt.Fprint(&b, styleHelpDesc.Render("quitter"))
	fmt.Fprintln(&b)
	fmt.Fprintln(&b)

	return b.String()
}

// RunLauncher displays the interactive launcher and returns the cobra subcommand
// args that the user selected, or nil if the user quit.
func RunLauncher(version string, moduleCount int) []string {
	// Non-interactive fallback (piped stdin / CI)
	if fi, err := os.Stdin.Stat(); err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return nil
	}

	m, err := tea.NewProgram(newLauncherModel(version, moduleCount),
		tea.WithAltScreen()).Run()
	if err != nil {
		return nil
	}
	final := m.(launcherModel)
	if final.quitting {
		return nil
	}
	return final.selected
}
