package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export --target codex|mistral|all",
	Short: "Export ulk agent context for other LLM CLIs",
	Long: `Generate context files from framework/agents/registry.json for use with
other AI CLI tools: OpenAI Codex CLI (AGENTS.md) and Mistral Vibe (.vibe/agents/).

Examples:
  ulk export --target codex
  ulk export --target mistral
  ulk export --target all
  ulk export --target all --output /path/to/project --dry-run`,
	RunE: runExport,
}

func init() {
	f := exportCmd.Flags()
	f.String("target", "", "Target CLI: codex, mistral, or all (required)")
	f.String("output", ".", "Output directory (default: current directory)")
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

	switch target {
	case "codex":
		return exportCodex(registry, output, dryRun)
	case "mistral":
		return exportMistral(registry, sourceDir, output, dryRun)
	case "gemini", "vertex":
		return fmt.Errorf("target %q retiré — ulk est désormais 100%% Claude Code + Mistral Vibe ; voir framework/agents/_shared/vibe-protocol.md", target)
	case "all":
		if err := exportCodex(registry, output, dryRun); err != nil {
			return err
		}
		return exportMistral(registry, sourceDir, output, dryRun)
	default:
		return fmt.Errorf("unknown target %q — use codex, mistral, or all", target)
	}
}

// ─── Codex CLI ────────────────────────────────────────────────────────────────

func exportCodex(registry agentRegistry, output string, dryRun bool) error {
	// AGENTS.md is maintained manually — richer than what the generator can produce.
	// ulk export --target codex is a no-op for this file to preserve idempotence.
	_ = registry
	destPath := filepath.Join(output, "AGENTS.md")
	if dryRun {
		fmt.Printf("[dry-run] %s skipped (maintained manually — see multi-provider-protocol.md)\n", destPath)
	} else {
		fmt.Printf("ℹ AGENTS.md skipped (maintained manually — edit directly to update)\n")
	}
	return nil
}

// ─── Mistral Vibe ─────────────────────────────────────────────────────────────

func exportMistral(registry agentRegistry, sourceDir, output string, dryRun bool) error {
	vibeAgentsDir := filepath.Join(output, ".vibe", "agents")
	srcAgentsDir := filepath.Join(sourceDir, ".vibe", "agents")

	srcEntries, err := os.ReadDir(srcAgentsDir)
	if err != nil {
		if dryRun {
			fmt.Printf("[dry-run] no .vibe/agents/ source found at %s (skipped)\n", srcAgentsDir)
		}
		return nil
	}

	if !dryRun {
		if err := os.MkdirAll(vibeAgentsDir, 0755); err != nil {
			return err
		}
	}

	count := 0
	for _, e := range srcEntries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".toml") {
			continue
		}
		src := filepath.Join(srcAgentsDir, e.Name())
		dst := filepath.Join(vibeAgentsDir, e.Name())
		if dryRun {
			fmt.Printf("[dry-run] would copy %s → %s\n", src, dst)
		} else {
			if err := exportCopyFile(src, dst); err != nil {
				return fmt.Errorf("copy %s: %w", e.Name(), err)
			}
		}
		count++
	}

	if dryRun {
		fmt.Printf("[dry-run] would write .vibe/agents/ (%d TOML configs)\n", count)
	} else {
		fmt.Printf("✓ wrote .vibe/agents/ (%d TOML configs)\n", count)
	}
	return nil
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func exportCopyFile(src, dst string) error {
	// Guard against self-copy: when `ulk export` runs from the repo root, the
	// source and destination resolve to the same path. Opening dst with O_TRUNC
	// would wipe the file to 0 bytes before src is read (issue #187). The file is
	// already in place, so treat it as a no-op.
	if absSrc, aerr := filepath.Abs(src); aerr == nil {
		if absDst, berr := filepath.Abs(dst); berr == nil && absSrc == absDst {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return nil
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
