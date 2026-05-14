package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove orphaned ulk files left over from previous installations",
	Long: `clean compares what is currently installed in ~/.claude with what exists in the
ulk source and removes files that are no longer present (renamed or deleted agents,
removed skills, stale commands).

Run this after pulling a new version of ulk that renamed or deleted agents.

Examples:
  ulk clean              # scan and remove orphans
  ulk clean --dry-run    # report only, nothing removed`,
	RunE: runClean,
}

func init() {
	cleanCmd.Flags().Bool("dry-run", false, "Report orphans without removing them")
	cleanCmd.Flags().String("source", "", "Override source directory (default: auto-detect)")
	rootCmd.AddCommand(cleanCmd)
}

func runClean(cmd *cobra.Command, _ []string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	sourceFlag, _ := cmd.Flags().GetString("source")

	sourceDir, err := resolveSourceDir(sourceFlag)
	if err != nil {
		return fmt.Errorf("cannot locate ulk source: %w\nSet ULK_SOURCE or use --source", err)
	}

	claudeDir, err := resolveClaudeDir()
	if err != nil {
		return err
	}

	// Regenerate framework/commands/ from agents/ so the comparison is up-to-date.
	regenCommands(sourceDir)

	report, err := installer.FindOrphans(sourceDir, claudeDir)
	if err != nil {
		return fmt.Errorf("scan: %w", err)
	}

	if report.Total() == 0 {
		fmt.Println("✓ No orphans — installation is clean.")
		return nil
	}

	printOrphanReport(report)

	if dryRun {
		fmt.Printf("\n[dry-run] %d orphan(s) found — run without --dry-run to remove.\n", report.Total())
		return nil
	}

	installer.RemoveOrphans(claudeDir, report, false)
	fmt.Printf("\n✓ %d orphan(s) removed.\n", report.Total())
	return nil
}

func printOrphanReport(r *installer.OrphanReport) {
	if len(r.Commands) > 0 {
		fmt.Printf("Commands (%d):\n", len(r.Commands))
		for _, rel := range r.Commands {
			fmt.Printf("  - commands/ulk/%s\n", rel)
		}
	}
	if len(r.Agents) > 0 {
		fmt.Printf("Agents (%d):\n", len(r.Agents))
		for _, name := range r.Agents {
			fmt.Printf("  - agents/%s\n", name)
		}
	}
	if len(r.Skills) > 0 {
		fmt.Printf("Skills (%d):\n", len(r.Skills))
		for _, name := range r.Skills {
			fmt.Printf("  - skills/%s/\n", name)
		}
	}
}

// regenCommands regenerates framework/commands/ from framework/agents/ via generate-commands.cjs.
// Fail-soft: missing node or missing script is silently ignored.
func regenCommands(sourceDir string) {
	node, err := exec.LookPath("node")
	if err != nil {
		return
	}
	script := filepath.Join(sourceDir, "framework", "cheatheet", "generate-commands.cjs")
	if _, err := os.Stat(script); err != nil {
		return
	}
	cmd := exec.Command(node, script)
	cmd.Dir = sourceDir
	cmd.Run() //nolint:errcheck // fail-soft: stale commands/ is better than blocking clean
}
