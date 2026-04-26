package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "ulk",
	Short:   "ulk — AI development toolkit",
	Version: version,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("ulk " + version)
		fmt.Println("Run `ulk --help` for available commands.")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
