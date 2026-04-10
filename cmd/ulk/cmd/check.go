package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/config"
	"github.com/izo/ulk/internal/styles"
	"github.com/spf13/cobra"
)

// ── Registry types ────────────────────────────────────────────────────────────

type cliTool struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Command     string `json:"command"`
	Check       string `json:"check"`
	Priority    string `json:"priority"`
	ReplacesMCP string `json:"replaces_mcp"`
	Fallback    string `json:"fallback"`
}

type cliRegistry struct {
	Tools []cliTool `json:"tools"`
}

// ── Flags ─────────────────────────────────────────────────────────────────────

type checkFlags struct {
	compact bool
}

var chFlags checkFlags

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Diagnostic CLI + Skills",
	Long: `Vérifie la disponibilité des CLIs recommandés et des skills installés.

Exemples:
  ulk check           # Diagnostic complet
  ulk check --compact # Sortie compacte (utilisé par install)`,
	RunE: runCheckCmd,
}

func init() {
	checkCmd.Flags().BoolVar(&chFlags.compact, "compact", false, "Sortie compacte")
}

func runCheckCmd(_ *cobra.Command, _ []string) error {
	scriptDir, err := findScriptDir()
	if err != nil {
		return err
	}
	return runCheck(scriptDir, chFlags.compact)
}

// runCheckCompact is called by install.go in compact mode.
func runCheckCompact(scriptDir string) error {
	return runCheck(scriptDir, true)
}

func runCheck(scriptDir string, compact bool) error {
	registryPath := filepath.Join(scriptDir, "tools", "cli-registry.json")
	data, err := os.ReadFile(registryPath)
	if err != nil {
		fmt.Println(styles.ItemError("Registre CLI non trouvé : " + registryPath))
		return err
	}

	var registry cliRegistry
	if err := json.Unmarshal(data, &registry); err != nil {
		return fmt.Errorf("registre CLI invalide: %w", err)
	}

	fmt.Println(styles.Box("Diagnostic CLI"))

	type row struct {
		id, status, version, mcp, action string
		ok                               bool
	}

	var rows []row
	total, available, recommendedMissing := 0, 0, 0

	for _, tool := range registry.Tools {
		if tool.Priority == "mcp-only" {
			if !compact {
				rows = append(rows, row{
					id: tool.ID, status: "mcp-only", version: "—",
					mcp: dashOrVal(tool.ReplacesMCP), action: "MCP requis",
				})
			}
			continue
		}

		total++
		toolOK := false
		version := "—"

		if tool.Check != "" {
			parts := strings.Fields(tool.Check)
			cmd := exec.Command(parts[0], parts[1:]...)
			if err := cmd.Run(); err == nil {
				toolOK = true
				available++
				// Try to get version
				vParts := strings.Fields(tool.Command + " --version")
				if out, err := exec.Command(vParts[0], vParts[1:]...).Output(); err == nil {
					lines := strings.SplitN(string(out), "\n", 2)
					if len(lines) > 0 {
						// Extract first semver-like string
						for _, part := range strings.Fields(lines[0]) {
							if len(part) > 0 && (part[0] >= '0' && part[0] <= '9') {
								version = part
								break
							}
						}
					}
				}
				if version == "—" {
					version = "✓"
				}
			}
		}

		statusStr := ""
		actionStr := "—"

		if toolOK {
			statusStr = styles.Green.Render("✓")
		} else if tool.Priority == "recommended" {
			statusStr = styles.Red.Render("✗")
			recommendedMissing++
			if tool.Fallback == "mcp" {
				actionStr = "MCP recommandé"
			} else {
				actionStr = "Installer"
			}
		} else {
			statusStr = styles.Yellow.Render("○")
			if tool.Fallback == "mcp" {
				actionStr = "MCP recommandé"
			} else {
				actionStr = "Optionnel"
			}
		}

		rows = append(rows, row{
			id: tool.ID, status: statusStr, version: version,
			mcp: dashOrVal(tool.ReplacesMCP), action: actionStr, ok: toolOK,
		})
	}

	if compact {
		// Compact: just icons + names
		for _, r := range rows {
			if r.ok {
				fmt.Println(styles.ItemOk(r.id))
			} else if strings.Contains(r.action, "Installer") {
				fmt.Println(styles.ItemError(r.id + " (recommandé)"))
			} else if r.status == "mcp-only" {
				// skip
			} else {
				fmt.Println(styles.ItemWarn(r.id + " (optionnel)"))
			}
		}
	} else {
		// Full table via Bubbles
		cols := []table.Column{
			{Title: "Tool", Width: 16},
			{Title: "Status", Width: 8},
			{Title: "Version", Width: 12},
			{Title: "Replaces MCP", Width: 20},
			{Title: "Action", Width: 18},
		}

		tableRows := make([]table.Row, 0, len(rows))
		for _, r := range rows {
			tableRows = append(tableRows, table.Row{r.id, r.status, r.version, r.mcp, r.action})
		}

		t := table.New(
			table.WithColumns(cols),
			table.WithRows(tableRows),
			table.WithFocused(false),
			table.WithHeight(len(tableRows)),
		)

		ts := table.DefaultStyles()
		ts.Header = ts.Header.
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(styles.ColorDim).
			BorderBottom(true).
			Bold(true)
		ts.Cell = ts.Cell.Padding(0, 1)
		ts.Selected = ts.Cell // no highlight when not focused
		t.SetStyles(ts)

		fmt.Println("\n" + t.View())
	}

	fmt.Println()
	fmt.Println(styles.StatRow("disponibles", fmt.Sprintf("%d/%d", available, total), styles.ColorGreen))
	if recommendedMissing > 0 {
		fmt.Println(styles.StatRow("recommandés", fmt.Sprintf("%d manquants", recommendedMissing), styles.ColorRed))
	}

	// Skills section
	printSkillsSection()

	return nil
}

func printSkillsSection() {
	fmt.Println(styles.Box("Skills"))

	ulkCount := 0
	communityCount := 0

	if entries, err := os.ReadDir(config.SkillsDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			skillFile := filepath.Join(config.SkillsDir, e.Name(), "SKILL.md")
			if _, err := os.Stat(skillFile); err != nil {
				continue
			}
			if strings.HasPrefix(e.Name(), "ulk-") {
				ulkCount++
			} else {
				communityCount++
			}
		}
	}

	fmt.Println(styles.StatRow("ulk skills", fmt.Sprintf("%d", ulkCount), styles.ColorGreen))
	fmt.Println(styles.StatRow("community", fmt.Sprintf("%d", communityCount), styles.ColorGreen))

	recommended := []string{"frontend-design", "react-best-practices", "find-skills"}
	for _, name := range recommended {
		skillFile := filepath.Join(config.SkillsDir, name, "SKILL.md")
		if _, err := os.Stat(skillFile); err == nil {
			fmt.Println(styles.ItemOk(name))
		} else {
			fmt.Println(styles.ItemWarn(name + " (recommandé, non installé)"))
		}
	}

	fmt.Println()
	fmt.Println(styles.ItemInfo("Installer les skills recommandés : ulk install --with-community-skills"))
	fmt.Println()
}

func dashOrVal(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
