package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/izo/ulk/internal/installer"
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
	Tools    []ToolOutcome   // optional per-tool recap (empty when no bundle ran)
	Outcomes []ModuleOutcome // enabled modules with their didactic content (J4)
}

// ModuleOutcome describes one module that was actually enabled, carrying its
// pedagogy so the Done screen can tell the user what they just unlocked
// rather than just listing checkbox names. Caller (cmd/install.go) builds the
// slice from state.Modules ∩ installer.All.
type ModuleOutcome struct {
	Key      string
	Label    string
	Category string // raw catalog category: skills|infra|skills-opt|hooks|tools|clis
	Pedagogy installer.Pedagogy
}

// ToolOutcome mirrors installer.ToolOutcome at the TUI layer so screens.go
// stays decoupled from the installer package. Caller (cmd/install.go) maps
// the two when constructing DoneResult.
type ToolOutcome struct {
	Bundle string
	Tool   string
	Status string // "installed", "skipped", "failed"
	Detail string // "already present" | "no install recipe for this OS" | error msg
	Recipe string // install command to retry (non-empty for failed tools)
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

	// « Ce que vous venez de débloquer » — 3 familles, une phrase chacune.
	if unlocked := buildUnlockedRecap(r.Outcomes); unlocked != "" {
		fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 54)))
		fmt.Println()
		fmt.Print(unlocked)
		fmt.Println()
	}

	// « À noter » — échecs et skips remontés, jamais cachés.
	if notes := buildNotesRecap(r.Tools); notes != "" {
		fmt.Print(notes)
		fmt.Println()
	}

	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 54)))
	fmt.Println()

	// 3 pas pour démarrer : cd → claude → bruce. Un séparateur « → » explicite
	// entre le texte et la commande garde la ligne lisible en NO_COLOR (D4).
	fmt.Println("  " + styleDoneItem.Render("3 pas pour démarrer :"))
	fmt.Println()
	starterSteps := []struct {
		num, txt, cmd, after string
	}{
		{"01", "Placez-vous dans votre projet", "cd mon-projet", ""},
		{"02", "Lancez Claude Code", "claude", ""},
		{"03", "Démarrez l'orchestrateur", "bruce", " (à taper dans le chat)"},
	}
	for _, s := range starterSteps {
		line := fmt.Sprintf("  %s  %s", styleDoneStepNum.Render(s.num), styleDoneItem.Render(s.txt))
		if s.cmd != "" {
			line += styleDoneItemDim.Render("  →  ") + styleDoneCmd.Render(s.cmd)
		}
		if s.after != "" {
			line += styleDoneItemDim.Render(s.after)
		}
		fmt.Println(line)
	}

	fmt.Println()
	fmt.Printf("  %s %s  ·  %s %s\n",
		styleDoneItemDim.Render("État :"),
		styleDoneCmd.Render("ulk status"),
		styleDoneItemDim.Render("Mise à jour :"),
		styleDoneCmd.Render("ulk update"),
	)
	fmt.Printf("  %s %s  ·  %s %s\n",
		styleDoneItemDim.Render("Backup :"),
		styleDoneItemDim.Render("~/.ulk/backups/"),
		styleDoneItemDim.Render("Rollback :"),
		styleDoneCmd.Render("ulk rollback"),
	)
	fmt.Println()
}

var (
	styleDoneFamily = lipgloss.NewStyle().Bold(true).Foreground(cMauve)
	styleDoneNote   = lipgloss.NewStyle().Foreground(cPeach)
)

// unlockFamily classifies a module into one of the three didactic families
// shown on the Done screen: "orchestration", "audits" or "tools". The raw
// catalog category (skills|infra|skills-opt|hooks|tools|clis) is a TUI
// grouping, not a value framing — so a small per-key override map sharpens a
// handful of cases (the *-audit skills belong to Audits, governance hooks too)
// before falling back to the category default.
func unlockFamily(o ModuleOutcome) string {
	switch o.Key {
	case "context-audit", "tech-debt-audit", "ai-adoption":
		return "audits"
	}
	switch o.Category {
	case "hooks":
		// Hooks are governance / audit-trail surfaces (accountability,
		// sentinel, refusal-scope, context-mode, auto-dream…).
		return "audits"
	case "clis", "tools":
		// Real binaries dropped on the machine.
		return "tools"
	default:
		// skills, infra, skills-opt — agents and workflows.
		return "orchestration"
	}
}

