package cmd

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/izo/ulk/tui/dashboard"
	"github.com/spf13/cobra"
)

func init() {
	dashboardCmd.Flags().Bool("html", false, "Generate a self-contained HTML report instead of launching the TUI")
	dashboardCmd.Flags().String("output", "", "Output path for --html (default: ~/.ulk-reports/dashboard-<ts>.html)")
	dashboardCmd.Flags().Bool("no-open", false, "With --html or --serve: do not open in browser")
	dashboardCmd.Flags().Bool("no-update-check", false, "Skip network update checks (useful offline or in CI)")
	dashboardCmd.Flags().Bool("force-update-check", false, "Ignore cache TTL and force re-check")
	dashboardCmd.Flags().Bool("serve", false, "Start a local HTTP server with live reload")
	dashboardCmd.Flags().Int("port", 7171, "Port for --serve (bound to 127.0.0.1 only)")
	rootCmd.AddCommand(dashboardCmd)
}

var dashboardCmd = &cobra.Command{
	Use:   "dashboard",
	Short: "Interactive TUI dashboard — skills, CLIs, MCPs, modules, agents",
	Long: `Launch an interactive terminal dashboard showing the current ulk installation state.

Tabs: Overview · Modules · CLIs · MCPs · Skills · Agents · Backlog

Keys: tab/←→/1-7 navigate tabs · ↑↓/jk scroll · r refresh · q quit
      i install missing CLI · d delete skill · c copy agent invocation

With --html: generate a self-contained HTML report and open it in the browser.

Statusbar integration (--with-statusline):
  The dashboard writes update results to ~/.ulk-reports/update-cache.json.
  statusline-command.sh reads this cache and shows ↑ulk when an update is available.
  No network call is made from the statusline itself.

  To populate the cache without launching the TUI:
    ulk update-check          # respects 1h TTL
    ulk update-check --force  # re-check immediately

  For automatic checks at session start, see:
    .claude/hooks-examples/update-check.json`,
	RunE: runDashboard,
}

func runDashboard(cmd *cobra.Command, _ []string) error {
	htmlMode, _ := cmd.Flags().GetBool("html")
	serveMode, _ := cmd.Flags().GetBool("serve")
	noOpen, _ := cmd.Flags().GetBool("no-open")

	if htmlMode {
		output, _ := cmd.Flags().GetString("output")
		return dashboard.GenerateHTML(output, !noOpen)
	}

	if serveMode {
		port, _ := cmd.Flags().GetInt("port")
		return dashboard.ServeLocal(port, noOpen)
	}

	noCheck, _ := cmd.Flags().GetBool("no-update-check")
	m := dashboard.NewWithOptions(noCheck)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
