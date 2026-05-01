package cmd

import (
	"fmt"
	"os"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Migrate state.json from v1 to v2",
	Long: `migrate reads state.json, converts v1 (Modules: bool) to
v2 (Modules: ModuleState), and writes it back atomically.

No-op if already at the current schema version.`,
	RunE: runMigrate,
}

func init() {
	migrateCmd.Flags().Bool("dry-run", false, "Show what would change without writing")
	rootCmd.AddCommand(migrateCmd)
}

func runMigrate(cmd *cobra.Command, _ []string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	state, err := installer.Load()
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("state.json not found — run `ulk install` first")
		}
		return fmt.Errorf("load state: %w", err)
	}

	if state.SchemaVersion >= installer.SchemaVersion {
		fmt.Printf("Already at schemaVersion %d — nothing to do.\n", state.SchemaVersion)
		return nil
	}

	fmt.Printf("Migrating state.json: v%d → v%d\n", state.SchemaVersion, installer.SchemaVersion)
	fmt.Printf("  %d modules preserved\n", len(state.Modules))

	if dryRun {
		fmt.Println("[dry-run] state.json would be written as v2")
		return nil
	}

	state.SchemaVersion = installer.SchemaVersion
	if err := installer.Save(state); err != nil {
		return fmt.Errorf("save state: %w", err)
	}

	fmt.Printf("✓ state.json migrated to v%d\n", installer.SchemaVersion)
	return nil
}
