package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/izo/ulk/internal/installer"
	"github.com/izo/ulk/tui"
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
		tui.PrintCleanAlreadyClean()
		return nil
	}

	// Always show the orphan list in a panel first.
	if err := tui.RunPanel("Clean", tui.BuildCleanContent(report)); err != nil {
		return err
	}

	if dryRun {
		return nil
	}

	if err := installer.RemoveOrphans(claudeDir, report, false); err != nil {
		return fmt.Errorf("some orphans could not be removed: %w", err)
	}
	tui.PrintCleanDone(report.Total())
	return nil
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
