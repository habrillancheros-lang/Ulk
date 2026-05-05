package cmd

import (
	"fmt"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

var rollbackCmd = &cobra.Command{
	Use:   "rollback",
	Short: "Restore the previous ulk installation from the last backup",
	Long: `rollback restores ~/.claude from the snapshot taken before the last install or update.

The backup is created automatically at the start of every ulk install/update
and stored in ~/.ulk/backups/. Only the most recent backup is restored.`,
	RunE: runRollback,
}

func init() {
	rollbackCmd.Flags().Bool("dry-run", false, "Show what would be restored without applying")
	rootCmd.AddCommand(rollbackCmd)
}

func runRollback(cmd *cobra.Command, _ []string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	state, err := installer.Load()
	if err != nil {
		return fmt.Errorf("state.json not found — nothing to roll back: %w", err)
	}

	if state.Backup == nil || state.Backup.Path == "" {
		return fmt.Errorf("no backup recorded in state.json — run `ulk install` first")
	}

	info := state.Backup
	fmt.Printf("Backup  : %s\n", info.Path)
	fmt.Printf("Version : %s\n", info.Version)
	fmt.Printf("Created : %s\n", info.CreatedAt.Format("2006-01-02 15:04:05 UTC"))

	if dryRun {
		fmt.Println("\n(dry-run — no changes applied)")
		return nil
	}

	claudeDir, _ := resolveClaudeDir()
	rb, err := installer.NewRollback()
	if err != nil {
		return fmt.Errorf("init rollback: %w", err)
	}

	fmt.Println("\nRestoring…")
	if err := rb.Restore(info, claudeDir); err != nil {
		return fmt.Errorf("restore: %w", err)
	}

	// Clear the backup pointer from state so a second rollback doesn't repeat
	state.Backup = nil
	if err := installer.Save(state); err != nil {
		return fmt.Errorf("update state: %w", err)
	}

	fmt.Println("✓ Rollback complete — previous installation restored")
	return nil
}
