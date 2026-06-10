package installer

// audit.go — `ulk install --audit-only` report generation, moved out of
// cmd/install.go (no cobra dependency).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type AuditModuleEntry struct {
	Key         string             `json:"key"`
	Description string             `json:"description"`
	Enabled     bool               `json:"enabled"`
	Pedagogy    AuditPedagogyEntry `json:"pedagogy"`
}

// AuditPedagogyEntry mirrors Pedagogy in the --audit-only JSON so governance
// tooling (and the macOS app) can read the didactic content of each module
// without parsing the catalog.
type AuditPedagogyEntry struct {
	Why     string `json:"why"`
	Unlocks string `json:"unlocks"`
	Without string `json:"without"`
}

type AuditManagedAgentsInfo struct {
	AntCLIAvailable  bool     `json:"antCLIAvailable"`
	AgentsToGenerate []string `json:"agentsToGenerate"`
	AgentCount       int      `json:"agentCount"`
}

type AuditReport struct {
	GeneratedAt   string                  `json:"generatedAt"`
	Version       string                  `json:"version"`
	SourceDir     string                  `json:"sourceDir"`
	ClaudeDir     string                  `json:"claudeDir"`
	IsFirstRun    bool                    `json:"isFirstRun"`
	Modules       []AuditModuleEntry      `json:"modules"`
	ManagedAgents *AuditManagedAgentsInfo `json:"managedAgents,omitempty"`
}

// RunAuditReport writes a pre-installation audit JSON to .ulk-reports/ without
// touching ~/.claude. Useful for CI dry-runs and governance checks.
// When managed-agents module is enabled, writes ma-audit-<ts>.json with agent details.
func RunAuditReport(state *State, sourceDir, claudeDir string, isFirstRun bool) error {
	modules := make([]AuditModuleEntry, 0, len(All))
	enabled := 0
	for _, m := range All {
		on := state.Modules[m.Key()]
		if on {
			enabled++
		}
		p := m.Pedagogy()
		modules = append(modules, AuditModuleEntry{
			Key:         m.Key(),
			Description: m.Description(),
			Enabled:     on,
			Pedagogy: AuditPedagogyEntry{
				Why:     p.Why,
				Unlocks: p.Unlocks,
				Without: p.Without,
			},
		})
	}

	now := time.Now().UTC()
	r := AuditReport{
		GeneratedAt: now.Format(time.RFC3339),
		Version:     state.Version,
		SourceDir:   sourceDir,
		ClaudeDir:   claudeDir,
		IsFirstRun:  isFirstRun,
		Modules:     modules,
	}

	stamp := now.Format("2006-01-02T150405Z")
	prefix := "audit"

	if state.Modules["managed-agents"] {
		prefix = "ma-audit"
		r.ManagedAgents = CollectManagedAgentsInfo(sourceDir)
	}

	if err := os.MkdirAll(".ulk-reports", 0o755); err != nil {
		return fmt.Errorf("create .ulk-reports: %w", err)
	}
	outPath := filepath.Join(".ulk-reports", prefix+"-"+stamp+".json")
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal report: %w", err)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return fmt.Errorf("write report: %w", err)
	}

	fmt.Printf("[audit-only] %s\n", outPath)
	fmt.Printf("  source   : %s\n", sourceDir)
	fmt.Printf("  claude   : %s\n", claudeDir)
	fmt.Printf("  first run: %v\n", isFirstRun)
	fmt.Printf("  modules  : %d/%d enabled\n", enabled, len(modules))
	if r.ManagedAgents != nil {
		fmt.Printf("  ma agents: %d agents would be generated (ant CLI: %v)\n",
			r.ManagedAgents.AgentCount, r.ManagedAgents.AntCLIAvailable)
	}
	return nil
}

// CollectManagedAgentsInfo runs the generator in dry-run and checks ant CLI availability.
func CollectManagedAgentsInfo(sourceDir string) *AuditManagedAgentsInfo {
	info := &AuditManagedAgentsInfo{}

	_, err := exec.LookPath("ant")
	info.AntCLIAvailable = err == nil

	generatorPath := filepath.Join(sourceDir, "framework", "cheatheet", "generate-managed-agents.cjs")
	if _, err := os.Stat(generatorPath); err == nil {
		var buf bytes.Buffer
		cmd := exec.Command("node", generatorPath, "--dry-run")
		cmd.Stdout = &buf
		cmd.Stderr = &buf
		if err := cmd.Run(); err == nil {
			for _, line := range strings.Split(buf.String(), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "[dry]") {
					agent := strings.TrimSpace(strings.TrimPrefix(line, "[dry]"))
					if agent != "" {
						info.AgentsToGenerate = append(info.AgentsToGenerate, agent)
					}
				}
			}
		}
	}
	info.AgentCount = len(info.AgentsToGenerate)

	return info
}
