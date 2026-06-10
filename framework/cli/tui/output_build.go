package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/installer"
)

// ── Build* helpers (string content for panel display) ────────────────────────

// VerifyItem is one check result for BuildVerifyContent.
type VerifyItem struct {
	Label string
	OK    bool
}

// BuildStatusContent returns the status counts string for panel display.
func BuildStatusContent(nCmds, nAgents, nSkills int) string {
	var b strings.Builder
	dot := styleOutDim.Render("  ·  ")
	fmt.Fprintln(&b, "  "+
		styleOutLabel.Render("Commands")+styleOutCount.Render(fmt.Sprintf("%d", nCmds))+
		dot+
		styleOutLabel.Render("Subagents")+styleOutCount.Render(fmt.Sprintf("%d", nAgents))+
		dot+
		styleOutLabel.Render("Skills")+styleOutCount.Render(fmt.Sprintf("%d", nSkills)))
	fmt.Fprintln(&b)
	return b.String()
}

// BuildCheckContent returns the full check panel content string.
func BuildCheckContent(tools []ToolEntry, impacts []AgentImpact, found, total int, skillNames []string) string {
	var b strings.Builder

	fmt.Fprintln(&b, "  "+styleOutTitle.Render("CLI Tools"))
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", 52)))
	fmt.Fprintln(&b)
	for _, t := range tools {
		if t.Found {
			fmt.Fprintf(&b, "  %s  %-16s%s\n",
				styleOutOK.Render("✓"),
				styleOutValue.Render(t.Name),
				styleOutMuted.Render(t.Path))
		} else {
			impact := agentImpactFor(t.Name, impacts)
			line := fmt.Sprintf("  %s  %-16s%s",
				styleOutMuted.Render("○"),
				styleOutMuted.Render(t.Name),
				styleOutHint.Render(t.Hint+" — non trouvé"))
			if impact != "" {
				line += " " + styleOutFail.Render(impact)
			}
			fmt.Fprintln(&b, line)
		}
	}
	fmt.Fprintln(&b)
	if found == total {
		fmt.Fprintf(&b, "  %s  %s\n", styleOutOK.Render("✓"),
			styleOutValue.Render(fmt.Sprintf("%d/%d outils trouvés", found, total)))
	} else {
		fmt.Fprintf(&b, "  %s  %s\n", styleOutWarn.Render("!"),
			styleOutValue.Render(fmt.Sprintf("%d/%d outils trouvés", found, total)))
	}
	fmt.Fprintln(&b)

	fmt.Fprintln(&b, "  "+styleOutTitle.Render("Skills installées"))
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", 52)))
	fmt.Fprintln(&b)
	for _, s := range skillNames {
		fmt.Fprintf(&b, "  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(s))
	}
	if len(skillNames) == 0 {
		fmt.Fprintf(&b, "  %s  %s\n", styleOutMuted.Render("○"),
			styleOutMuted.Render("aucune skill ulk — lancez ulk install"))
	} else {
		fmt.Fprintln(&b)
		fmt.Fprintf(&b, "  %s skill(s)\n", styleOutCount.Render(fmt.Sprintf("%d", len(skillNames))))
	}
	fmt.Fprintln(&b)
	return b.String()
}

// BuildVerifyContent returns the verify panel content string.
func BuildVerifyContent(items []VerifyItem, optional []VerifyItem, pass, fail int) string {
	var b strings.Builder

	fmt.Fprintf(&b, "  %s  %s\n",
		styleOutChanged.Render("↻"),
		styleOutValue.Render("Vérification de l'installation…"))
	fmt.Fprintln(&b)

	for _, it := range items {
		if it.OK {
			fmt.Fprintf(&b, "  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(it.Label))
		} else {
			fmt.Fprintf(&b, "  %s  %s\n", styleOutFail.Render("✗"), styleOutValue.Render(it.Label))
		}
	}

	if len(optional) > 0 {
		fmt.Fprintln(&b)
		fmt.Fprintf(&b, "  %s\n", styleOutDim.Render("LLM local (optionnel — 0 token Claude)"))
		fmt.Fprintln(&b)
		for _, it := range optional {
			if it.OK {
				fmt.Fprintf(&b, "  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(it.Label))
			} else {
				fmt.Fprintf(&b, "  %s  %s\n", styleOutMuted.Render("○"), styleOutMuted.Render(it.Label))
			}
		}
	}

	fmt.Fprintln(&b)
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", 52)))
	if fail == 0 {
		fmt.Fprintf(&b, "  %s  %s\n",
			styleOutOK.Render("✓"),
			styleOutValue.Render(fmt.Sprintf("%d vérification(s) passée(s)", pass)))
	} else {
		fmt.Fprintf(&b, "  %s  %s  %s  %s\n",
			styleOutFail.Render("✗"),
			styleOutOK.Render(fmt.Sprintf("%d passée(s)", pass)),
			styleOutDim.Render("·"),
			styleOutFail.Render(fmt.Sprintf("%d échouée(s)", fail)))
	}
	fmt.Fprintln(&b)
	return b.String()
}

// BuildSkillsListContent returns the skills list panel content string.
func BuildSkillsListContent(sources []SkillSource) string {
	var b strings.Builder
	const colSlug, colType, colLic = 28, 10, 8
	header := fmt.Sprintf("  %-*s  %-*s  %-*s  %s",
		colSlug, "SLUG", colType, "TYPE", colLic, "LICENCE", "SOURCE")
	fmt.Fprintln(&b, styleOutDim.Render(header))
	fmt.Fprintln(&b, styleOutDim.Render("  "+strings.Repeat("─", 52)))
	for _, s := range sources {
		slug := styleOutValue.Render(s.Slug)
		typ := styleOutMuted.Render(s.Type)
		lic := styleOutMuted.Render(s.License)
		src := styleOutHint.Render(s.Source)
		fmt.Fprintf(&b, "  %-*s  %-*s  %-*s  %s\n",
			colSlug+lipgloss.Width(slug)-len(s.Slug), slug,
			colType+lipgloss.Width(typ)-len(s.Type), typ,
			colLic+lipgloss.Width(lic)-len(s.License), lic,
			src)
	}
	fmt.Fprintln(&b)
	fmt.Fprintf(&b, "  %s source(s)\n", styleOutCount.Render(fmt.Sprintf("%d", len(sources))))
	fmt.Fprintln(&b)
	return b.String()
}

// BuildCleanContent returns the orphan report panel content string (dry-run view).
func BuildCleanContent(report *installer.OrphanReport) string {
	var b strings.Builder
	if len(report.Commands) > 0 {
		fmt.Fprintf(&b, "  %s %s\n",
			styleOutChanged.Render("Commands"),
			styleOutDim.Render(fmt.Sprintf("(%d)", len(report.Commands))))
		for _, rel := range report.Commands {
			fmt.Fprintf(&b, "    %s  %s\n", styleOutDim.Render("·"), styleOutMuted.Render("commands/ulk/"+rel))
		}
		fmt.Fprintln(&b)
	}
	if len(report.Agents) > 0 {
		fmt.Fprintf(&b, "  %s %s\n",
			styleOutChanged.Render("Agents"),
			styleOutDim.Render(fmt.Sprintf("(%d)", len(report.Agents))))
		for _, name := range report.Agents {
			fmt.Fprintf(&b, "    %s  %s\n", styleOutDim.Render("·"), styleOutMuted.Render("agents/"+name))
		}
		fmt.Fprintln(&b)
	}
	if len(report.Skills) > 0 {
		fmt.Fprintf(&b, "  %s %s\n",
			styleOutChanged.Render("Skills"),
			styleOutDim.Render(fmt.Sprintf("(%d)", len(report.Skills))))
		for _, name := range report.Skills {
			fmt.Fprintf(&b, "    %s  %s\n", styleOutDim.Render("·"), styleOutMuted.Render("skills/"+name+"/"))
		}
		fmt.Fprintln(&b)
	}
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", 52)))
	fmt.Fprintf(&b, "  %s  %s\n",
		styleOutWarn.Render("~"),
		styleOutValue.Render(fmt.Sprintf("%d orphelin(s) détecté(s)", report.Total()))+
			"  "+styleOutHint.Render("→ lancez ulk clean pour supprimer"))
	fmt.Fprintln(&b)
	return b.String()
}

// BuildRollbackContent returns the rollback info panel content string (dry-run view).
func BuildRollbackContent(info *installer.BackupInfo) string {
	var b strings.Builder
	label := func(s string) string { return styleOutLabel.Render(s) }
	val := func(s string) string { return styleOutValue.Render(s) }
	fmt.Fprintf(&b, "  %s%s\n", label("Chemin"), val(info.Path))
	fmt.Fprintf(&b, "  %s%s\n", label("Version"), val(info.Version))
	fmt.Fprintf(&b, "  %s%s\n", label("Créée"), val(info.CreatedAt.Format("2006-01-02 15:04:05 UTC")))
	fmt.Fprintln(&b)
	fmt.Fprintf(&b, "  %s  %s\n",
		styleOutWarn.Render("~"),
		styleOutMuted.Render("dry-run — aucun changement appliqué (relancez sans --dry-run)"))
	fmt.Fprintln(&b)
	return b.String()
}
