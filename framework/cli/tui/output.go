package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/installer"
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

// PrintTitle prints a section title with a Catppuccin divider.
func PrintTitle(title string) {
	fmt.Println()
	fmt.Println("  " + styleOutTitle.Render(title))
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 52)))
	fmt.Println()
}

// PrintSuccess prints a green success line.
func PrintSuccess(msg string) {
	fmt.Printf("  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(msg))
}

// PrintFail prints a peach failure line with optional hint.
func PrintFail(msg, hint string) {
	line := fmt.Sprintf("  %s  %s", styleOutFail.Render("✗"), styleOutValue.Render(msg))
	if hint != "" {
		line += "  " + styleOutHint.Render("→ "+hint)
	}
	fmt.Println(line)
}

// ── status ───────────────────────────────────────────────────────────────────

// PrintStatusCounts prints the 3 counters for `ulk status`.
func PrintStatusCounts(nCmds, nAgents, nSkills int) {
	dot := styleOutDim.Render("  ·  ")
	fmt.Println("  " +
		styleOutLabel.Render("Commands") + styleOutCount.Render(fmt.Sprintf("%d", nCmds)) +
		dot +
		styleOutLabel.Render("Subagents") + styleOutCount.Render(fmt.Sprintf("%d", nAgents)) +
		dot +
		styleOutLabel.Render("Skills") + styleOutCount.Render(fmt.Sprintf("%d", nSkills)))
	fmt.Println()
}

// ── doctor / verify ──────────────────────────────────────────────────────────

// CheckLine prints one diagnostic line: ✓ / ✗ / ⚡ (auto-fixed).
func CheckLine(ok, fixed bool, label, hint string) {
	switch {
	case ok:
		fmt.Printf("  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(label))
	case fixed:
		fmt.Printf("  %s  %s\n", styleOutWarn.Render("⚡"), styleOutValue.Render(label)+" "+styleOutMuted.Render("(auto-fixed)"))
	default:
		line := fmt.Sprintf("  %s  %s", styleOutFail.Render("✗"), styleOutValue.Render(label))
		if hint != "" {
			line += "  " + styleOutHint.Render("→ "+hint)
		}
		fmt.Println(line)
	}
}

// DoctorItem is one check result for BuildDoctorContent.
type DoctorItem struct {
	Label string
	Hint  string
	OK    bool
	Fixed bool
}

// BuildDoctorContent returns the doctor panel content string.
func BuildDoctorContent(items []DoctorItem, pass, fail, fixed int) string {
	var b strings.Builder
	for _, it := range items {
		switch {
		case it.Fixed:
			fmt.Fprintf(&b, "  %s  %s\n", styleOutWarn.Render("⚡"), styleOutValue.Render(it.Label+" (auto-corrigé)"))
		case it.OK:
			fmt.Fprintf(&b, "  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(it.Label))
		default:
			line := fmt.Sprintf("  %s  %s", styleOutFail.Render("✗"), styleOutValue.Render(it.Label))
			if it.Hint != "" {
				line += "  " + styleOutHint.Render("→ "+it.Hint)
			}
			fmt.Fprintln(&b, line)
		}
	}
	fmt.Fprintln(&b)
	fmt.Fprintln(&b, styleDivider.Render("  "+strings.Repeat("─", 52)))
	remaining := fail - fixed
	parts := []string{styleOutOK.Render(fmt.Sprintf("%d passé(s)", pass))}
	if remaining > 0 {
		parts = append(parts, styleOutFail.Render(fmt.Sprintf("%d échoué(s)", remaining)))
	}
	if fixed > 0 {
		parts = append(parts, styleOutWarn.Render(fmt.Sprintf("%d corrigé(s)", fixed)))
	}
	fmt.Fprintln(&b, "  "+strings.Join(parts, styleOutDim.Render("  ·  ")))
	if remaining > 0 {
		fmt.Fprintln(&b)
		fmt.Fprintf(&b, "  %s\n", styleOutHint.Render("→ ulk doctor --fix  pour corriger automatiquement"))
	}
	fmt.Fprintln(&b)
	return b.String()
}

// PrintDoctorSummary prints the pass/fail/fixed summary line.
func PrintDoctorSummary(pass, fail, fixed int) {
	fmt.Println()
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 52)))
	parts := []string{
		styleOutOK.Render(fmt.Sprintf("%d passé(s)", pass)),
	}
	if fail > 0 {
		parts = append(parts, styleOutFail.Render(fmt.Sprintf("%d échoué(s)", fail)))
	}
	if fixed > 0 {
		parts = append(parts, styleOutWarn.Render(fmt.Sprintf("%d corrigé(s)", fixed)))
	}
	fmt.Println("  " + strings.Join(parts, styleOutDim.Render("  ·  ")))
	fmt.Println()
}

