package cmd

import (
	"fmt"
	"sort"

	"github.com/izo/ulk/tui/dashboard"
	"github.com/spf13/cobra"
)

func init() {
	updateCheckCmd.Flags().Bool("quiet", false, "Suppress output when everything is up to date")
	updateCheckCmd.Flags().Bool("force", false, "Ignore cache TTL and re-check all versions")
	rootCmd.AddCommand(updateCheckCmd)
}

var updateCheckCmd = &cobra.Command{
	Use:   "update-check",
	Short: "Check for available updates and write the update cache",
	Long: `Check whether ulk or any tracked CLI tools have updates available.

Results are written to ~/.ulk-reports/update-cache.json and read by statusline-command.sh
to display the ↑ulk badge without making network requests on each prompt.

Examples:
  ulk update-check               # check (respects 1h TTL)
  ulk update-check --force       # ignore cache, re-check all
  ulk update-check --quiet       # only print when updates exist`,
	RunE: runUpdateCheck,
}

func runUpdateCheck(cmd *cobra.Command, _ []string) error {
	quiet, _ := cmd.Flags().GetBool("quiet")
	force, _ := cmd.Flags().GetBool("force")

	cache := dashboard.RunUpdateCheck(version, force)

	updates := 0

	if u := cache.Ulk; u != nil {
		if u.HasUpdate {
			fmt.Printf("ulk: %s → %s ↑\n", u.Current, u.Latest)
			updates++
		} else if !quiet {
			cur := u.Current
			if cur == "" {
				cur = "unknown"
			}
			fmt.Printf("ulk: %s (up to date)\n", cur)
		}
	}

	// Sort CLI names for stable output
	cliNames := make([]string, 0, len(cache.CLIs))
	for name := range cache.CLIs {
		cliNames = append(cliNames, name)
	}
	sort.Strings(cliNames)

	for _, name := range cliNames {
		u := cache.CLIs[name]
		if u == nil {
			continue
		}
		if u.HasUpdate {
			fmt.Printf("%s: %s → %s ↑\n", name, u.Current, u.Latest)
			updates++
		} else if !quiet {
			cur := u.Current
			if cur == "" {
				cur = "unknown"
			}
			fmt.Printf("%s: %s (up to date)\n", name, cur)
		}
	}

	if updates > 0 {
		fmt.Printf("\n%d update(s) available. Run: ulk dashboard\n", updates)
	} else if !quiet {
		fmt.Println("\nAll up to date.")
	}

	return nil
}
