package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export --target vibe",
	Short: "Export ulk agent context for Mistral Vibe",
	Long: `Generate .vibe/agents/*.toml from framework/agents/registry.json + the agent
bodies, for use with Mistral Vibe. AGENTS.md at the repo root is the Vibe
context file — maintained manually, not generated.

Examples:
  ulk export --target vibe
  ulk export --target vibe --agents bruce,godspeed
  ulk export --target vibe --output /path/to/project --dry-run`,
	RunE: runExport,
}

func init() {
	f := exportCmd.Flags()
	f.String("target", "", "Target CLI: vibe (required)")
	f.String("output", ".", "Output directory (default: current directory)")
	f.String("agents", "", "Comma-separated agent names (default: the 8 pivot agents)")
	f.Bool("dry-run", false, "Simulate without writing files")
	_ = exportCmd.MarkFlagRequired("target")
	rootCmd.AddCommand(exportCmd)
}

// agentEntry mirrors the relevant fields of registry.json entries.
type agentEntry struct {
	Name          string   `json:"name"`
	File          string   `json:"file"`
	Category      string   `json:"category"`
	Model         string   `json:"model"`
	Phase         string   `json:"phase"`
	Description   string   `json:"description"`
	Tools         []string `json:"tools"`
	Invocation    string   `json:"invocation"`
	ContextBudget int      `json:"context_budget"`
	Effort        string   `json:"effort"`
}

type agentRegistry struct {
	Agents []agentEntry `json:"agents"`
}

func runExport(cmd *cobra.Command, _ []string) error {
	target, _ := cmd.Flags().GetString("target")
	output, _ := cmd.Flags().GetString("output")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	sourceDir, err := resolveSourceDir("")
	if err != nil {
		return fmt.Errorf("cannot find ulk repo root: %w\nSet ULK_SOURCE env or run from within the ulk repo", err)
	}

	registryPath := filepath.Join(sourceDir, "framework", "agents", "registry.json")
	registry, err := loadAgentRegistry(registryPath)
	if err != nil {
		return fmt.Errorf("cannot load registry.json at %s: %w", registryPath, err)
	}

	if dryRun {
		fmt.Printf("[dry-run] ulk export --target %s --output %s\n", target, output)
		fmt.Printf("[dry-run] Source: %s (%d agents)\n", registryPath, len(registry.Agents))
	}

	agentsFlag, _ := cmd.Flags().GetString("agents")
	agents := vibePivots
	if agentsFlag != "" {
		agents = nil
		for _, name := range strings.Split(agentsFlag, ",") {
			if name = strings.TrimSpace(name); name != "" {
				agents = append(agents, name)
			}
		}
	}

	switch target {
	case "vibe", "mistral":
		// "mistral" reste un alias silencieux pour une release, puis sera retiré.
		return exportVibe(registry, sourceDir, output, agents, dryRun)
	case "codex", "gemini", "vertex":
		return fmt.Errorf("target %q retiré — ulk est désormais 100%% Claude Code + Mistral Vibe ; voir framework/agents/_shared/vibe-protocol.md", target)
	case "all":
		return fmt.Errorf(`target "all" retiré — une seule cible : vibe`)
	default:
		return fmt.Errorf("unknown target %q — use vibe", target)
	}
}

func loadAgentRegistry(path string) (agentRegistry, error) {
	var reg agentRegistry
	data, err := os.ReadFile(path)
	if err != nil {
		return reg, err
	}
	// registry.json has a top-level {"agents": [...]} structure
	var wrapper struct {
		Agents []agentEntry `json:"agents"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return reg, err
	}
	reg.Agents = wrapper.Agents
	return reg, nil
}
