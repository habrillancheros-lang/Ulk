package cmd

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/izo/ulk/tui/dashboard"
	"github.com/spf13/cobra"
)

func init() {
	dashboardCmd.Flags().Bool("html", false, "Generate a self-contained HTML report instead of launching the TUI")
	dashboardCmd.Flags().String("output", "", "Output path for --html (default: ~/.ulk-reports/dashboard-<ts>.html)")
	dashboardCmd.Flags().Bool("no-open", false, "With --html: generate but do not open in browser")
	dashboardCmd.Flags().Bool("no-update-check", false, "Skip network update checks (useful offline or in CI)")
	dashboardCmd.Flags().Bool("force-update-check", false, "Ignore cache TTL and force re-check")
	rootCmd.AddCommand(dashboardCmd)
}

var dashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Interactive TUI dashboard — skills, CLIs, MCPs, modules",
	Long: `Launch an interactive terminal dashboard showing the current ulk installation state.

Tabs: Overview · Modules · CLIs · MCPs · Skills

Keys: tab/←→ navigate tabs · ↑↓/jk scroll · r refresh · q quit

With --html: generate a self-contained HTML report and open it in the browser.`,
	RunE: runDashboard,
}

func runDashboard(cmd *cobra.Command, _ []string) error {
	htmlMode, _ := cmd.Flags().GetBool("html")

	if htmlMode {
		output, _ := cmd.Flags().GetString("output")
		noOpen, _ := cmd.Flags().GetBool("no-open")
		return dashboard.GenerateHTML(output, !noOpen)
	}

	noCheck, _ := cmd.Flags().GetBool("no-update-check")
	m := dashboard.NewWithOptions(noCheck)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
