package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose and optionally fix the ulk installation",
	Long: `doctor consolidates verify + check and can auto-fix common issues:
  • corrupt or missing state.json
  • schema version outdated (run ulk migrate)
  • missing prerequisite CLIs`,
	RunE: runDoctor,
}

func init() {
	f := doctorCmd.Flags()
	f.Bool("fix", false, "Auto-fix detected issues where possible")
	f.Bool("json", false, "Output result as JSON")
	rootCmd.AddCommand(doctorCmd)
}

type doctorIssue struct {
	Label   string `json:"label"`
	Fixed   bool   `json:"fixed,omitempty"`
	Hint    string `json:"hint,omitempty"`
}

type doctorReport struct {
	Pass   int           `json:"pass"`
	Fail   int           `json:"fail"`
	Fixed  int           `json:"fixed"`
	Issues []doctorIssue `json:"issues,omitempty"`
}

func runDoctor(cmd *cobra.Command, _ []string) error {
	fix, _ := cmd.Flags().GetBool("fix")
	jsonOut, _ := cmd.Flags().GetBool("json")

	claudeDir, _ := resolveClaudeDir()
	rep := &doctorReport{}

	type checkFn struct {
		label string
		ok    bool
		hint  string
		fixFn func() error
	}
	var checks []checkFn

	// 1. state.json
	state, loadErr := installer.Load()
	stateOK := loadErr == nil
	checks = append(checks, checkFn{
		label: "state.json readable",
		ok:    stateOK,
		hint:  "run `ulk install` to initialise",
	})

	if stateOK {
		// 2. Schema version
		upToDate := state.SchemaVersion >= installer.SchemaVersion
		checks = append(checks, checkFn{
			label: fmt.Sprintf("schemaVersion %d (current %d)", state.SchemaVersion, installer.SchemaVersion),
			ok:    upToDate,
			hint:  "run `ulk migrate` to upgrade",
			fixFn: func() error {
				state.SchemaVersion = installer.SchemaVersion
				return installer.Save(state)
			},
		})

		// 3. Commands dir
		ulkDir := filepath.Join(claudeDir, "commands", "ulk")
		checks = append(checks, checkFn{
			label: "commands/ulk present",
			ok:    dirExists(ulkDir),
			hint:  "run `ulk install` to reinstall",
		})

		// 4. Subagents
		nAgents := countGlob(filepath.Join(claudeDir, "agents"), "ulk-*.md")
		checks = append(checks, checkFn{
			label: fmt.Sprintf("subagents present (%d)", nAgents),
			ok:    nAgents > 0,
			hint:  "run `ulk install` to reinstall",
		})

		// 5. ulk skills
		nSkills := countUlkSkills(claudeDir)
		checks = append(checks, checkFn{
			label: fmt.Sprintf("ulk skills present (%d)", nSkills),
			ok:    nSkills > 0,
			hint:  "run `ulk install` to reinstall",
		})
	}

	// Core prerequisites
	for _, name := range []string{"node", "claude"} {
		v := cmdOutput(name, "--version")
		checks = append(checks, checkFn{
			label: name + " present",
			ok:    v != "",
			hint:  "install " + name,
		})
	}

	// Required CLIs from cli-registry.json
	requiredCLIs := []struct{ cmd, hint string }{
		{"rtk", "brew install rtk  OR  curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/master/install.sh | sh"},
		{"pandoc", "brew install pandoc"},
		{"defuddle", "npm install -g defuddle"},
		{"notesmd-cli", "brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli"},
	}
	for _, r := range requiredCLIs {
		name, hint := r.cmd, r.hint
		checks = append(checks, checkFn{
			label: name + " (required CLI)",
			ok:    cmdOutput(name, "--version") != "",
			hint:  hint,
		})
	}

	// Run checks
	for _, c := range checks {
		if c.ok {
			if !jsonOut {
				fmt.Printf("  ✓  %s\n", c.label)
			}
			rep.Pass++
			continue
		}
		fixed := false
		if fix && c.fixFn != nil {
			if err := c.fixFn(); err == nil {
				fixed = true
				rep.Fixed++
			}
		}
		rep.Fail++
		issue := doctorIssue{Label: c.label, Fixed: fixed, Hint: c.hint}
		rep.Issues = append(rep.Issues, issue)
		if !jsonOut {
			sym := "✗"
			if fixed {
				sym = "⚡"
			}
			fmt.Printf("  %s  %s", sym, c.label)
			if c.hint != "" && !fixed {
				fmt.Printf(" — %s", c.hint)
			}
			fmt.Println()
		}
	}

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}

	fmt.Printf("\n%d passed · %d failed", rep.Pass, rep.Fail)
	if rep.Fixed > 0 {
		fmt.Printf(" · %d auto-fixed", rep.Fixed)
	}
	fmt.Println()

	remaining := rep.Fail - rep.Fixed
	if remaining > 0 && !fix {
		fmt.Println("\nRun `ulk doctor --fix` to auto-fix issues.")
	}
	if remaining > 0 {
		return fmt.Errorf("%d issue(s) require attention", remaining)
	}
	return nil
}