// ── check ────────────────────────────────────────────────────────────────────

// ToolEntry is one row in the CLI tools list.
type ToolEntry struct {
	Name  string
	Hint  string
	Found bool
	Path  string
}

// PrintCheckTools prints the CLI tools grid for `ulk check`.
func PrintCheckTools(tools []ToolEntry, agents []AgentImpact) {
	fmt.Println()
	for _, t := range tools {
		if t.Found {
			fmt.Printf("  %s  %-16s%s\n",
				styleOutOK.Render("✓"),
				styleOutValue.Render(t.Name),
				styleOutMuted.Render(t.Path))
		} else {
			impact := agentImpactFor(t.Name, agents)
			line := fmt.Sprintf("  %s  %-16s%s",
				styleOutMuted.Render("○"),
				styleOutMuted.Render(t.Name),
				styleOutHint.Render(t.Hint+" — non trouvé"))
			if impact != "" {
				line += " " + styleOutFail.Render(impact)
			}
			fmt.Println(line)
		}
	}
}

// AgentImpact carries the CLI-to-agent impact info for --impact mode.
type AgentImpact struct {
	Command string
	Agents  []string
}

func agentImpactFor(cmd string, impacts []AgentImpact) string {
	for _, a := range impacts {
		if a.Command == cmd && len(a.Agents) > 0 {
			return fmt.Sprintf("[%d agent(s): %s]", len(a.Agents), strings.Join(a.Agents, ", "))
		}
	}
	return ""
}

// PrintCheckSummary prints the found/total count.
func PrintCheckSummary(found, total int) {
	fmt.Println()
	if found == total {
		fmt.Printf("  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(fmt.Sprintf("%d/%d outils trouvés", found, total)))
	} else {
		fmt.Printf("  %s  %s\n",
			styleOutWarn.Render("!"),
			styleOutValue.Render(fmt.Sprintf("%d/%d outils trouvés", found, total)))
	}
	fmt.Println()
}

// PrintCheckSkills prints the installed skills list.
func PrintCheckSkills(skills []string) {
	for _, s := range skills {
		fmt.Printf("  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(s))
	}
	if len(skills) == 0 {
		fmt.Printf("  %s  %s\n", styleOutMuted.Render("○"), styleOutMuted.Render("aucune skill ulk — lancez ulk install"))
	} else {
		fmt.Println()
		fmt.Printf("  %s skill(s)\n", styleOutCount.Render(fmt.Sprintf("%d", len(skills))))
	}
	fmt.Println()
}

// ── clean ─────────────────────────────────────────────────────────────────────

// PrintOrphanReport prints the orphan report for `ulk clean`.
func PrintOrphanReport(r *installer.OrphanReport) {
	if len(r.Commands) > 0 {
		fmt.Printf("  %s %s\n",
			styleOutChanged.Render("Commands"),
			styleOutDim.Render(fmt.Sprintf("(%d)", len(r.Commands))))
		for _, rel := range r.Commands {
			fmt.Printf("    %s  %s\n", styleOutDim.Render("·"), styleOutMuted.Render("commands/ulk/"+rel))
		}
		fmt.Println()
	}
	if len(r.Agents) > 0 {
		fmt.Printf("  %s %s\n",
			styleOutChanged.Render("Agents"),
			styleOutDim.Render(fmt.Sprintf("(%d)", len(r.Agents))))
		for _, name := range r.Agents {
			fmt.Printf("    %s  %s\n", styleOutDim.Render("·"), styleOutMuted.Render("agents/"+name))
		}
		fmt.Println()
	}
	if len(r.Skills) > 0 {
		fmt.Printf("  %s %s\n",
			styleOutChanged.Render("Skills"),
			styleOutDim.Render(fmt.Sprintf("(%d)", len(r.Skills))))
		for _, name := range r.Skills {
			fmt.Printf("    %s  %s\n", styleOutDim.Render("·"), styleOutMuted.Render("skills/"+name+"/"))
		}
		fmt.Println()
	}
}

// PrintCleanDryRun prints the dry-run footer.
func PrintCleanDryRun(n int) {
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 52)))
	fmt.Printf("  %s  %s\n",
		styleOutWarn.Render("~"),
		styleOutValue.Render(fmt.Sprintf("%d orphelin(s) détecté(s)", n))+
			"  "+styleOutHint.Render("→ lancez ulk clean pour supprimer"))
	fmt.Println()
}

// PrintCleanDone prints the success footer after actual removal.
func PrintCleanDone(n int) {
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 52)))
	fmt.Printf("  %s  %s\n",
		styleOutOK.Render("✓"),
		styleOutValue.Render(fmt.Sprintf("%d orphelin(s) supprimé(s)", n)))
	fmt.Println()
}

