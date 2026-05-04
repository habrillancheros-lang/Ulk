package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/installer"
)

// ── Styles ──────────────────────────��─────────────────────────��───────────────

var (
	styleHeader     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1)
	styleEnabled    = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	styleDisabled   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleKey        = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Width(22)
	styleDesc       = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	styleMeta       = lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	styleSeparator  = lipgloss.NewStyle().Foreground(lipgloss.Color("236"))
)

// RenderModuleTable renders the full module status table for `ulk status`.
func RenderModuleTable(state *installer.State) string {
	var b strings.Builder

	b.WriteString(styleHeader.Render(fmt.Sprintf("ulk %s", state.Version)) + "\n")
	b.WriteString(styleMeta.Render(fmt.Sprintf(
		"  Installed : %s\n  Updated   : %s\n  Claude dir: %s",
		state.InstalledAt.Format("2006-01-02 15:04"),
		state.UpdatedAt.Format("2006-01-02 15:04"),
		state.ClaudeDir,
	)) + "\n\n")

	b.WriteString(styleSeparator.Render(strings.Repeat("─", 60)) + "\n")
	b.WriteString(styleHeader.Render("Modules") + "\n")

	enabled, disabled := 0, 0
	for _, m := range installer.All {
		on := state.Modules[m.Key()]
		symbol := styleDisabled.Render("○")
		keyStyle := styleDisabled
		if on {
			symbol = styleEnabled.Render("✓")
			keyStyle = styleKey
			enabled++
		} else {
			disabled++
		}
		row := fmt.Sprintf("  %s  %s  %s",
			symbol,
			keyStyle.Render(m.Key()),
			styleDesc.Render(m.Description()),
		)
		if m.Experimental() {
			row += styleExperimental.Render(" (exp)")
		}
		b.WriteString(row + "\n")
	}

	b.WriteString("\n")
	b.WriteString(styleMeta.Render(fmt.Sprintf("%d enabled · %d disabled", enabled, disabled)) + "\n")

	return b.String()
}

// RenderCheckResult prints a single verify check line (used by `ulk verify`).
func RenderCheckResult(label string, ok bool, detail string) string {
	symbol := styleEnabled.Render("✓")
	if !ok {
		symbol = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("✗")
	}
	if detail == "" {
		return fmt.Sprintf("  %s  %s", symbol, label)
	}
	return fmt.Sprintf("  %s  %-24s %s", symbol, label, styleDetail.Render(detail))
}
