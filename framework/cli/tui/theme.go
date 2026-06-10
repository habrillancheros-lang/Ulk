package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// ── ulk Design System palette (docs/DESIGN.md — dark terminal adaptation) ────

var (
	cMauve    = lipgloss.Color("#74ADE8") // Primary Blue — brand accent
	cGreen    = lipgloss.Color("#A1C181") // Syntax Green — on/success
	cYellow   = lipgloss.Color("#DEC184") // Syntax Yellow — partial/warning
	cPeach    = lipgloss.Color("#BF956A") //nolint:unused // Syntax Brown
	cBlue     = lipgloss.Color("#3B5FA8") //nolint:unused // Primary Interactive
	cText     = lipgloss.Color("#DADDE2") // Neutral 80 — primary text
	cSubtext0 = lipgloss.Color("#ACB2BE") // Neutral 60 — secondary text
	cOverlay0 = lipgloss.Color("#A9AFBC") // Neutral 40 — muted/inactive
	cSurface2 = lipgloss.Color("#A9AFBC") // Neutral 40 — counts, divider text
	cSurface1 = lipgloss.Color("#464B57") // Interactive Secondary — kbd bg
	cSurface0 = lipgloss.Color("#2F343E") // Interactive Foreground — cmd bg
	cBase     = lipgloss.Color("#1e1e2e") //nolint:unused
	cMantle   = lipgloss.Color("#181825") //nolint:unused
)

// ── Styles sortie commune ─────────────────────────────────────────────────────

var (
	styleOutTitle   = lipgloss.NewStyle().Bold(true).Foreground(cMauve)
	styleOutLabel   = lipgloss.NewStyle().Foreground(cSubtext0).Width(12)
	styleOutValue   = lipgloss.NewStyle().Foreground(cText)
	styleOutOK      = lipgloss.NewStyle().Foreground(cGreen)
	styleOutFail    = lipgloss.NewStyle().Foreground(cPeach)
	styleOutWarn    = lipgloss.NewStyle().Foreground(cYellow)
	styleOutMuted   = lipgloss.NewStyle().Foreground(cOverlay0)
	styleOutDim     = lipgloss.NewStyle().Foreground(cSurface2)
	styleOutChanged = lipgloss.NewStyle().Foreground(cMauve)
	styleOutHint    = lipgloss.NewStyle().Foreground(cSubtext0)
	styleOutCmd     = lipgloss.NewStyle().Foreground(cGreen).Background(cSurface0).PaddingLeft(1).PaddingRight(1)
	styleOutCount   = lipgloss.NewStyle().Foreground(cMauve).Bold(true)
)
