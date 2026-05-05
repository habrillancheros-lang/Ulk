package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Splash ────────────────────────────────────────────────────────────────────

var splashLogo = `
 ██╗   ██╗██╗     ██╗  ██╗
 ██║   ██║██║     ██║ ██╔╝
 ██║   ██║██║     █████╔╝
 ██║   ██║██║     ██╔═██╗
 ╚██████╔╝███████╗██║  ██╗
  ╚═════╝ ╚══════╝╚═╝  ╚═╝`

var (
	styleSplashLogo    = lipgloss.NewStyle().Foreground(cMauve)
	styleSplashTagline = lipgloss.NewStyle().Foreground(cOverlay0)
	styleBadge         = lipgloss.NewStyle().Foreground(cSurface2).Background(cMantle).PaddingLeft(1).PaddingRight(1).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(cSurface0)
	styleBadgeVersion  = lipgloss.NewStyle().Foreground(cMauve).Background(cMantle).PaddingLeft(1).PaddingRight(1).BorderStyle(lipgloss.RoundedBorder()).BorderForeground(cMauve)
	styleCatLine       = lipgloss.NewStyle().Foreground(cSubtext0)
	styleCatDot        = lipgloss.NewStyle()
	stylePath          = lipgloss.NewStyle().Foreground(cBlue)
	styleSplashKbd     = lipgloss.NewStyle().Foreground(cSurface2).Background(cBase).PaddingLeft(1).PaddingRight(1)
	styleSplashKbdDesc = lipgloss.NewStyle().Foreground(cSurface2)
	styleDivider       = lipgloss.NewStyle().Foreground(cSurface1)
)

// PrintSplash prints the welcome screen before the wizard.
func PrintSplash(version string, moduleCount int) {
	fmt.Println(styleSplashLogo.Render(splashLogo))
	fmt.Println(styleSplashTagline.Render("  AI Development Toolkit pour Claude Code"))
	fmt.Println()

	fmt.Print("  ")
	fmt.Print(styleBadgeVersion.Render("v" + version))
	fmt.Print("  ")
	fmt.Print(styleBadge.Render(fmt.Sprintf("%d modules", moduleCount)))
	fmt.Print("  ")
	fmt.Print(styleBadge.Render("Bubble Tea"))
	fmt.Println()
	fmt.Println()

	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 54)))
	fmt.Println()

	categories := []struct {
		color lipgloss.Style
		label string
		items string
	}{
		{lipgloss.NewStyle().Foreground(cGreen), "Skills  ", "Figma · Swift · Flutter · Obsidian · Symbols · Context-audit"},
		{lipgloss.NewStyle().Foreground(cMauve), "Agents  ", "85 agents spécialisés dans ~/.claude/agents/"},
		{lipgloss.NewStyle().Foreground(cBlue), "Hooks   ", "RTK compress · Memory loop · Refusal scope"},
		{lipgloss.NewStyle().Foreground(cPeach), "CLIs    ", "Bundles optionnels (cloud · security · mobile…)"},
	}
	for _, c := range categories {
		dot := c.color.Render("●")
		label := styleCatLine.Render(c.label)
		items := styleSplashTagline.Render(c.items)
		fmt.Printf("  %s  %s%s\n", dot, label, items)
	}

	fmt.Println()
	fmt.Printf("  %s %s   %s\n",
		stylePath.Render("~/.claude/"),
		styleSplashTagline.Render("←  répertoire cible"),
		"",
	)
	fmt.Println()
	fmt.Print("  ")
	fmt.Print(styleSplashKbd.Render("enter"))
	fmt.Print(styleSplashKbdDesc.Render("  configurer les modules"))
	fmt.Print("     ")
	fmt.Print(styleSplashKbd.Render("-y"))
	fmt.Print(styleSplashKbdDesc.Render("  installation rapide"))
	fmt.Println()
	fmt.Println()
}

// ── Done ──────────────────────────────────────────────────────────────────────

var (
	styleDoneTitle    = lipgloss.NewStyle().Bold(true).Foreground(cGreen)
	styleDoneSub      = lipgloss.NewStyle().Foreground(cOverlay0)
	styleDoneBox      = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(cSurface0).PaddingLeft(2).PaddingRight(2).PaddingTop(1).PaddingBottom(1)
	styleDoneItem     = lipgloss.NewStyle().Foreground(cText)
	styleDoneItemDim  = lipgloss.NewStyle().Foreground(cOverlay0)
	styleDoneStepNum  = lipgloss.NewStyle().Foreground(cMauve)
	styleDoneCmd      = lipgloss.NewStyle().Foreground(cGreen).Background(cBase).PaddingLeft(1).PaddingRight(1)
)

// DoneResult carries the counts to display in the Done screen.
type DoneResult struct {
	Commands int
	Agents   int
	Skills   int
	Modules  int
	Version  string
}

// PrintDone prints the success screen after a successful installation.
func PrintDone(r DoneResult) {
	fmt.Println()
	fmt.Printf("  🐺  %s\n", styleDoneTitle.Render("Installation complète"))
	fmt.Printf("      %s\n", styleDoneSub.Render(
		fmt.Sprintf("%d modules · %d agents · %d skills · %d commandes",
			r.Modules, r.Agents, r.Skills, r.Commands),
	))
	fmt.Println()
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 54)))
	fmt.Println()

	steps := []struct {
		num string
		txt string
		cmd string
	}{
		{"01", "Ouvrez Claude Code dans votre projet", ""},
		{"02", "Tapez ", "/ulk:bruce"},
		{"03", "Vérifier ", "ulk status"},
		{"04", "Mise à jour future : ", "ulk update"},
	}
	for _, s := range steps {
		line := fmt.Sprintf("  %s  %s", styleDoneStepNum.Render(s.num), styleDoneItem.Render(s.txt))
		if s.cmd != "" {
			line += styleDoneCmd.Render(s.cmd)
		}
		fmt.Println(line)
	}

	fmt.Println()
	fmt.Printf("  %s %s  ·  %s %s\n",
		styleDoneItemDim.Render("Backup :"),
		styleDoneItemDim.Render("~/.ulk/backups/"),
		styleDoneItemDim.Render("Rollback :"),
		styleDoneCmd.Render("ulk rollback"),
	)
	fmt.Println()
}
