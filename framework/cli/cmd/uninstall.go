package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Remove ulk agents and skills from ~/.claude",
	Long: `uninstall --module=<name>  removes a specific module's files and marks it disabled.
uninstall --all            removes all ulk-managed files and state.json.`,
	RunE: runUninstall,
}

func init() {
	f := uninstallCmd.Flags()
	f.String("module", "", "Module to uninstall (e.g. swift-skills)")
	f.Bool("all", false, "Remove all ulk files and state.json")
	rootCmd.AddCommand(uninstallCmd)
}

func runUninstall(cmd *cobra.Command, _ []string) error {
	moduleKey, _ := cmd.Flags().GetString("module")
	all, _ := cmd.Flags().GetBool("all")

	if moduleKey == "" && !all {
		return fmt.Errorf("specify --module=<name> or --all\nRun `ulk status` to see installed modules")
	}
	if moduleKey != "" && all {
		return fmt.Errorf("--module and --all are mutually exclusive")
	}

	claudeDir, err := resolveClaudeDir()
	if err != nil {
		return err
	}

	if all {
		return uninstallAll(claudeDir)
	}
	return uninstallModule(moduleKey, claudeDir)
}

func uninstallAll(claudeDir string) error {
	paths := []string{
		filepath.Join(claudeDir, "commands", "ulk"),
	}

	// All ulk-* agent files
	agentsDir := filepath.Join(claudeDir, "agents")
	if entries, err := os.ReadDir(agentsDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && len(e.Name()) > 4 && e.Name()[:4] == "ulk-" {
				paths = append(paths, filepath.Join(agentsDir, e.Name()))
			}
		}
	}

	// All ulk-managed skills
	for _, m := range installer.All {
		for _, glob := range m.RemoveGlobs() {
			matches, _ := filepath.Glob(filepath.Join(claudeDir, glob))
			paths = append(paths, matches...)
		}
	}

	for _, p := range paths {
		if err := os.RemoveAll(p); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove %s: %w", p, err)
		}
		fmt.Printf("  - %s\n", p)
	}

	// Remove state.json
	statePath := filepath.Join(os.Getenv("HOME"), ".ulk", "state.json")
	if err := os.Remove(statePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove state.json: %w", err)
	}
	fmt.Println("\n✓ ulk uninstalled")
	return nil
}

func uninstallModule(key, claudeDir string) error {
	mod, ok := installer.ByKey(key)
	if !ok {
		return fmt.Errorf("unknown module %q — run `ulk status` to see available modules", key)
	}

	if len(mod.RemoveGlobs()) == 0 {
		fmt.Printf("Module %q has no files to remove (e.g. hook-only modules).\n", key)
	} else {
		for _, glob := range mod.RemoveGlobs() {
			matches, _ := filepath.Glob(filepath.Join(claudeDir, glob))
			for _, match := range matches {
				if err := os.RemoveAll(match); err != nil && !os.IsNotExist(err) {
					return fmt.Errorf("remove %s: %w", match, err)
				}
				fmt.Printf("  - %s\n", match)
			}
		}
	}

	// Update state.json: mark module disabled
	state, err := installer.Load()
	if err != nil {
		fmt.Printf("  (state.json not found — skipping state update)\n")
		fmt.Printf("\n✓ %s uninstalled\n", key)
		return nil
	}
	state.Modules[key] = false
	if err := installer.Save(state); err != nil {
		return fmt.Errorf("save state: %w", err)
	}

	fmt.Printf("\n✓ %s uninstalled · state.json updated\n", key)
	return nil
}
