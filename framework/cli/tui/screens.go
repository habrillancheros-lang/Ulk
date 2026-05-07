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
	Tools    []ToolOutcome // optional per-tool recap (empty when no bundle ran)
}

// ToolOutcome mirrors installer.ToolOutcome at the TUI layer so screens.go
// stays decoupled from the installer package. Caller (cmd/install.go) maps
// the two when constructing DoneResult.
type ToolOutcome struct {
	Bundle string
	Tool   string
	Status string // "installed", "skipped", "failed"
	Detail string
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
	if recap := buildToolRecap(r.Tools); recap != "" {
		fmt.Print(recap)
		fmt.Println()
	}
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

// buildToolRecap groups every per-tool outcome by status and renders a
// compact recap block. Returns "" when no bundle ran (Tools is empty), so
// PrintDone can skip the section without an empty divider.
//
// Layout:
//
//	Outils CLI :
//	  ✓ installed (3) : docker, kubectl, helm
//	  ⊘ skipped   (2) : ranger, jq
//	  ✗ failed    (1) :
//	      lazydocker — timeout after 5m0s
func buildToolRecap(tools []ToolOutcome) string {
	if len(tools) == 0 {
		return ""
	}
	var installed, skipped []string
	type fail struct{ tool, detail string }
	var failed []fail
	for _, t := range tools {
		switch t.Status {
		case "installed":
			installed = append(installed, t.Tool)
		case "skipped":
			skipped = append(skipped, t.Tool)
		case "failed":
			failed = append(failed, fail{tool: t.Tool, detail: t.Detail})
		}
	}

	var b strings.Builder
	fmt.Fprintln(&b, "  "+styleDoneItem.Render("Outils CLI :"))

	if len(installed) > 0 {
		line := fmt.Sprintf("    %s installed (%d) : %s",
			sprintGreen("✓"), len(installed), strings.Join(installed, ", "))
		fmt.Fprintln(&b, line)
	}
	if len(skipped) > 0 {
		line := fmt.Sprintf("    %s skipped   (%d) : %s",
			sprintDim("⊘"), len(skipped), sprintDim(strings.Join(skipped, ", ")))
		fmt.Fprintln(&b, line)
	}
	if len(failed) > 0 {
		fmt.Fprintf(&b, "    %s failed    (%d) :\n", sprintPeach("✗"), len(failed))
		for _, f := range failed {
			detail := f.detail
			if detail == "" {
				detail = "no error message"
			}
			fmt.Fprintf(&b, "        %s — %s\n", sprintPeach(f.tool), styleDoneItemDim.Render(detail))
		}
	}
	return b.String()
}
