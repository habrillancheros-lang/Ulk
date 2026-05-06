package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/installer"
)

// ── Catppuccin Mocha palette ──────────────────────────────────────────────────

var (
	cMauve    = lipgloss.Color("#cba6f7")
	cGreen    = lipgloss.Color("#a6e3a1")
	cYellow   = lipgloss.Color("#f9e2af")
	cPeach    = lipgloss.Color("#fab387")
	cBlue     = lipgloss.Color("#89b4fa")
	cText     = lipgloss.Color("#cdd6f4")
	cSubtext0 = lipgloss.Color("#a6adc8")
	cOverlay0 = lipgloss.Color("#6c7086")
	cSurface2 = lipgloss.Color("#585b70")
	cSurface1 = lipgloss.Color("#45475a")
	cSurface0 = lipgloss.Color("#313244")
	cBase     = lipgloss.Color("#1e1e2e")
	cMantle   = lipgloss.Color("#181825")
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	styleWizTitle   = lipgloss.NewStyle().Bold(true).Foreground(cMauve)
	styleCount      = lipgloss.NewStyle().Foreground(cOverlay0)
	styleCountVal   = lipgloss.NewStyle().Foreground(cGreen)
	styleSectHdr    = lipgloss.NewStyle().Foreground(cSurface2).Bold(false)
	styleCursorArrow = lipgloss.NewStyle().Foreground(cMauve).Bold(true)
	styleCheckOn    = lipgloss.NewStyle().Foreground(cGreen)
	styleCheckOff   = lipgloss.NewStyle().Foreground(cSubtext0)
	styleLabel      = lipgloss.NewStyle().Foreground(cText)
	styleLabelDim   = lipgloss.NewStyle().Foreground(cOverlay0)
	styleTagDefault = lipgloss.NewStyle().Foreground(cGreen).Background(cSurface1).PaddingLeft(1).PaddingRight(1)
	styleTagOpt     = lipgloss.NewStyle().Foreground(cBlue).Background(cSurface0).PaddingLeft(1).PaddingRight(1)
	styleTagExp     = lipgloss.NewStyle().Foreground(cPeach).Background(cSurface0).PaddingLeft(1).PaddingRight(1)
	styleDetailPanel = lipgloss.NewStyle().
				Background(cSurface0).
				BorderLeft(true).
				BorderStyle(lipgloss.NormalBorder()).
				BorderForeground(cMauve).
				Foreground(cSubtext0).
				PaddingLeft(2).
				PaddingRight(2).
				MarginTop(1).
				MarginBottom(1)
	styleDetailLabel  = lipgloss.NewStyle().Foreground(cMauve).Background(cSurface0).Bold(true)
	styleDetailHeader = lipgloss.NewStyle().Foreground(cOverlay0)
	styleHelpKey      = lipgloss.NewStyle().Foreground(cText).Background(cSurface1).PaddingLeft(1).PaddingRight(1).Bold(true)
	styleHelpDesc     = lipgloss.NewStyle().Foreground(cSubtext0)
	styleSubtext    = lipgloss.NewStyle().Foreground(cOverlay0)
)

// ── Category ordering ─────────────────────────────────────────────────────────

var categoryOrder = []string{"skills", "infra", "skills-opt", "hooks", "tools", "clis"}

var categoryLabels = map[string]string{
	"skills":     "Skills — activées par défaut",
	"infra":      "Infrastructure",
	"skills-opt": "Skills — opt-in",
	"hooks":      "Hooks",
	"tools":      "Outils externes",
	"clis":       "Bundles CLI",
}

// moduleGroup holds a display section.
type moduleGroup struct {
	title   string
	modules []installer.Installable
}

// buildGroups organises installer.All into ordered display sections.
func buildGroups() []moduleGroup {
	byCategory := map[string][]installer.Installable{}
	for _, m := range installer.All {
		cat := m.Category()
		if cat == "" {
			cat = "tools"
		}
		byCategory[cat] = append(byCategory[cat], m)
	}
	var groups []moduleGroup
	for _, cat := range categoryOrder {
		mods := byCategory[cat]
		if len(mods) == 0 {
			continue
		}
		label, ok := categoryLabels[cat]
		if !ok {
			label = cat
		}
		groups = append(groups, moduleGroup{title: label, modules: mods})
	}
	return groups
}

// ── Model ─────────────────────────────────────────────────────────────────────

// WizardResult is returned when the user confirms the wizard selection.
type WizardResult struct {
	Modules  map[string]bool
	Canceled bool
}

type wizardModel struct {
	modules  []installer.Installable // flat list — used by tests + navigation
	groups   []moduleGroup
	selected map[string]bool
	cursor   int
	width    int
	done     bool
	canceled bool
}

func newWizardModel(defaults map[string]bool) wizardModel {
	var flat []installer.Installable
	for _, m := range installer.All {
		flat = append(flat, m)
	}
	sel := make(map[string]bool, len(flat))
	for _, m := range flat {
		if v, ok := defaults[m.Key()]; ok {
			sel[m.Key()] = v
		} else {
			sel[m.Key()] = m.EnabledByDefault()
		}
	}
	return wizardModel{
		modules:  flat,
		groups:   buildGroups(),
		selected: sel,
		width:    80,
	}
}

func (m wizardModel) Init() tea.Cmd { return nil }

