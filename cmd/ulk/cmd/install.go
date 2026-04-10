package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/config"
	"github.com/izo/ulk/internal/styles"
	"github.com/spf13/cobra"
)

// ── Flags ─────────────────────────────────────────────────────────────────────

type installFlags struct {
	global            bool
	withVPS           bool
	withTeams         bool
	withCommunity     bool
	withMemoryLoop    bool
	withSimplifyHook  bool
	withAddySkills    bool
	checkToolsOnly    bool
	verifyOnly        bool
}

var iFlags installFlags

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Installer les agents et skills ulk",
	Long: `Installe ulk dans ~/.claude/commands/ulk (symlinks par défaut).

Exemples:
  ulk install                     # symlinks (mode dev)
  ulk install --global            # copie globale
  ulk install --with-vps          # avec agents VPS
  ulk install --with-teams        # activer Agent Teams
  ulk install --with-community-skills
  ulk install --check-tools       # diagnostic CLI seulement
  ulk install --verify            # vérification seulement`,
	RunE: runInstall,
}

func init() {
	f := installCmd.Flags()
	f.BoolVarP(&iFlags.global, "global", "g", false, "Copie globale au lieu de symlinks")
	f.BoolVar(&iFlags.withVPS, "with-vps", false, "Inclure les agents VPS")
	f.BoolVar(&iFlags.withTeams, "with-teams", false, "Activer Agent Teams (swarm multi-agents)")
	f.BoolVar(&iFlags.withCommunity, "with-community-skills", false, "Installer les skills communautaires")
	f.BoolVar(&iFlags.withMemoryLoop, "with-memory-loop", false, "Copier les hooks Memory Loop")
	f.BoolVar(&iFlags.withSimplifyHook, "with-simplify-hook", false, "Copier le hook simplify-ignore")
	f.BoolVar(&iFlags.withAddySkills, "with-addy-skills", false, "Installer addyosmani/agent-skills")
	f.BoolVar(&iFlags.checkToolsOnly, "check-tools", false, "Exécuter uniquement le diagnostic CLI")
	f.BoolVarP(&iFlags.verifyOnly, "verify", "v", false, "Vérifier l'installation existante")
}

// ── Spinner model ─────────────────────────────────────────────────────────────

type spinModel struct {
	spinner spinner.Model
	label   string
	done    bool
	result  string
	err     error
}

type doneMsg struct {
	result string
	err    error
}

func newSpinModel(label string) spinModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(styles.ColorCyan)
	return spinModel{spinner: s, label: label}
}

func (m spinModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m spinModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case doneMsg:
		m.done = true
		m.result = msg.result
		m.err = msg.err
		return m, tea.Quit
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m spinModel) View() string {
	if m.done {
		return ""
	}
	return "\n  " + m.spinner.View() + " " + styles.Dim.Render(m.label) + "\n"
}

// runWithSpinner runs fn in background while showing a spinner.
func runWithSpinner(label string, fn func() (string, error)) (string, error) {
	m := newSpinModel(label)
	p := tea.NewProgram(m)

	go func() {
		result, err := fn()
		p.Send(doneMsg{result: result, err: err})
	}()

	finalModel, err := p.Run()
	if err != nil {
		return "", err
	}
	fm := finalModel.(spinModel)
	return fm.result, fm.err
}

// ── Copy helpers ──────────────────────────────────────────────────────────────

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}

	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err = out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFile(path, target)
	})
}

// ── Install directory ─────────────────────────────────────────────────────────

