package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

var moduleCmd = &cobra.Command{
	Use:    "module",
	Short:  "Manage ulk modules",
	Hidden: true,
}

var moduleToggleCmd = &cobra.Command{
	Use:   "toggle <key> <on|off>",
	Short: "Enable or disable a module by key",
	Args:  cobra.ExactArgs(2),
	RunE:  runModuleToggle,
}

func init() {
	moduleCmd.AddCommand(moduleToggleCmd)
	rootCmd.AddCommand(moduleCmd)
}

func runModuleToggle(_ *cobra.Command, args []string) error {
	key, action := args[0], args[1]
	if action != "on" && action != "off" {
		return fmt.Errorf("action must be 'on' or 'off'")
	}

	var target installer.Installable
	for _, m := range installer.All {
		if m.Key() == key {
			target = m
			break
		}
	}
	if target == nil {
		return fmt.Errorf("unknown module: %s", key)
	}

	sourceDir, err := resolveSourceDir("")
	if err != nil {
		return fmt.Errorf("cannot locate ulk source: %w\nSet ULK_SOURCE or use --source", err)
	}
	claudeDir, err := resolveClaudeDir()
	if err != nil {
		return err
	}

	ctx := &installer.Context{
		SourceDir: sourceDir,
		ClaudeDir: claudeDir,
		SkillsDir: filepath.Join(claudeDir, "skills"),
		HooksDir:  filepath.Join(claudeDir, "hooks"),
		Result:    &installer.Result{},
		Progress:  func(step, detail string) { fmt.Printf("  %s: %s\n", step, detail) },
	}

	state, err := installer.Load()
	if err != nil {
		return fmt.Errorf("cannot load state: %w", err)
	}

	if action == "on" {
		fmt.Printf("Installing module %s…\n", key)
		if err := target.Install(ctx); err != nil {
			return err
		}
		state.Modules[key] = true
	} else {
		fmt.Printf("Uninstalling module %s…\n", key)
		if err := target.Uninstall(ctx); err != nil {
			return err
		}
		state.Modules[key] = false
	}

	if err := installer.Save(state); err != nil {
		return fmt.Errorf("cannot save state: %w", err)
	}
	fmt.Printf("Done. Module %s is now %s.\n", key, action)
	return nil
}