func (m wizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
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
		case "tab":
			m.cursor = m.nextSectionStart(m.cursor)
		case "shift+tab":
			m.cursor = m.prevSectionStart(m.cursor)
		case "g", "home":
			m.cursor = 0
		case "G", "end":
			m.cursor = len(m.modules) - 1
		case " ":
			key := m.modules[m.cursor].Key()
			m.selected[key] = !m.selected[key]
		case "a":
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
	w := m.width
	if w < 60 {
		w = 60
	}

	var b strings.Builder

	// ── Header ─────────────────────────────────────────────────────────────
	selected := m.countSelected()
	title := styleWizTitle.Render("ulk — Sélectionner les modules")
	counter := styleCount.Render(fmt.Sprintf(
		"%s / %d sélectionnés",
		styleCountVal.Render(fmt.Sprintf("%d", selected)),
		len(m.modules),
	))
	gap := w - lipgloss.Width(title) - lipgloss.Width(counter) - 2
	if gap < 1 {
		gap = 1
	}
	b.WriteString(title + strings.Repeat(" ", gap) + counter + "\n")
	secName := styleSubtext.Render(m.currentSectionName())
	b.WriteString(styleSubtext.Render("Activés par défaut · ") + secName + "\n")

	// ── Grouped module list ─────────────────────────────────────────────────
	flatIdx := 0
	cur := m.modules[m.cursor]

	for _, grp := range m.groups {
		b.WriteString("\n")
		b.WriteString(m.sectionHeader(grp.title, w) + "\n")

		for _, mod := range grp.modules {
			isCursor := mod.Key() == cur.Key()
			b.WriteString(m.renderRow(mod, isCursor) + "\n")
			flatIdx++
		}
	}

	// ── Detail panel ───────────────────────────────────────────────────────
	b.WriteString(m.renderDetail(cur, w))

	// ── Help bar ────────────────────────────────────────────────────────────
	b.WriteString("\n")
	b.WriteString(m.helpBar())
	b.WriteString("\n")

	return b.String()
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func (m wizardModel) countSelected() int {
	n := 0
	for _, v := range m.selected {
		if v {
			n++
		}
	}
	return n
}

func (m wizardModel) sectionHeader(title string, width int) string {
	label := "  " + title + "  "
	dashLen := width - len(label) - 2
	if dashLen < 1 {
		dashLen = 1
	}
	left := styleSectHdr.Render("──")
	mid := styleSectHdr.Render(label)
	right := styleSectHdr.Render(strings.Repeat("─", dashLen))
	return left + mid + right
}

func (m wizardModel) renderRow(mod installer.Installable, isCursor bool) string {
	// Cursor arrow
	arrow := "  "
	if isCursor {
		arrow = styleCursorArrow.Render("▶ ")
	}

	// Checkbox
	var checkbox string
	if m.selected[mod.Key()] {
		checkbox = styleCheckOn.Render("●")
	} else {
		checkbox = styleCheckOff.Render("○")
	}

	// Label
	var label string
	if isCursor {
		label = styleLabel.Render(mod.Label())
	} else {
		label = styleLabelDim.Render(mod.Label())
	}

	// Tags
	tags := ""
	if mod.EnabledByDefault() {
		tags += " " + styleTagDefault.Render("défaut")
	} else if mod.Experimental() {
		tags += " " + styleTagExp.Render("exp")
	} else {
		tags += " " + styleTagOpt.Render("opt-in")
	}

	return fmt.Sprintf("%s%s  %s%s", arrow, checkbox, label, tags)
}

func (m wizardModel) renderDetail(mod installer.Installable, width int) string {
	if mod == nil {
		return ""
	}
	name := styleDetailLabel.Render(mod.Label())
	desc := mod.Description()
	content := name + "\n" + desc
	header := styleDetailHeader.Render("  détail")
	return "\n" + header + "\n" + styleDetailPanel.Width(width-6).Render(content)
}

func (m wizardModel) sectionStarts() []int {
	starts := make([]int, 0, len(m.groups))
	idx := 0
	for _, grp := range m.groups {
		starts = append(starts, idx)
		idx += len(grp.modules)
	}
	return starts
}

func (m wizardModel) nextSectionStart(cursor int) int {
	for _, s := range m.sectionStarts() {
		if s > cursor {
			return s
		}
	}
	return 0 // wrap to first section
}

func (m wizardModel) prevSectionStart(cursor int) int {
	starts := m.sectionStarts()
	for i := len(starts) - 1; i >= 0; i-- {
		if starts[i] < cursor {
			return starts[i]
		}
	}
	return starts[len(starts)-1] // wrap to last section
}

func (m wizardModel) currentSectionName() string {
	idx := 0
	for _, grp := range m.groups {
		if m.cursor >= idx && m.cursor < idx+len(grp.modules) {
			return grp.title
		}
		idx += len(grp.modules)
	}
	return ""
}

func (m wizardModel) helpBar() string {
	items := []struct{ key, desc string }{
		{"↑↓", "naviguer"},
		{"tab", "section"},
		{"g/G", "haut/bas"},
		{"space", "toggle"},
		{"a", "tout"},
		{"enter", "confirmer"},
		{"q", "annuler"},
	}
	var parts []string
	for _, it := range items {
		parts = append(parts, styleHelpKey.Render(it.key)+" "+styleHelpDesc.Render(it.desc))
	}
	return strings.Join(parts, "  ")
}

// ── Public API ────────────────────────────────────────────────────────────────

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
