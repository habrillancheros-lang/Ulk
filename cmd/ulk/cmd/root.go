package cmd

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/styles"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ulk",
	Short: "ulk — AI Development Toolkit",
	Long: `ulk est un toolkit de développement assisté par IA.
45+ agents spécialisés pour Claude Code.

Exemples:
  ulk install            # Installer les agents et skills
  ulk uninstall          # Désinstaller
  ulk check              # Diagnostic CLI + Skills
  ulk verify             # Vérification de l'installation`,
	SilenceUsage: true,
}

// Execute runs the root command.
func Execute() {
	// Apply NO_COLOR globally to Lip Gloss
	if styles.NoColor() {
		lipgloss.SetColorProfile(0) // no-op profile
		_ = os.Setenv("TERM", "dumb")
	}

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(uninstallCmd)
	rootCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(verifyCmd)
}