func installDir(srcCommands, targetDir string, mode string, withVPS bool) error {
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(srcCommands)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if entry.Name() == "vps" && !withVPS {
			continue
		}

		srcPath := filepath.Join(srcCommands, entry.Name())
		dstPath := filepath.Join(targetDir, entry.Name())

		if mode == "symlink" {
			_ = os.Remove(dstPath)
			if err := os.Symlink(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	// Root-level .md files
	mdEntries, _ := filepath.Glob(filepath.Join(srcCommands, "*.md"))
	for _, md := range mdEntries {
		dst := filepath.Join(targetDir, filepath.Base(md))
		if mode == "symlink" {
			_ = os.Remove(dst)
			_ = os.Symlink(md, dst)
		} else {
			_ = copyFile(md, dst)
		}
	}

	// Agent files without numeric prefix → root level
	agentsDir := filepath.Join(srcCommands, "agents")
	if entries2, err := os.ReadDir(agentsDir); err == nil {
		for _, e := range entries2 {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			// Skip numeric-prefixed (e.g. 08-2b3.md) and meta files
			if len(name) > 2 && name[0] >= '0' && name[0] <= '9' && name[1] >= '0' && name[1] <= '9' {
				continue
			}
			if name == "CLAUDE.md" || name == "Readme.md" {
				continue
			}
			dst := filepath.Join(targetDir, name)
			if _, err := os.Lstat(dst); err == nil {
				continue // don't overwrite
			}
			src := filepath.Join(agentsDir, name)
			if mode == "symlink" {
				_ = os.Symlink(src, dst)
			} else {
				_ = copyFile(src, dst)
			}
		}
	}
	return nil
}

// ── Subagents ─────────────────────────────────────────────────────────────────

func installSubagents(srcAgents, targetDir, mode string) int {
	entries, err := os.ReadDir(srcAgents)
	if err != nil {
		return 0
	}

	count := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		src := filepath.Join(srcAgents, e.Name())
		dst := filepath.Join(targetDir, "ulk-"+e.Name())
		_ = os.Remove(dst)
		if mode == "symlink" {
			if err := os.Symlink(src, dst); err == nil {
				count++
			}
		} else {
			if err := copyFile(src, dst); err == nil {
				count++
			}
		}
	}
	return count
}

// ── Skills ────────────────────────────────────────────────────────────────────

func installSkills(srcSkills, targetDir, mode string) int {
	entries, err := os.ReadDir(srcSkills)
	if err != nil {
		return 0
	}

	count := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		skillFile := filepath.Join(srcSkills, e.Name(), "SKILL.md")
		if _, err := os.Stat(skillFile); err != nil {
			continue
		}
		src := filepath.Join(srcSkills, e.Name())
		dst := filepath.Join(targetDir, "ulk-"+e.Name())
		_ = os.RemoveAll(dst)
		if mode == "symlink" {
			if err := os.Symlink(src, dst); err == nil {
				count++
			}
		} else {
			if err := copyDir(src, dst); err == nil {
				count++
			}
		}
	}
	return count
}

// ── Agent Teams activation ────────────────────────────────────────────────────

func enableAgentTeams(settingsFile string) error {
	data := map[string]interface{}{}
	if b, err := os.ReadFile(settingsFile); err == nil {
		_ = json.Unmarshal(b, &data)
	}

	env, ok := data["env"].(map[string]interface{})
	if !ok {
		env = map[string]interface{}{}
	}
	env["CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS"] = "1"
	data["env"] = env

	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(settingsFile, append(b, '\n'), 0644)
}

// ── Community skills ──────────────────────────────────────────────────────────

func installCommunitySkills() {
	fmt.Println(styles.Box("Skills communautaires"))

	npx, err := exec.LookPath("npx")
	if err != nil {
		fmt.Println(styles.ItemWarn("npx non disponible — skills communautaires ignorés"))
		return
	}

	skills := []struct{ repo, skill string }{
		{"anthropics/skills", "frontend-design"},
		{"vercel-labs/agent-skills", "react-best-practices"},
		{"vercel-labs/skills", "find-skills"},
	}

	for _, s := range skills {
		fmt.Println(styles.ItemInfo("Installation " + s.skill + " (" + s.repo + ")..."))
		cmd := exec.Command(npx, "skills", "add", s.repo, "--skill", s.skill, "-a", "claude-code", "-g", "-y")
		if err := cmd.Run(); err != nil {
			fmt.Println(styles.ItemWarn(s.skill + ": échec (installer manuellement)"))
		} else {
			fmt.Println(styles.ItemOk(s.skill + " installé"))
		}
	}

	// shadcn/ui
	fmt.Println(styles.ItemInfo("Installation shadcn/ui skill..."))
	var shadcnCmd *exec.Cmd
	if bunx, err := exec.LookPath("bunx"); err == nil {
		shadcnCmd = exec.Command(bunx, "--bun", "skills", "add", "shadcn/ui")
	} else {
		shadcnCmd = exec.Command(npx, "skills", "add", "shadcn/ui")
	}
	if err := shadcnCmd.Run(); err != nil {
		fmt.Println(styles.ItemWarn("shadcn/ui: échec (bunx --bun skills add shadcn/ui)"))
	} else {
		fmt.Println(styles.ItemOk("shadcn/ui installé"))
	}
}

