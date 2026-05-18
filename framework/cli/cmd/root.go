package cmd

import (
	"os"
	"syscall"

	"github.com/izo/ulk/internal/installer"
	"github.com/izo/ulk/tui"
	"github.com/spf13/cobra"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "ulk",
	Short:   "ulk — AI development toolkit",
	Version: version,
	RunE: func(cmd *cobra.Command, args []string) error {
		selected := tui.RunLauncher(version, len(installer.All))
		if len(selected) == 0 {
			return nil
		}
		argv := append([]string{os.Args[0]}, selected...)
		return syscall.Exec(os.Args[0], argv, os.Environ())
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
