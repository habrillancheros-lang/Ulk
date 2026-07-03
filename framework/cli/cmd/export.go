package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export --target codex|gemini|mistral|vertex|all",
	Short: "Export ulk agent context for other LLM CLIs",
	Long: `Generate context files from framework/agents/registry.json for use with
other AI CLI tools: OpenAI Codex CLI (AGENTS.md), Google Gemini CLI (GEMINI.md +
.gemini/agents/), Mistral Vibe (.vibe/agents/), and Vertex AI ADC (VERTEX.md).

Examples:
  ulk export --target codex
  ulk export --target gemini
  ulk export --target mistral
  ulk export --target vertex
  ulk export --target all
  ulk export --target all --output /path/to/project --dry-run`,
	RunE: runExport,
}

func init() {
	f := exportCmd.Flags()
	f.String("target", "", "Target CLI: codex, gemini, mistral, or all (required)")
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
	case "gemini":
		return exportGemini(registry, sourceDir, output, dryRun)
	case "mistral":
		return exportMistral(registry, sourceDir, output, dryRun)
	case "vertex":
		return exportVertex(registry, output, dryRun)
	case "all":
		if err := exportCodex(registry, output, dryRun); err != nil {
			return err
		}
		if err := exportGemini(registry, sourceDir, output, dryRun); err != nil {
			return err
		}
		if err := exportMistral(registry, sourceDir, output, dryRun); err != nil {
			return err
		}
		return exportVertex(registry, output, dryRun)
	default:
		return fmt.Errorf("unknown target %q — use codex, gemini, mistral, vertex, or all", target)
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

// ─── Gemini CLI ───────────────────────────────────────────────────────────────

func exportGemini(registry agentRegistry, sourceDir, output string, dryRun bool) error {
	// GEMINI.md is maintained manually — richer than what the generator can produce.
	// ulk export --target gemini is a no-op for this file to preserve idempotence.
	_ = registry
	geminiPath := filepath.Join(output, "GEMINI.md")
	if dryRun {
		fmt.Printf("[dry-run] %s skipped (maintained manually — see multi-provider-protocol.md)\n", geminiPath)
	} else {
		fmt.Printf("ℹ GEMINI.md skipped (maintained manually — edit directly to update)\n")
	}

	// .gemini/agents/ — copy existing agent files from the repo
	geminiAgentsDir := filepath.Join(output, ".gemini", "agents")
	srcAgentsDir := filepath.Join(sourceDir, ".gemini", "agents")

	srcEntries, err := os.ReadDir(srcAgentsDir)
	if err != nil {
		// Source .gemini/agents/ doesn't exist yet — skip, not an error
		if dryRun {
			fmt.Printf("[dry-run] no .gemini/agents/ source found at %s (skipped)\n", srcAgentsDir)
		}
		return nil
	}

	if !dryRun {
		if err := os.MkdirAll(geminiAgentsDir, 0755); err != nil {
			return err
		}
	}

	count := 0
	for _, e := range srcEntries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		src := filepath.Join(srcAgentsDir, e.Name())
		dst := filepath.Join(geminiAgentsDir, e.Name())
		if dryRun {
			fmt.Printf("[dry-run] would copy %s → %s\n", src, dst)
		} else {
			if err := exportCopyFile(src, dst); err != nil {
				return fmt.Errorf("copy %s: %w", e.Name(), err)
			}
		}
		count++
	}

	if !dryRun {
		fmt.Printf("✓ wrote .gemini/agents/ (%d files)\n", count)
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

// ─── Vertex AI ADC ────────────────────────────────────────────────────────────

func exportVertex(registry agentRegistry, output string, dryRun bool) error {
	destPath := filepath.Join(output, "VERTEX.md")
	content := buildVertexMD(registry)
	if dryRun {
		fmt.Printf("[dry-run] would write %s (%d bytes)\n", destPath, len(content))
		return nil
	}
	if err := os.WriteFile(destPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("write %s: %w", destPath, err)
	}
	fmt.Printf("✓ wrote %s\n", destPath)
	return nil
}

func buildVertexMD(registry agentRegistry) string {
	now := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`# ulk — AI-Assisted Development Toolkit (Vertex AI)

> **VERTEX.md** — auto-generated on %s by `+"`ulk export --target vertex`"+`
> Fichier de contexte projet pour Google Gemini via Vertex AI (ADC — sans clé API).
> Mêmes agents et modèles que GEMINI.md, authentification cloud-native distincte.
> Pour Gemini CLI avec API key : voir GEMINI.md.

## Auth Setup (une fois par machine)

`+"```bash"+`
# Installer gcloud CLI
brew install --cask google-cloud-sdk

# S'authentifier avec Application Default Credentials
gcloud auth application-default login

# Configurer le projet GCP cible
gcloud config set project <your-project-id>

# Vérifier
gcloud auth application-default print-access-token
`+"```"+`

## Mapping modèles ulk → Vertex AI

| Alias ulk | Vertex AI (même que Gemini CLI) |
|-----------|--------------------------------|
| opus | gemini-2.5-pro |
| sonnet | gemini-2.5-flash |
| haiku | gemini-2.0-flash |

## Agents disponibles

Voir GEMINI.md et .gemini/agents/ pour la liste complète — modèles et workflows identiques.
Vertex AI ne requiert pas de fichiers d'agents séparés : le routage ADC est géré
par la configuration gcloud, pas par les fichiers de contexte des agents.

## Avantages Vertex AI vs GEMINI_API_KEY

- Pas de clé API en clair dans l'environnement (ADC via gcloud)
- Quotas et billing isolés par projet GCP
- Vertex AI Safety filters configurables par région
- Audit trail natif Google Cloud Logging
- Conforme aux politiques d'entreprise (IAM, VPC-SC, CMEK)

## Workflow standard ulk

1. @godspeed → diagnostic projet
2. @bruce → orchestration
3. @task-runner → implémentation
4. @2b3 → checkpoint fin de session

## Total agents : %d

Référence : framework/agents/_shared/multi-provider-protocol.md § Vertex AI ADC
`, now, len(registry.Agents))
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
	buf := make([]byte, 32*1024)
	for {
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return werr
			}
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			return rerr
		}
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