// ── File counts ───────────────────────────────────────────────────────────────

func countMD(dir string) int {
	count := 0
	_ = filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.HasSuffix(info.Name(), ".md") {
			count++
		}
		return nil
	})
	return count
}

// ── Main run ──────────────────────────────────────────────────────────────────

func runInstall(cmd *cobra.Command, _ []string) error {
	scriptDir, err := findScriptDir()
	if err != nil {
		return fmt.Errorf("impossible de localiser le répertoire ulk: %w", err)
	}

	if iFlags.verifyOnly {
		return runVerifyCmd(cmd, nil)
	}
	if iFlags.checkToolsOnly {
		return runCheckCmd(cmd, nil)
	}

	fmt.Println(styles.Header("AI Development Toolkit"))

	mode := "symlink"
	if iFlags.global {
		mode = "copy"
	}

	// Mode info
	if mode == "symlink" {
		fmt.Println("  " + styles.Dim.Render("Mode:") + " " + styles.Green.Render("symlink") + " " + styles.Dim.Render("(dev)"))
	} else {
		fmt.Println("  " + styles.Dim.Render("Mode:") + " " + styles.Yellow.Render("copy") + " " + styles.Dim.Render("(global)"))
	}
	if iFlags.withVPS {
		fmt.Println("  " + styles.Dim.Render("VPS:  ") + " " + styles.Green.Render("inclus"))
	} else {
		fmt.Println("  " + styles.Dim.Render("VPS:  ") + " " + styles.Dim.Render("non inclus"))
	}
	if iFlags.withTeams {
		fmt.Println("  " + styles.Dim.Render("Teams:") + " " + styles.Green.Render("activé"))
	} else {
		fmt.Println("  " + styles.Dim.Render("Teams:") + " " + styles.Dim.Render("non activé (--with-teams)"))
	}

	fmt.Println(styles.Box("Installation"))

	commandsSrc := filepath.Join(scriptDir, "commands")
	if _, err := os.Stat(commandsSrc); err != nil {
		fmt.Println(styles.ItemError("Dossier commands/ non trouvé"))
		return fmt.Errorf("commands/ introuvable dans %s", scriptDir)
	}

	_, err = runWithSpinner("Création de ~/.claude/commands...", func() (string, error) {
		return "", os.MkdirAll(config.CommandsDir, 0755)
	})
	if err != nil {
		return err
	}
	fmt.Println(styles.ItemOk("Dossier ~/.claude/commands"))

	// Clean legacy
	cleaned := false
	for _, legacy := range config.LegacyDirs {
		if _, err := os.Lstat(legacy); err == nil {
			_ = os.RemoveAll(legacy)
			cleaned = true
		}
	}
	if _, err := os.Lstat(config.ULKDir); err == nil {
		_ = os.RemoveAll(config.ULKDir)
	}
	if cleaned {
		fmt.Println(styles.ItemOk("Anciennes installations nettoyées"))
	}

	// Install commands
	_, err = runWithSpinner("Installation des commandes...", func() (string, error) {
		return "", installDir(commandsSrc, config.ULKDir, mode, iFlags.withVPS)
	})
	if err != nil {
		return fmt.Errorf("installation échouée: %w", err)
	}

	if mode == "symlink" {
		fmt.Println(styles.ItemOk("Symlinks créés"))
	} else {
		// Write version file
		out, _ := exec.Command("git", "-C", scriptDir, "rev-parse", "--short", "HEAD").Output()
		version := strings.TrimSpace(string(out))
		if version == "" {
			version = "unknown"
		}
		_ = os.WriteFile(filepath.Join(config.ULKDir, ".version"), []byte(version), 0644)
		fmt.Println(styles.ItemOk("Fichiers copiés"))
	}

	// Subagents
	agentsSrc := filepath.Join(scriptDir, ".claude", "agents")
	if _, err := os.Stat(agentsSrc); err == nil {
		_ = os.MkdirAll(config.AgentsDir, 0755)
		n := installSubagents(agentsSrc, config.AgentsDir, mode)
		if n > 0 {
			fmt.Println(styles.ItemOk(fmt.Sprintf("Subagents mémoire: %d installés (~/.claude/agents/)", n)))
		}
	}

	// Verify count
	installed := countMD(filepath.Join(config.ULKDir, "agents"))
	if installed > 20 {
		fmt.Println(styles.ItemOk(fmt.Sprintf("Vérification: %d fichiers agents détectés", installed)))
	} else {
		fmt.Println(styles.ItemWarn(fmt.Sprintf("Vérification: seulement %d fichiers (vérifiez l'installation)", installed)))
	}

	// Skills
	skillsSrc := filepath.Join(scriptDir, "skills")
	if _, err := os.Stat(skillsSrc); err == nil {
		_ = os.MkdirAll(config.SkillsDir, 0755)
		n := installSkills(skillsSrc, config.SkillsDir, mode)
		if n > 0 {
			fmt.Println(styles.ItemOk(fmt.Sprintf("Skills CLI: %d installés (~/.claude/skills/)", n)))
		}
	}

	// Community skills
	if iFlags.withCommunity {
		installCommunitySkills()
	}

	// Addy skills
	if iFlags.withAddySkills {
		fmt.Println(styles.Box("Addy Skills"))
		claudeBin, err := exec.LookPath("claude")
		if err != nil {
			fmt.Println(styles.ItemWarn("CLI claude non disponible — addy skills ignorés"))
		} else {
			fmt.Println(styles.ItemInfo("Installation addyosmani/agent-skills..."))
			out := exec.Command(claudeBin, "plugin", "marketplace", "add", "addyosmani/agent-skills")
			if err := out.Run(); err != nil {
				fmt.Println(styles.ItemWarn("addyosmani/agent-skills: échec marketplace"))
			} else {
				fmt.Println(styles.ItemOk("addyosmani/agent-skills installé"))
			}
		}
	}

	// CLI diagnostic (compact)
	fmt.Println(styles.Box("Diagnostic CLI"))
	_ = runCheckCompact(scriptDir)

	// Memory loop hook
	if iFlags.withMemoryLoop {
		fmt.Println(styles.Box("Memory Loop"))
		installHook(scriptDir, "memory-loop.json", "", false)
	}

	// Simplify hook
	if iFlags.withSimplifyHook {
		fmt.Println(styles.Box("Simplify Hook"))
		installHook(scriptDir, "simplify-ignore.json", "simplify-ignore.sh", true)
	}

	// Agent Teams
	if iFlags.withTeams {
		if err := enableAgentTeams(config.SettingsFile); err != nil {
			fmt.Println(styles.ItemWarn("Agent Teams: activation manuelle requise"))
		} else {
			fmt.Println(styles.ItemOk("Agent Teams activé (~/.claude/settings.json)"))
		}
	}

	// Stats
	printInstallStats(scriptDir)

	// Footer
	fmt.Println(styles.Sep)
	fmt.Println(styles.ItemOk(styles.Bold.Render("Installation réussie")))
	fmt.Println()
	if mode == "symlink" {
		fmt.Println("  " + styles.Dim.Render("Mise à jour:") + " git pull")
	} else {
		fmt.Println("  " + styles.Dim.Render("Mise à jour:") + " ulk:update")
	}
	fmt.Println()
	fmt.Println("  " + styles.Dim.Render("Vérifier:") + "     ulk verify")
	fmt.Println("  " + styles.Dim.Render("Aide:") + "         " + styles.Cyan.Render("CLAUDE.md"))
	fmt.Println()

	return nil
}