// buildUnlockedRecap renders the « Ce que vous venez de débloquer » section.
// Modules are grouped into 3 families, each summarised in one sentence with a
// count — never the raw list of dozens of modules. Returns "" when no module
// was enabled so PrintDone can skip the section.
func buildUnlockedRecap(outcomes []ModuleOutcome) string {
	if len(outcomes) == 0 {
		return ""
	}
	byFamily := map[string][]string{}
	for _, o := range outcomes {
		fam := unlockFamily(o)
		byFamily[fam] = append(byFamily[fam], o.Label)
	}

	// Stable family order + human framing.
	families := []struct {
		key, title, sentence string
	}{
		{"orchestration", "Orchestration",
			"agents et workflows pour piloter votre projet de bout en bout."},
		{"audits", "Audits",
			"surfaces de contrôle qualité, sécurité et gouvernance du contexte."},
		{"tools", "Outils réels",
			"CLIs installés sur votre machine, utilisables tout de suite."},
	}

	var b strings.Builder
	fmt.Fprintln(&b, "  "+styleDoneItem.Render("Ce que vous venez de débloquer :"))
	fmt.Fprintln(&b)
	for _, fam := range families {
		labels := byFamily[fam.key]
		if len(labels) == 0 {
			continue
		}
		sort.Strings(labels)
		fmt.Fprintf(&b, "  %s %s\n",
			styleDoneFamily.Render("▸ "+fam.title),
			styleDoneItemDim.Render(fmt.Sprintf("(%d)", len(labels))))
		fmt.Fprintf(&b, "      %s\n", styleDoneItem.Render(fam.sentence))
	}
	return b.String()
}

// buildNotesRecap renders the « À noter » section: every skipped or failed
// tool outcome, surfaced in Peach so a partial install is never hidden behind
// an all-green recap. Returns "" when nothing went wrong.
func buildNotesRecap(tools []ToolOutcome) string {
	type fail struct{ tool, detail, recipe string }
	var failed []fail
	var notApplicable []string
	for _, t := range tools {
		switch t.Status {
		case "failed":
			failed = append(failed, fail{tool: t.Tool, detail: t.Detail, recipe: t.Recipe})
		case "skipped":
			if t.Detail == "no install recipe for this OS" {
				notApplicable = append(notApplicable, t.Tool)
			}
			// "already present" is a success — never surfaced in notes
		}
	}
	if len(failed) == 0 && len(notApplicable) == 0 {
		return ""
	}

	var b strings.Builder
	fmt.Fprintln(&b, "  "+styleDoneNote.Render("À noter :"))
	if len(failed) > 0 {
		fmt.Fprintf(&b, "    %s %d outil(s) en échec — commande pour réinstaller :\n",
			sprintPeach("✗"), len(failed))
		for _, f := range failed {
			detail := f.detail
			if detail == "" {
				detail = "no error message"
			}
			fmt.Fprintf(&b, "        %s — %s\n", sprintPeach(f.tool), styleDoneItemDim.Render(detail))
			if f.recipe != "" {
				fmt.Fprintf(&b, "          %s %s\n",
					styleDoneItemDim.Render("→"), styleDoneCmd.Render(f.recipe))
			}
		}
	}
	if len(notApplicable) > 0 {
		fmt.Fprintf(&b, "    %s non disponible sur cet OS : %s\n",
			sprintDim("—"),
			styleDoneItemDim.Render(strings.Join(notApplicable, ", ")))
	}
	return b.String()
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
	var installed, alreadyPresent, notApplicable []string
	type fail struct{ tool, detail, recipe string }
	var failed []fail
	for _, t := range tools {
		switch t.Status {
		case "installed":
			installed = append(installed, t.Tool)
		case "skipped":
			switch t.Detail {
			case "already present":
				alreadyPresent = append(alreadyPresent, t.Tool)
			case "no install recipe for this OS":
				notApplicable = append(notApplicable, t.Tool)
			// dry-run and others treated as already-present for display purposes
			default:
				alreadyPresent = append(alreadyPresent, t.Tool)
			}
		case "failed":
			failed = append(failed, fail{tool: t.Tool, detail: t.Detail, recipe: t.Recipe})
		}
	}

	var b strings.Builder
	fmt.Fprintln(&b, "  "+styleDoneItem.Render("Outils CLI :"))

	if len(installed) > 0 {
		fmt.Fprintf(&b, "    %s installés   (%d) : %s\n",
			sprintGreen("✓"), len(installed), strings.Join(installed, ", "))
	}
	if len(alreadyPresent) > 0 {
		fmt.Fprintf(&b, "    %s déjà là     (%d) : %s\n",
			sprintGreen("✓"), len(alreadyPresent), sprintDim(strings.Join(alreadyPresent, ", ")))
	}
	if len(notApplicable) > 0 {
		fmt.Fprintf(&b, "    %s n/a OS      (%d) : %s\n",
			sprintDim("—"), len(notApplicable), sprintDim(strings.Join(notApplicable, ", ")))
	}
	if len(failed) > 0 {
		fmt.Fprintf(&b, "    %s échecs      (%d) :\n", sprintPeach("✗"), len(failed))
		for _, f := range failed {
			detail := f.detail
			if detail == "" {
				detail = "no error message"
			}
			fmt.Fprintf(&b, "        %s — %s\n", sprintPeach(f.tool), styleDoneItemDim.Render(detail))
			if f.recipe != "" {
				fmt.Fprintf(&b, "          %s %s\n",
					styleDoneItemDim.Render("→"), styleDoneCmd.Render(f.recipe))
			}
		}
	}
	return b.String()
}