// PrintCleanAlreadyClean prints when there is nothing to clean.
func PrintCleanAlreadyClean() {
	fmt.Printf("  %s  %s\n",
		styleOutOK.Render("✓"),
		styleOutValue.Render("Installation propre — aucun orphelin trouvé"))
	fmt.Println()
}

// ── skills list ──────────────────────────────────────────────────────────────

// SkillSource is one row for PrintSkillsList.
type SkillSource struct {
	Slug    string
	Type    string
	License string
	Source  string
}

// PrintSkillsList prints the skill sources table.
func PrintSkillsList(sources []SkillSource) {
	colSlug := 28
	colType := 10
	colLic := 8
	header := fmt.Sprintf("  %-*s  %-*s  %-*s  %s",
		colSlug, "SLUG", colType, "TYPE", colLic, "LICENCE", "SOURCE")
	fmt.Println(styleOutDim.Render(header))
	fmt.Println(styleOutDim.Render("  " + strings.Repeat("─", 52)))
	for _, s := range sources {
		slug := styleOutValue.Render(s.Slug)
		typ := styleOutMuted.Render(s.Type)
		lic := styleOutMuted.Render(s.License)
		src := styleOutHint.Render(s.Source)
		fmt.Printf("  %-*s  %-*s  %-*s  %s\n",
			colSlug+lipgloss.Width(slug)-len(s.Slug), slug,
			colType+lipgloss.Width(typ)-len(s.Type), typ,
			colLic+lipgloss.Width(lic)-len(s.License), lic,
			src)
	}
	fmt.Println()
	fmt.Printf("  %s source(s)\n", styleOutCount.Render(fmt.Sprintf("%d", len(sources))))
	fmt.Println()
}

// ── rollback ─────────────────────────────────────────────────────────────────

// PrintRollbackInfo prints the backup card for `ulk rollback`.
func PrintRollbackInfo(info *installer.BackupInfo) {
	label := func(s string) string { return styleOutLabel.Render(s) }
	val := func(s string) string { return styleOutValue.Render(s) }
	fmt.Printf("  %s%s\n", label("Chemin"), val(info.Path))
	fmt.Printf("  %s%s\n", label("Version"), val(info.Version))
	fmt.Printf("  %s%s\n", label("Créée"), val(info.CreatedAt.Format("2006-01-02 15:04:05 UTC")))
	fmt.Println()
}

// PrintRollbackDryRun prints the dry-run footer.
func PrintRollbackDryRun() {
	fmt.Printf("  %s  %s\n",
		styleOutWarn.Render("~"),
		styleOutMuted.Render("(dry-run — aucun changement appliqué)"))
	fmt.Println()
}

// PrintRollbackRestoring prints the "restoring" line.
func PrintRollbackRestoring() {
	fmt.Printf("  %s  %s\n",
		styleOutWarn.Render("↻"),
		styleOutValue.Render("Restauration en cours…"))
}

// PrintRollbackDone prints the success message.
func PrintRollbackDone() {
	fmt.Printf("  %s  %s\n",
		styleOutOK.Render("✓"),
		styleOutValue.Render("Rollback terminé — installation précédente restaurée"))
	fmt.Println()
}

// ── update ───────────────────────────────────────────────────────────────────

// PrintUpdateAlreadyUpToDate prints when nothing changed.
func PrintUpdateAlreadyUpToDate() {
	fmt.Printf("  %s  %s\n",
		styleOutOK.Render("✓"),
		styleOutValue.Render("Déjà à jour — aucun changement détecté"))
	fmt.Println()
}

// PrintUpdateChanged prints the list of changed buckets.
func PrintUpdateChanged(changed []string, checkOnly bool) {
	fmt.Printf("  %s bucket(s) modifié(s) :\n",
		styleOutCount.Render(fmt.Sprintf("%d", len(changed))))
	fmt.Println()
	for _, key := range changed {
		fmt.Printf("    %s  %s\n", styleOutChanged.Render("~"), styleOutValue.Render(key))
	}
	fmt.Println()
	if checkOnly {
		fmt.Printf("  %s\n", styleOutHint.Render("→ lancez ulk update pour appliquer"))
		fmt.Println()
	}
}

// PrintUpdateProgress prints one progress line during update (replaces printProgress).
func PrintUpdateProgress(step, detail string) {
	if detail != "" {
		fmt.Printf("  %s  %-20s %s\n",
			styleOutChanged.Render("~"),
			styleOutValue.Render(step),
			styleOutMuted.Render(detail))
	} else {
		fmt.Printf("  %s  %s\n", styleOutChanged.Render("~"), styleOutValue.Render(step))
	}
}

