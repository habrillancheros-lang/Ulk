package dashboard

import "github.com/charmbracelet/lipgloss"

// ── Catppuccin Mocha palette ──────────────────────────────────────────────────

var (
	cBase    = lipgloss.Color("#1e1e2e")
	cSurface = lipgloss.Color("#313244")
	cOverlay = lipgloss.Color("#6c7086")
	cText    = lipgloss.Color("#cdd6f4")
	cMauve   = lipgloss.Color("#cba6f7")
	cGreen   = lipgloss.Color("#a6e3a1")
	cRed     = lipgloss.Color("#f38ba8")
	cPeach   = lipgloss.Color("#fab387")
	cTeal    = lipgloss.Color("#94e2d5")
	cBlue    = lipgloss.Color("#89b4fa")
	cYellow  = lipgloss.Color("#f9e2af")
	_        = cBase // suppress unused
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	styleTab = lipgloss.NewStyle().
			Foreground(cOverlay).
			Padding(0, 2)

	styleTabActive = lipgloss.NewStyle().
			Foreground(cMauve).
			Bold(true).
			Padding(0, 2).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(cMauve)

	styleTitle  = lipgloss.NewStyle().Foreground(cMauve).Bold(true).MarginBottom(1)
	styleOK     = lipgloss.NewStyle().Foreground(cGreen)
	styleFail   = lipgloss.NewStyle().Foreground(cRed)
	styleMuted  = lipgloss.NewStyle().Foreground(cOverlay)
	styleKey    = lipgloss.NewStyle().Foreground(cText).Width(24)
	styleMono   = lipgloss.NewStyle().Foreground(cBlue)
	styleError  = lipgloss.NewStyle().Foreground(cRed)
	styleHelp   = lipgloss.NewStyle().Foreground(cOverlay).MarginTop(1)
	styleCursor = lipgloss.NewStyle().Background(cSurface).Foreground(cMauve).Bold(true)

	styleConfirm = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(cPeach).
			Padding(1, 3).
			Foreground(cText)

	styleStat = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(cSurface).
			Padding(0, 2).
			Width(16)

	styleUpdateBadge = lipgloss.NewStyle().Foreground(cPeach).Bold(true)
)
