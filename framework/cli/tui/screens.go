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
	styleSplashTagline = lipgloss.NewStyle().Foreground(cSubtext0)
	styleSplashVersion = lipgloss.NewStyle().Foreground(cMauve).Bold(true)
	styleSplashDot     = lipgloss.NewStyle().Foreground(cSurface2)
	styleSplashMeta    = lipgloss.NewStyle().Foreground(cSubtext0)
	styleSplashPath    = lipgloss.NewStyle().Foreground(cSubtext0)
	styleSplashKbd     = lipgloss.NewStyle().Foreground(cText).Background(cSurface1).PaddingLeft(1).PaddingRight(1)
	styleSplashKbdDesc = lipgloss.NewStyle().Foreground(cSubtext0)
)

// PrintSplash prints the welcome screen before the wizard.
func PrintSplash(version string, moduleCount int) {
	fmt.Println(styleSplashLogo.Render(splashLogo))
	fmt.Println()
	fmt.Println(styleSplashTagline.Render("  AI Development Toolkit pour Claude Code"))
	fmt.Println()

	dot := styleSplashDot.Render("  ·  ")
	fmt.Println("  " +
		styleSplashVersion.Render("v"+version) +
		dot +
		styleSplashMeta.Render(fmt.Sprintf("%d modules", moduleCount)) +
		dot +
		styleSplashPath.Render("~/.claude/"))

	fmt.Println()
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 54)))
	fmt.Println()

	fmt.Print("  ")
	fmt.Print(styleSplashKbd.Render("enter"))
	fmt.Print(styleSplashKbdDesc.Render("  commencer"))
	fmt.Print("     ")
	fmt.Print(styleSplashKbd.Render("-y"))
	fmt.Print(styleSplashKbdDesc.Render("  installation rapide"))
	fmt.Println()
	fmt.Println()
}

// ── Done ──────────────────────────────────────────────────────────────────────

var (
	styleDoneTitle   = lipgloss.NewStyle().Bold(true).Foreground(cGreen)
	styleDoneSub     = lipgloss.NewStyle().Foreground(cOverlay0)
	styleDoneStepNum = lipgloss.NewStyle().Foreground(cMauve)
	styleDoneItem    = lipgloss.NewStyle().Foreground(cText)
	styleDoneItemDim = lipgloss.NewStyle().Foreground(cOverlay0)
	styleDoneCmd     = lipgloss.NewStyle().Foreground(cGreen).Background(cSurface0).PaddingLeft(1).PaddingRight(1)
)

// DoneResult carries the counts for the Done screen.
type DoneResult struct {
	Commands int
	Agents   int
	Skills   int
	Modules  int
	Version  string
}

// PrintDone prints the success screen after installation.
func PrintDone(r DoneResult) {
	fmt.Println()
	fmt.Printf("  ✓  %s\n", styleDoneTitle.Render("Installation complète"))
	fmt.Printf("     %s\n", styleDoneSub.Render(
		fmt.Sprintf("%d modules · %d agents · %d skills · %d commandes",
			r.Modules, r.Agents, r.Skills, r.Commands),
	))
	fmt.Println()
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 54)))
	fmt.Println()

	steps := []struct {
		num, txt, cmd string
	}{
		{"01", "Ouvrez Claude Code dans votre projet", ""},
		{"02", "Tapez ", "/ulk:bruce"},
		{"03", "Vérifiez avec ", "ulk status"},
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
