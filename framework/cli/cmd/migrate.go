package cmd

import (
	"fmt"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Migrate state.json to the current schema version",
	Long: `migrate upgrades ~/.ulk/state.json to the current schema version.

Safe to run multiple times (idempotent). Run this after upgrading ulk
if doctor reports a schema version mismatch.`,
	RunE: runMigrate,
}

func init() {
	migrateCmd.Flags().Bool("dry-run", false, "Show what would change without applying")
	rootCmd.AddCommand(migrateCmd)
}

func runMigrate(cmd *cobra.Command, _ []string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	state, err := installer.Load()
	if err != nil {
		return fmt.Errorf("state.json not found — run `ulk install` first: %w", err)
	}

	if state.SchemaVersion >= installer.SchemaVersion {
		fmt.Printf("Already at schema v%d — nothing to migrate.\n", installer.SchemaVersion)
		return nil
	}

	fmt.Printf("Migrating schema v%d → v%d…\n", state.SchemaVersion, installer.SchemaVersion)

	if dryRun {
		fmt.Println("(dry-run — no changes applied)")
		return nil
	}

	// v0 → v1: populate SchemaVersion (field was absent in older installs)
	if state.SchemaVersion < 1 {
		state.SchemaVersion = 1
	}

	if err := installer.Save(state); err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	fmt.Printf("✓ Migrated to schema v%d\n", installer.SchemaVersion)
	return nil
}
