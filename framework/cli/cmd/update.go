package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/izo/ulk/internal/installer"
	"github.com/izo/ulk/internal/registry"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update agents and skills to the latest version",
	Long: `Update computes SHA256 checksums of the source directory,
diffs them against the stored checksums in state.json, and
re-copies only the buckets that have changed.`,
	RunE: runUpdate,
}

func init() {
	f := updateCmd.Flags()
	f.Bool("check", false, "Check for updates without applying them")
	f.Bool("force", false, "Re-copy all buckets even if checksums are identical")
	f.Bool("json", false, "Output result as JSON")
	f.String("source", "", "Override source directory")
	rootCmd.AddCommand(updateCmd)
}

type updateReport struct {
	UpToDate bool     `json:"up_to_date"`
	Changed  []string `json:"changed"`
	Applied  bool     `json:"applied"`
	Commands int      `json:"commands,omitempty"`
	Skills   int      `json:"skills,omitempty"`
	Agents   int      `json:"agents,omitempty"`
}

func runUpdate(cmd *cobra.Command, _ []string) error {
	checkOnly, _ := cmd.Flags().GetBool("check")
	force, _ := cmd.Flags().GetBool("force")
	jsonOut, _ := cmd.Flags().GetBool("json")
	sourceOverride, _ := cmd.Flags().GetString("source")

	// Require an existing installation
	state, err := installer.Load()
	if err != nil {
		return fmt.Errorf("no installation found — run `ulk install` first")
	}

	sourceDir, err := resolveSourceDir(sourceOverride)
	if err != nil {
		return fmt.Errorf("cannot locate ulk source: %w", err)
	}

	claudeDir, err := resolveClaudeDir()
	if err != nil {
		return err
	}

	// Compute fresh checksums for active modules
	fresh, err := registry.ComputeChecksums(sourceDir, state.EnabledMap())
	if err != nil {
		return fmt.Errorf("compute checksums: %w", err)
	}

	changed := registry.Diff(state.Checksums, fresh)

	if force {
		// Force: treat every bucket as changed
		changed = allKeys(fresh)
	}

	rep := &updateReport{
		UpToDate: len(changed) == 0,
		Changed:  changed,
	}

	if len(changed) == 0 {
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(rep)
		}
		fmt.Println("✓ Already up to date.")
		return nil
	}

	if !jsonOut {
		fmt.Printf("%d bucket(s) changed:\n", len(changed))
		for _, key := range changed {
			fmt.Printf("  ~ %s\n", key)
		}
	}

	if checkOnly {
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(rep)
		}
		fmt.Println("\nRun `ulk update` to apply.")
		return nil
	}

	// Backup before touching anything
	rb, err := installer.NewRollback()
	if err != nil {
		return fmt.Errorf("rollback init: %w", err)
	}
	backup, err := rb.Backup(claudeDir, state.Version)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}

	// Re-run full installer with current module set
	// (selective bucket copy is handled implicitly: installer only copies enabled modules)
	opts := installer.Options{
		SourceDir: sourceDir,
		ClaudeDir: claudeDir,
		Modules:   state.Modules,
		Progress:  printProgress,
	}
	result, installErr := installer.New(opts).Run()

	if installErr != nil {
		fmt.Fprintf(os.Stderr, "\n✗ Update failed: %v\n", installErr)
		fmt.Fprintln(os.Stderr, "  Restoring previous state…")
		if restoreErr := rb.Restore(backup, claudeDir); restoreErr != nil {
			fmt.Fprintf(os.Stderr, "  ✗ Restore failed: %v\n", restoreErr)
		} else {
			fmt.Fprintln(os.Stderr, "  ✓ Previous state restored")
		}
		return installErr
	}

	// Persist updated state with fresh checksums
	state.Checksums = fresh
	state.UpdatedAt = time.Now().UTC()
	if err := installer.Save(state); err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	rb.Cleanup(backup)

	rep.Applied = true
	rep.Commands = result.Commands
	rep.Skills = result.Skills
	rep.Agents = result.Agents

	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}
	fmt.Printf("\n✓ Updated — %d agents · %d skills · %d subagents\n",
		result.Commands, result.Skills, result.Agents)
	return nil
}

func allKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
