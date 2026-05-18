package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/izo/ulk/internal/installer"
	"github.com/izo/ulk/internal/registry"
	"github.com/izo/ulk/tui"
	"github.com/spf13/cobra"
)

func init() {
	statusCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(verifyCmd)
	rootCmd.AddCommand(checkCmd)
}

// ── status ──────────────────────────────────────────────────────────────────

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show installed version, modules and counts",
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, _ []string) error {
	jsonOut, _ := cmd.Flags().GetBool("json")

	state, err := installer.Load()
	if err != nil {
		if jsonOut {
			fmt.Println(`{"installed":false}`)
			return nil
		}
		fmt.Println("ulk is not installed. Run `ulk install` to get started.")
		return nil
	}

	claudeDir, _ := resolveClaudeDir()
	nCmds, _ := countFiles(filepath.Join(claudeDir, "commands", "ulk"), ".md")
	nAgents := countGlob(filepath.Join(claudeDir, "agents"), "ulk-*.md")
	nSkills := countSkills(claudeDir)

	if jsonOut {
		out := map[string]any{
			"installed": true,
			"version":   state.Version,
			"commands":  nCmds,
			"agents":    nAgents,
			"skills":    nSkills,
			"modules":   state.Modules,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}

	tui.PrintStatusCounts(nCmds, nAgents, nSkills)
	fmt.Print(tui.RenderModuleTable(state))
	return nil
}

// ── verify ──────────────────────────────────────────────────────────────────

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify the current installation",
	RunE:  runVerify,
}

func runVerify(_ *cobra.Command, _ []string) error {
	claudeDir, _ := resolveClaudeDir()
	ulkDir := filepath.Join(claudeDir, "commands", "ulk")

	pass, fail := 0, 0
	check := func(label string, ok bool, detail string) {
		if ok {
			pass++
		} else {
			fail++
		}
		fullLabel := label
		if detail != "" {
			fullLabel = label + "  " + detail
		}
		tui.CheckLine(ok, false, fullLabel, "")
	}

	tui.PrintVerifyHeader()

	// Paths
	check("Commands dir", dirExists(ulkDir), ulkDir)
	check("bruce.md", fileExists(filepath.Join(ulkDir, "agents", "bruce.md")) ||
		fileExists(filepath.Join(ulkDir, "bruce.md")), "")
	check("godspeed.md", fileExists(filepath.Join(ulkDir, "agents", "00-godspeed.md")) ||
		fileExists(filepath.Join(ulkDir, "00-godspeed.md")), "")

	nAgents := countGlob(filepath.Join(claudeDir, "agents"), "ulk-*.md")
	check("Subagents", nAgents > 0, fmt.Sprintf("%d memory agents", nAgents))

	nSkills := countUlkSkills(claudeDir)
	check("Skills (ulk)", nSkills > 0, fmt.Sprintf("%d skills", nSkills))

	nCommunity := countCommunitySkills(claudeDir)
	check("Skills (community)", nCommunity > 0, fmt.Sprintf("%d skills", nCommunity))

	// State file
	check("state.json", installer.Exists(), "~/.ulk/state.json")

	// Prerequisites
	fmt.Println()
	nodeVer := cmdOutput("node", "--version")
	check("Node.js", nodeVer != "", nodeVer)

	claudeVer := cmdOutput("claude", "--version")
	check("Claude CLI", claudeVer != "", claudeVer)

	tui.PrintVerifyOptional()
	tui.PrintVerifyOptionalItem(cmdOK("apfel", "-q", "ok"),
		"apfel  Apple Intelligence",
		"brew install Arthur-Ficial/tap/apfel")
	tui.PrintVerifyOptionalItem(ollamaHasGemma(),
		"ollama gemma3:1b  128K ctx",
		"brew install ollama && ollama pull gemma3:1b")

	tui.PrintVerifySummary(pass, fail)
	if fail > 0 {
		return fmt.Errorf("%d vérification(s) échouée(s) — lancez ulk install pour corriger", fail)
	}
	return nil
}

// ── check ───────────────────────────────────────────────────────────────────

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Diagnose available CLI tools and installed skills",
	RunE:  runCheck,
}

func init() {
	checkCmd.Flags().Bool("impact", false, "Show which agents are degraded by missing CLIs")
	checkCmd.Flags().String("source", "", "Override source directory (for --impact)")
	checkCmd.Flags().Bool("json", false, "Output as JSON")
}

// keyTools lists the CLIs shown by `ulk check` in priority order.
var keyTools = []struct {
	name string
	hint string
}{
	{"gh", "GitHub CLI"},
	{"node", "Node.js"},
	{"python3", "Python 3"},
	{"vercel", "Vercel CLI"},
	{"docker", "Docker"},
	{"go", "Go"},
	{"bun", "Bun"},
	{"deno", "Deno"},
	{"neonctl", "Neon DB CLI"},
	{"flyctl", "Fly.io CLI"},
	{"notion", "Notion CLI"},
	{"apfel", "Apple Intelligence LLM"},
	{"ollama", "Ollama LLM"},
}

type checkToolResult struct {
	Name  string `json:"name"`
	Path  string `json:"path,omitempty"`
	Found bool   `json:"found"`
}

