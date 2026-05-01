package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/izo/ulk/internal/installer"
	"github.com/izo/ulk/tui"
	"github.com/spf13/cobra"
)

func init() {
	statusCmd.Flags().Bool("json", false, "Output as JSON")
	verifyCmd.Flags().Bool("json", false, "Output as JSON")
	checkCmd.Flags().Bool("json", false, "Output as JSON")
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

type statusReport struct {
	Version         string          `json:"version"`
	InstalledAt     string          `json:"installed_at"`
	UpdatedAt       string          `json:"updated_at"`
	ClaudeDir       string          `json:"claude_dir"`
	Commands        int             `json:"commands"`
	Subagents       int             `json:"subagents"`
	Skills          int             `json:"skills"`
	ModulesEnabled  int             `json:"modules_enabled"`
	ModulesDisabled int             `json:"modules_disabled"`
	Modules         map[string]bool `json:"modules"`
}

func runStatus(cmd *cobra.Command, _ []string) error {
	jsonOut, _ := cmd.Flags().GetBool("json")

	state, err := installer.Load()
	if err != nil {
		if jsonOut {
			return json.NewEncoder(os.Stdout).Encode(map[string]string{"error": "not installed"})
		}
		fmt.Println("ulk is not installed. Run `ulk install` to get started.")
		return nil
	}

	claudeDir, _ := resolveClaudeDir()
	nCmds, _ := countFiles(filepath.Join(claudeDir, "commands", "ulk"), ".md")
	nAgents := countGlob(filepath.Join(claudeDir, "agents"), "ulk-*.md")
	nSkills := countSkills(claudeDir)

	if jsonOut {
		enabled, disabled := 0, 0
		for _, m := range installer.All {
			if state.IsEnabled(m.Key) {
				enabled++
			} else {
				disabled++
			}
		}
		rep := statusReport{
			Version:         state.Version,
			InstalledAt:     state.InstalledAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt:       state.UpdatedAt.Format("2006-01-02T15:04:05Z"),
			ClaudeDir:       state.ClaudeDir,
			Commands:        nCmds,
			Subagents:       nAgents,
			Skills:          nSkills,
			ModulesEnabled:  enabled,
			ModulesDisabled: disabled,
			Modules:         state.EnabledMap(),
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}

	fmt.Printf("  Commands : %d\n", nCmds)
	fmt.Printf("  Subagents: %d\n", nAgents)
	fmt.Printf("  Skills   : %d\n", nSkills)
	fmt.Println()
	fmt.Print(tui.RenderModuleTable(state))
	return nil
}

// ── verify ──────────────────────────────────────────────────────────────────

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify the current installation",
	RunE:  runVerify,
}

type verifyCheck struct {
	Label  string `json:"label"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

type verifyReport struct {
	Checks []verifyCheck `json:"checks"`
	Passed int           `json:"passed"`
	Failed int           `json:"failed"`
}

func runVerify(cmd *cobra.Command, _ []string) error {
	jsonOut, _ := cmd.Flags().GetBool("json")
	claudeDir, _ := resolveClaudeDir()
	ulkDir := filepath.Join(claudeDir, "commands", "ulk")

	rep := &verifyReport{}

	check := func(label string, ok bool, detail string) {
		rep.Checks = append(rep.Checks, verifyCheck{Label: label, OK: ok, Detail: detail})
		if ok {
			rep.Passed++
		} else {
			rep.Failed++
		}
		if !jsonOut {
			sym := "✓"
			if !ok {
				sym = "✗"
			}
			if detail == "" {
				fmt.Printf("  %s  %s\n", sym, label)
			} else {
				fmt.Printf("  %s  %-24s %s\n", sym, label, detail)
			}
		}
	}

	if !jsonOut {
		fmt.Println("Verifying installation…")
		fmt.Println()
	}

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

	check("state.json", installer.Exists(), "~/.ulk/state.json")

	nodeVer := cmdOutput("node", "--version")
	check("Node.js", nodeVer != "", nodeVer)

	claudeVer := cmdOutput("claude", "--version")
	check("Claude CLI", claudeVer != "", claudeVer)

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}

	// Optional LLM section (human output only)
	fmt.Println("\nLLM local (optional — 0 Claude tokens):")
	if cmdOK("apfel", "-q", "ok") {
		fmt.Println("  ✓  apfel           Apple Intelligence")
	} else {
		fmt.Println("  ○  apfel           brew install Arthur-Ficial/tap/apfel")
	}
	if ollamaHasGemma() {
		fmt.Println("  ✓  ollama gemma3:1b  128K ctx, long diffs")
	} else {
		fmt.Println("  ○  ollama gemma3:1b  brew install ollama && ollama pull gemma3:1b")
	}

	fmt.Printf("\n%d passed · %d failed\n", rep.Passed, rep.Failed)
	if rep.Failed > 0 {
		return fmt.Errorf("%d check(s) failed — run `ulk install` to fix", rep.Failed)
	}
	return nil
}

// ── check ───────────────────────────────────────────────────────────────────

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Diagnose available CLI tools and installed skills",
	RunE:  runCheck,
}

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

type checkTool struct {
	Name  string `json:"name"`
	Found bool   `json:"found"`
	Path  string `json:"path,omitempty"`
	Hint  string `json:"hint,omitempty"`
}

type checkReport struct {
	Tools       []checkTool `json:"tools"`
	ToolsFound  int         `json:"tools_found"`
	ToolsTotal  int         `json:"tools_total"`
	Skills      []string    `json:"skills"`
	SkillsCount int         `json:"skills_count"`
}

func runCheck(cmd *cobra.Command, _ []string) error {
	jsonOut, _ := cmd.Flags().GetBool("json")
	claudeDir, _ := resolveClaudeDir()

	rep := &checkReport{}

	if !jsonOut {
		fmt.Println("CLI Tools:")
		fmt.Println()
	}

	for _, t := range keyTools {
		rep.ToolsTotal++
		entry := checkTool{Name: t.name, Hint: t.hint}
		if path, err := exec.LookPath(t.name); err == nil {
			entry.Found = true
			entry.Path = path
			rep.ToolsFound++
			if !jsonOut {
				fmt.Printf("  ✓  %-14s %s\n", t.name, path)
			}
		} else if !jsonOut {
			fmt.Printf("  ○  %-14s %s — not found\n", t.name, t.hint)
		}
		rep.Tools = append(rep.Tools, entry)
	}

	if !jsonOut {
		fmt.Printf("\n%d/%d tools found\n\n", rep.ToolsFound, rep.ToolsTotal)
		fmt.Println("Installed skills:")
		fmt.Println()
	}

	skillsDir := filepath.Join(claudeDir, "skills")
	for _, prefix := range installer.UlkSkillPrefixes() {
		matches, _ := filepath.Glob(filepath.Join(skillsDir, prefix+"*"))
		for _, m := range matches {
			info, err := os.Stat(m)
			if err != nil || !info.IsDir() {
				continue
			}
			name := filepath.Base(m)
			rep.Skills = append(rep.Skills, name)
			rep.SkillsCount++
			if !jsonOut {
				fmt.Printf("  ✓  %s\n", name)
			}
		}
	}

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}

	if rep.SkillsCount == 0 {
		fmt.Println("  No ulk skills found — run `ulk install`")
	} else {
		fmt.Printf("\n%d skill(s) installed\n", rep.SkillsCount)
	}
	return nil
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