// PrintUpdateDone prints the final success line.
func PrintUpdateDone(cmds, skills, agents int) {
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 52)))
	fmt.Printf("  %s  %s\n",
		styleOutOK.Render("✓"),
		styleOutValue.Render("Mis à jour — ")+
			styleOutCount.Render(fmt.Sprintf("%d", cmds))+styleOutMuted.Render(" commandes  ")+
			styleOutCount.Render(fmt.Sprintf("%d", skills))+styleOutMuted.Render(" skills  ")+
			styleOutCount.Render(fmt.Sprintf("%d", agents))+styleOutMuted.Render(" sous-agents"))
	fmt.Println()
}

// PrintUpdateRestoring prints the rollback message on failure.
func PrintUpdateRestoring() {
	fmt.Printf("  %s  %s\n",
		styleOutFail.Render("✗"),
		styleOutValue.Render("Mise à jour échouée — restauration en cours…"))
}

// PrintUpdateRestored prints after successful auto-rollback.
func PrintUpdateRestored() {
	fmt.Printf("  %s  %s\n",
		styleOutOK.Render("✓"),
		styleOutValue.Render("État précédent restauré"))
}

// ── skills update ─────────────────────────────────────────────────────────────

// PrintSkillsUpdateHeader prints how many skills will be updated.
func PrintSkillsUpdateHeader(n int) {
	fmt.Printf("  %s  %s\n",
		styleOutChanged.Render("↻"),
		styleOutValue.Render(fmt.Sprintf("Mise à jour de %d skill(s) registry…", n)))
	fmt.Println()
}

// PrintSkillsUpdateResult prints one skill update result.
func PrintSkillsUpdateResult(slug string, ok bool, detail string) {
	if ok {
		fmt.Printf("  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(slug))
	} else {
		fmt.Printf("  %s  %s  %s\n",
			styleOutFail.Render("✗"),
			styleOutValue.Render(slug),
			styleOutHint.Render(detail))
	}
}

// PrintSkillsDocSources prints the manual-update notice for docs-type skills.
func PrintSkillsDocSources(sources []SkillSource) {
	fmt.Println()
	fmt.Printf("  %s skill(s) de type docs — mise à jour manuelle :\n",
		styleOutCount.Render(fmt.Sprintf("%d", len(sources))))
	fmt.Println()
	for _, s := range sources {
		fmt.Printf("  %s  %s  %s\n",
			styleOutWarn.Render("~"),
			styleOutValue.Render(s.Slug),
			styleOutHint.Render("→ "+s.Source))
	}
	fmt.Println()
	fmt.Printf("  %s\n", styleOutMuted.Render("ulk skills regen <slug> — bientôt disponible"))
	fmt.Println()
}

// PrintSkillsUpdateDone prints the final success count.
func PrintSkillsUpdateDone(ok int) {
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 52)))
	fmt.Printf("  %s  %s\n",
		styleOutOK.Render("✓"),
		styleOutValue.Render(fmt.Sprintf("%d skill(s) mis à jour", ok)))
	fmt.Println()
}

// ── verify ────────────────────────────────────────────────────────────────────

// PrintVerifyHeader prints the `ulk verify` opening line.
func PrintVerifyHeader() {
	fmt.Printf("  %s  %s\n",
		styleOutChanged.Render("↻"),
		styleOutValue.Render("Vérification de l'installation…"))
	fmt.Println()
}

// PrintVerifySummary prints the verify pass/fail summary.
func PrintVerifySummary(pass, fail int) {
	fmt.Println()
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 52)))
	if fail == 0 {
		fmt.Printf("  %s  %s\n",
			styleOutOK.Render("✓"),
			styleOutValue.Render(fmt.Sprintf("%d vérification(s) passée(s)", pass)))
	} else {
		fmt.Printf("  %s  %s  %s  %s\n",
			styleOutFail.Render("✗"),
			styleOutOK.Render(fmt.Sprintf("%d passée(s)", pass)),
			styleOutDim.Render("·"),
			styleOutFail.Render(fmt.Sprintf("%d échouée(s)", fail)))
	}
	fmt.Println()
}

// PrintVerifyOptional prints the optional LLM section header.
func PrintVerifyOptional() {
	fmt.Println()
	fmt.Printf("  %s\n", styleOutDim.Render("LLM local (optionnel — 0 token Claude)"))
	fmt.Println()
}

// PrintVerifyOptionalItem prints one optional LLM tool line.
func PrintVerifyOptionalItem(ok bool, name, hint string) {
	if ok {
		fmt.Printf("  %s  %s\n", styleOutOK.Render("✓"), styleOutValue.Render(name))
	} else {
		fmt.Printf("  %s  %-18s%s\n",
			styleOutMuted.Render("○"),
			styleOutMuted.Render(name),
			styleOutHint.Render(hint))
	}
}

// ── shared helpers ────────────────────────────────────────────────────────────

// PrintCmd renders a command suggestion in the Done-screen style.
func PrintCmd(cmd string) string {
	return styleOutCmd.Render(cmd)
}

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
