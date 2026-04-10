package styles

import (
	"os"

	"github.com/charmbracelet/lipgloss"
)

// NoColor returns true when color output should be disabled.
func NoColor() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return true
	}
	if os.Getenv("TERM") == "dumb" {
		return true
	}
	return false
}

// Base palette — mirrors the ANSI codes in the shell scripts.
var (
	ColorGreen  = lipgloss.Color("#00bb00")
	ColorYellow = lipgloss.Color("#ddaa00")
	ColorBlue   = lipgloss.Color("#4488ff")
	ColorRed    = lipgloss.Color("#ee3333")
	ColorCyan   = lipgloss.Color("#00cccc")
	ColorDim    = lipgloss.AdaptiveColor{Light: "#888888", Dark: "#666666"}
)

// ── Inline text styles ────────────────────────────────────────────────────────

var (
	Bold   = lipgloss.NewStyle().Bold(true)
	Dim    = lipgloss.NewStyle().Foreground(ColorDim)
	Green  = lipgloss.NewStyle().Foreground(ColorGreen)
	Yellow = lipgloss.NewStyle().Foreground(ColorYellow)
	Blue   = lipgloss.NewStyle().Foreground(ColorBlue)
	Red    = lipgloss.NewStyle().Foreground(ColorRed)
	Cyan   = lipgloss.NewStyle().Foreground(ColorCyan)
)

// ── Item prefix styles ────────────────────────────────────────────────────────

// ItemOk renders "  ✓ <text>"
func ItemOk(text string) string {
	return Green.Render("  ✓") + " " + text
}

// ItemWarn renders "  ○ <text>"
func ItemWarn(text string) string {
	return Yellow.Render("  ○") + " " + text
}

// ItemError renders "  ✗ <text>"
func ItemError(text string) string {
	return Red.Render("  ✗") + " " + text
}

// ItemInfo renders "  → <text>"
func ItemInfo(text string) string {
	return Blue.Render("  →") + " " + text
}

// ItemPending renders "  ◦ <text>" (dimmed)
func ItemPending(text string) string {
	return Dim.Render("  ◦ "+text)
}

// ItemDelete renders "  − <text>"
func ItemDelete(text string) string {
	return Red.Render("  −") + " " + text
}

// ── Box / section header ──────────────────────────────────────────────────────

const boxWidth = 47

var boxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(ColorDim).
	Padding(0, 1).
	Width(boxWidth)

// Box renders a titled section box.
func Box(title string) string {
	return "\n" + boxStyle.Render(Bold.Render(title)) + "\n"
}

// ── Stats row ─────────────────────────────────────────────────────────────────

var (
	statsLabel = lipgloss.NewStyle().Foreground(ColorDim).Width(14)
	statsValue = lipgloss.NewStyle()
)

// StatRow renders "  │ <label>    <value>"
func StatRow(label, value string, color lipgloss.Color) string {
	val := statsValue.Foreground(color).Render(value)
	return "  " + Dim.Render("│") + " " + statsLabel.Render(label) + " " + val
}

// ── Header ────────────────────────────────────────────────────────────────────

var headerStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(ColorCyan).
	Padding(1, 4).
	Width(45)

// Header renders the main ulk ASCII header.
func Header(subtitle string) string {
	logo := Cyan.Render("╭━━━╮") + "\n" +
		Cyan.Render("┃ 🐺 ┃") + "  " + Bold.Render("u l k") + "\n" +
		Cyan.Render("╰━━━╯") + "\n\n" +
		Dim.Render(subtitle)
	return "\n" + headerStyle.Render(logo) + "\n"
}

// ── Separator ─────────────────────────────────────────────────────────────────

var Sep = Dim.Render("\n─────────────────────────────────────────────────\n")