func runCheck(cmd *cobra.Command, _ []string) error {
	claudeDir, _ := resolveClaudeDir()
	showImpact, _ := cmd.Flags().GetBool("impact")
	jsonOut, _ := cmd.Flags().GetBool("json")
	sourceOverride, _ := cmd.Flags().GetString("source")

	var reg *registry.CLIRegistry
	if showImpact {
		sourceDir, err := resolveSourceDir(sourceOverride)
		if err == nil {
			regPath := filepath.Join(sourceDir, "framework", "tools", "cli-registry.json")
			reg, _ = registry.LoadCLIRegistry(regPath)
		}
	}

	var results []checkToolResult
	found, total := 0, 0
	for _, t := range keyTools {
		total++
		r := checkToolResult{Name: t.name}
		if p, err := exec.LookPath(t.name); err == nil {
			r.Found = true
			r.Path = p
			found++
		}
		results = append(results, r)
	}

	if jsonOut {
		out := map[string]any{
			"found": found,
			"total": total,
			"tools": results,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}

	tui.PrintTitle("CLI Tools")

	var entries []tui.ToolEntry
	for i, t := range keyTools {
		entries = append(entries, tui.ToolEntry{
			Name:  t.name,
			Hint:  t.hint,
			Found: results[i].Found,
			Path:  results[i].Path,
		})
	}

	var impacts []tui.AgentImpact
	if reg != nil {
		for _, t := range keyTools {
			if agents := impactedAgents(reg, t.name); len(agents) > 0 {
				impacts = append(impacts, tui.AgentImpact{Command: t.name, Agents: agents})
			}
		}
	}
	tui.PrintCheckTools(entries, impacts)
	tui.PrintCheckSummary(found, total)

	if reg != nil {
		printRegistryImpact(reg)
	}

	tui.PrintTitle("Skills installées")
	skillsDir := filepath.Join(claudeDir, "skills")
	var skillNames []string
	for _, prefix := range installer.UlkSkillPrefixes() {
		pattern := filepath.Join(skillsDir, prefix+"*")
		matches, _ := filepath.Glob(pattern)
		for _, m := range matches {
			info, err := os.Stat(m)
			if err != nil || !info.IsDir() {
				continue
			}
			skillNames = append(skillNames, filepath.Base(m))
		}
	}
	tui.PrintCheckSkills(skillNames)
	return nil
}

// impactedAgents returns the list of agents degraded when a CLI is missing.
// It filters out install.sh flag entries (start with "--").
func impactedAgents(reg *registry.CLIRegistry, command string) []string {
	for _, t := range reg.Tools {
		if t.Command != command {
			continue
		}
		var agents []string
		for _, a := range t.RequiredBy {
			if !strings.HasPrefix(a, "--") {
				agents = append(agents, a)
			}
		}
		return agents
	}
	return nil
}

// printRegistryImpact reports missing tools from the full registry that have
// impacted agents, for tools not already shown in the keyTools list.
func printRegistryImpact(reg *registry.CLIRegistry) {
	// build set of already-shown commands
	shown := make(map[string]bool, len(keyTools))
	for _, t := range keyTools {
		shown[t.name] = true
	}

	var lines []string
	for _, t := range reg.Tools {
		if shown[t.Command] {
			continue
		}
		if _, err := exec.LookPath(t.Command); err == nil {
			continue
		}
		var agents []string
		for _, a := range t.RequiredBy {
			if !strings.HasPrefix(a, "--") {
				agents = append(agents, a)
			}
		}
		if len(agents) == 0 {
			continue
		}
		lines = append(lines, fmt.Sprintf("  ❌  %-18s — %d agent(s) dégradé(s): %s",
			t.Command, len(agents), strings.Join(agents, ", ")))
	}

	if len(lines) > 0 {
		fmt.Println()
		fmt.Println("Outils manquants avec impact agent:")
		fmt.Println()
		for _, l := range lines {
			fmt.Println(l)
		}
	}
}

// ── helpers ─────────────────────────────────────────────────────────────────

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func countFiles(dir, ext string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ext) {
			n++
		}
	}
	return n, nil
}

func countGlob(dir, pattern string) int {
	matches, _ := filepath.Glob(filepath.Join(dir, pattern))
	return len(matches)
}

func countSkills(claudeDir string) int {
	return countUlkSkills(claudeDir) + countCommunitySkills(claudeDir)
}

func countUlkSkills(claudeDir string) int {
	return countGlob(filepath.Join(claudeDir, "skills"), "ulk-*")
}

func countCommunitySkills(claudeDir string) int {
	n := 0
	skillsDir := filepath.Join(claudeDir, "skills")
	for _, prefix := range []string{"figma-", "swift-", "flutter-", "addy-", "a11y-", "kepano-", "nothing-"} {
		matches, _ := filepath.Glob(filepath.Join(skillsDir, prefix+"*"))
		for _, m := range matches {
			if info, err := os.Stat(m); err == nil && info.IsDir() {
				n++
			}
		}
	}
	for _, single := range []string{"context-audit", "cwb-app-icon"} {
		if dirExists(filepath.Join(skillsDir, single)) {
			n++
		}
	}
	return n
}

func cmdOutput(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func cmdOK(name string, args ...string) bool {
	return exec.Command(name, args...).Run() == nil
}

func ollamaHasGemma() bool {
	out, err := exec.Command("ollama", "list").Output()
	return err == nil && strings.Contains(string(out), "gemma3:1b")
}