// installHook copies hook files from .claude/hooks-examples/ to ~/.claude/hooks-examples/
func installHook(scriptDir, jsonFile, shFile string, chmod bool) {
	src := filepath.Join(scriptDir, ".claude", "hooks-examples")
	dst := filepath.Join(config.Home, ".claude", "hooks-examples")
	_ = os.MkdirAll(dst, 0755)

	for _, f := range []string{jsonFile, shFile, "README.md"} {
		if f == "" {
			continue
		}
		srcF := filepath.Join(src, f)
		if _, err := os.Stat(srcF); err != nil {
			continue
		}
		dstF := filepath.Join(dst, f)
		_ = os.Remove(dstF)
		_ = copyFile(srcF, dstF)
		if chmod && strings.HasSuffix(f, ".sh") {
			_ = os.Chmod(dstF, 0755)
		}
	}
	fmt.Println(styles.ItemOk("Hook copié : ~/.claude/hooks-examples/" + jsonFile))
	fmt.Println(styles.ItemInfo("Fusionner manuellement le bloc 'hooks' dans ~/.claude/settings.json"))
}

// printInstallStats shows the command count table.
func printInstallStats(scriptDir string) {
	commandsSrc := filepath.Join(scriptDir, "commands")
	fmt.Println(styles.Box("Commandes installées"))
	fmt.Println()

	cats := []struct{ name, dir string }{
		{"Agents", "agents"},
		{"Analyze", "analyze"},
		{"Deploy", "deploy"},
		{"Frontend", "frontend"},
		{"Test", "test"},
	}
	for _, c := range cats {
		n := countMD(filepath.Join(commandsSrc, c.dir))
		fmt.Println(styles.StatRow(c.name, fmt.Sprintf("%d", n), styles.ColorGreen))
	}

	if iFlags.withVPS {
		n := countMD(filepath.Join(commandsSrc, "vps"))
		fmt.Println(styles.StatRow("VPS", fmt.Sprintf("%d", n), styles.ColorGreen))
	} else {
		fmt.Println(styles.StatRow("VPS", "—", lipgloss.Color("")))
	}

	memAgents := countFiles(config.AgentsDir, "ulk-", ".md")
	if memAgents > 0 {
		fmt.Println(styles.StatRow("Memory", fmt.Sprintf("%d subagents", memAgents), styles.ColorGreen))
	}
	fmt.Println()

	fmt.Println(styles.Box("Usage"))
	fmt.Println()
	rows := [][2]string{
		{"Point d'entrée", styles.Cyan.Render("ulk:bruce") + " " + styles.Dim.Render("ou \"bruce\"")},
		{"Doc pipeline", styles.Cyan.Render("ulk:shuri") + " " + styles.Dim.Render("(spec → todo → sync)")},
		{"Code audit", styles.Cyan.Render("ulk:vision")},
		{"Fix erreurs", styles.Cyan.Render("ulk:robocop")},
		{"Orchestrateur", styles.Cyan.Render("ulk:blackemperor")},
		{"Checkpoint", styles.Cyan.Render("ulk:2b3") + " " + styles.Dim.Render("(fin de session)")},
	}
	for _, r := range rows {
		fmt.Printf("  %s   %s\n", styles.Dim.Render(r[0]), r[1])
	}
	fmt.Println()
	fmt.Println("  " + styles.Bold.Render("Features Claude Code natives :"))

	natives := [][2]string{
		{"/batch", "Exécution autonome"},
		{"Memory", "Mémoire persistante"},
		{"/schedule", "Audits planifiés"},
		{"Code Review", "Quality gate PR-level"},
	}
	for _, n := range natives {
		fmt.Printf("  %s  %s %s\n",
			styles.Dim.Render(n[0]),
			styles.Green.Render("✓"),
			styles.Dim.Render(n[1]),
		)
	}
	if iFlags.withTeams {
		fmt.Printf("  %s  %s\n",
			styles.Dim.Render("Agent Teams"),
			styles.Green.Render("activé"),
		)
	}
	fmt.Println()

	// Give compiler a hint that time is used
	_ = time.Second
}

// countFiles counts files in dir whose name has prefix and suffix.
func countFiles(dir, prefix, suffix string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), suffix) {
			n++
		}
	}
	return n
}

// findScriptDir returns the directory of the ulk repository (parent of cmd/ulk).
func findScriptDir() (string, error) {
	// Walk up from current binary location or working directory to find install.sh
	start, _ := os.Getwd()
	for dir := start; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "commands")); err == nil {
			return dir, nil
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	// Fallback: assume running from repo root
	if _, err := os.Stat(filepath.Join(start, "commands")); err == nil {
		return start, nil
	}
	return "", fmt.Errorf("répertoire ulk non trouvé (assurez-vous d'exécuter depuis le repo)")
}
