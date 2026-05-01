package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/izo/ulk/internal/assets"
	"github.com/izo/ulk/internal/installer"
	"github.com/izo/ulk/tui"
	"github.com/spf13/cobra"
)

// installFlags holds all parsed flags for `ulk install`.
type installFlags struct {
	// module toggles — skills
	withVPS              bool
	withTeams            bool
	withAddy             bool
	withA11y             bool
	withNothing          bool
	withCWBAppIcon       bool
	withHueSkill         bool
	withLogoGenerator    bool
	withKami             bool
	withCavemanSkill     bool
	withCavemanOutput    bool
	withManagedAgents    bool
	// module toggles — hooks
	withMemoryLoop    bool
	withXavier        bool
	withTelemetry     bool
	withAccountability bool
	withContextMode   bool
	withRefusalScope  bool
	withSentinel      bool
	withStatusline    bool
	// module toggles — MCP
	withFigmaMCP  bool
	withStitchMCP bool
	// module toggles — tools
	withFaru      bool
	withCodeGraph bool
	// module toggles — CLI bundles
	withCloudCLIs      bool
	withDatabaseCLIs   bool
	withSecurityCLIs   bool
	withNotifCLIs      bool
	withContainerCLIs  bool
	withMonitoringCLIs bool
	withAICLIs         bool
	withDocCLIs        bool
	withDataCLIs       bool
	withDesignCLIs     bool
	withDevOpsCLIs     bool
	withMobileCLIs     bool
	// behaviour
	dryRun    bool
	noTUI     bool
	auditOnly bool
	profile   string
	source    string // override source dir
}

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install ulk agents and skills into ~/.claude",
	Long: `Install copies agents, skills and commands from the ulk source directory
into ~/.claude. Run without flags to reinstall with the same modules as before.
Use --with-* flags to enable optional modules.`,
	RunE: runInstall,
}

func init() {
	f := installCmd.Flags()
	// skills
	f.Bool("with-vps", false, "Include VPS agents")
	f.Bool("with-teams", false, "Enable Agent Teams (experimental)")
	f.Bool("with-addy-skills", false, "Install addyosmani community skills")
	f.Bool("with-a11y-skills", false, "Install accessibility skills (RAWeb/RAAM)")
	f.Bool("with-nothing-design", false, "Install Nothing design system skill")
	f.Bool("with-cwb-app-icon", false, "Install cwb-app-icon skill (requires OpenAI key)")
	f.Bool("with-hue-skill", false, "Install Hue design language skill")
	f.Bool("with-logo-generator-skill", false, "Install logo generator skill (requires GEMINI_API_KEY)")
	f.Bool("with-kami-skill", false, "Install Kami documents skill")
	f.Bool("with-caveman-skill", false, "Install Caveman compress skill (CLAUDE.md −46% tokens)")
	f.Bool("with-caveman-output-skill", false, "Install Caveman output skill (−79% tokens rapports)")
	f.Bool("with-managed-agents", false, "Install Managed Agents support (ant CLI + YAML generator, Anthropic beta)")
	// hooks
	f.Bool("with-memory-loop", false, "Install memory loop hooks")
	f.Bool("with-xavier-hook", false, "Install Xavier context check hook")
	f.Bool("with-cli-telemetry", false, "Install CLI usage tracking hook")
	f.Bool("with-accountability", false, "Install accountability audit trail hook")
	f.Bool("with-context-mode", false, "Install Context Mode hook (−$8 à −$24/mois)")
	f.Bool("with-refusal-scope", false, "Install refusal-scope hook (refuses: blocklist)")
	f.Bool("with-sentinel", false, "Install Sentinel pre-push/pre-deploy cascade")
	f.Bool("with-statusline", false, "Install statusline ulk (cwd · modèle · ctx% · P0 · git hash)")
	// MCP
	f.Bool("with-figma-mcp", false, "Configure Figma MCP server")
	f.Bool("with-stitch-mcp", false, "Configure Google Stitch MCP")
	// tools
	f.Bool("with-faru", false, "Install Faru kanban git-natif (docs/backlog/)")
	f.Bool("with-code-graph", false, "Install Code Review Graph MCP (Python 3.10+, experimental)")
	// CLI bundles
	f.Bool("with-cloud-clis", false, "Check cloud CLIs (aws · gcloud · doctl · render · railway · netlify · rclone)")
	f.Bool("with-database-clis", false, "Check database CLIs (mycli · litecli · usql · mongosh · prisma · redis-cli)")
	f.Bool("with-security-clis", false, "Check security CLIs (sops · age · bw · doppler)")
	f.Bool("with-notif-clis", false, "Check notification CLIs (himalaya · ntfy · slack-cli · gcalcli · twilio · pingme)")
	f.Bool("with-container-clis", false, "Check container CLIs (docker · kubectl · helm · k9s · lazydocker)")
	f.Bool("with-monitoring-clis", false, "Check monitoring CLIs (vegeta · hyperfine · gping · mtr)")
	f.Bool("with-ai-clis", false, "Check AI CLIs (ollama · apfel · aider · llm)")
	f.Bool("with-doc-clis", false, "Check doc CLIs (mdbook · vale · markdownlint-cli2)")
	f.Bool("with-data-clis", false, "Check data CLIs (jq · yq · csvkit · duckdb · visidata)")
	f.Bool("with-design-clis", false, "Check design CLIs (imagemagick · ffmpeg · svgo · sharp-cli)")
	f.Bool("with-devops-clis", false, "Check devops CLIs (terraform · ansible · pulumi · act)")
	f.Bool("with-mobile-clis", false, "Check mobile CLIs (xcrun · bundler · fastlane · expo · eas-cli)")
	// behaviour
	f.Bool("dry-run", false, "Simulate without writing anything")
	f.Bool("no-tui", false, "Non-interactive mode (CI/CD friendly)")
	f.Bool("audit-only", false, "Report what would change, write JSON to .ulk-reports/, no install")
	f.String("profile", "full", "Skill profile: web|ios|mobile|full")
	f.String("source", "", "Override source directory (default: auto-detect)")
	rootCmd.AddCommand(installCmd)
}

func runInstall(cmd *cobra.Command, _ []string) error {
	flags, err := parseInstallFlags(cmd)
	if err != nil {
		return err
	}

	sourceDir, err := resolveSourceDir(flags.source)
	if err != nil {
		return fmt.Errorf("cannot locate ulk source: %w\nSet ULK_SOURCE or use --source", err)
	}

	claudeDir, err := resolveClaudeDir()
	if err != nil {
		return err
	}

	// Load existing state or create new one
	state, isFirstRun := loadOrNewState(flags, claudeDir)

	// Merge --with-* flags into modules (additive: flags only enable, never disable)
	applyFlags(flags, state)
	applyProfile(flags.profile, state)

	// Launch interactive wizard on first run unless --no-tui or --dry-run
	if isFirstRun && !flags.noTUI && !flags.dryRun {
		result, err := tui.RunWizard(state.EnabledMap())
		if err != nil {
			fmt.Fprintf(os.Stderr, "TUI unavailable, continuing with defaults: %v\n", err)
		} else if result.Canceled {
			fmt.Println("Installation canceled.")
			return nil
		} else {
			for k, v := range result.Modules {
				state.SetEnabled(k, v)
			}
		}
	}

	if flags.auditOnly {
		return runAuditReport(state, sourceDir, claudeDir, isFirstRun)
	}

	if flags.dryRun {
		fmt.Println("[dry-run] ulk install — nothing will be written")
		printModules(state)
		return nil
	}

	if isFirstRun {
		fmt.Printf("First installation — source: %s\n", sourceDir)
	} else {
		fmt.Printf("Reinstalling ulk %s\n", state.Version)
	}

	// Backup current installation before touching anything
	rb, err := installer.NewRollback()
	if err != nil {
		return fmt.Errorf("rollback init: %w", err)
	}
	backup, err := rb.Backup(claudeDir, state.Version)
	if err != nil {
		return fmt.Errorf("backup failed: %w", err)
	}
	state.Backup = backup

	// Run installer
	opts := installer.Options{
		SourceDir: sourceDir,
		ClaudeDir: claudeDir,
		Modules:   state.Modules,
		DryRun:    false,
		Progress:  printProgress,
	}
	result, installErr := installer.New(opts).Run()

	if installErr != nil {
		fmt.Fprintf(os.Stderr, "\n✗ Installation failed: %v\n", installErr)
		fmt.Fprintln(os.Stderr, "  Restoring previous state…")
		if restoreErr := rb.Restore(backup, claudeDir); restoreErr != nil {
			fmt.Fprintf(os.Stderr, "  ✗ Restore failed: %v\n", restoreErr)
		} else {
			fmt.Fprintln(os.Stderr, "  ✓ Previous state restored")
		}
		return installErr
	}

	// Success: update state and persist (last operation)
	state.UpdatedAt = time.Now().UTC()
	if isFirstRun {
		state.InstalledAt = state.UpdatedAt
	}
	if err := installer.Save(state); err != nil {
		return fmt.Errorf("save state: %w", err)
	}

	// Clean up backup now that state is persisted
	rb.Cleanup(backup)

	fmt.Printf("\n✓ ulk installed — %d agents · %d skills · %d subagents\n",
		result.Commands, result.Skills, result.Agents)
	return nil
}

// parseInstallFlags reads cobra flags into installFlags.
func parseInstallFlags(cmd *cobra.Command) (installFlags, error) {
	f := cmd.Flags()
	var flags installFlags
	var err error
	boolFlag := func(name string, dest *bool) {
		if err != nil {
			return
		}
		*dest, err = f.GetBool(name)
	}
	// skills
	boolFlag("with-vps", &flags.withVPS)
	boolFlag("with-teams", &flags.withTeams)
	boolFlag("with-addy-skills", &flags.withAddy)
	boolFlag("with-a11y-skills", &flags.withA11y)
	boolFlag("with-nothing-design", &flags.withNothing)
	boolFlag("with-cwb-app-icon", &flags.withCWBAppIcon)
	boolFlag("with-hue-skill", &flags.withHueSkill)
	boolFlag("with-logo-generator-skill", &flags.withLogoGenerator)
	boolFlag("with-kami-skill", &flags.withKami)
	boolFlag("with-caveman-skill", &flags.withCavemanSkill)
	boolFlag("with-caveman-output-skill", &flags.withCavemanOutput)
	boolFlag("with-managed-agents", &flags.withManagedAgents)
	// hooks
	boolFlag("with-memory-loop", &flags.withMemoryLoop)
	boolFlag("with-xavier-hook", &flags.withXavier)
	boolFlag("with-cli-telemetry", &flags.withTelemetry)
	boolFlag("with-accountability", &flags.withAccountability)
	boolFlag("with-context-mode", &flags.withContextMode)
	boolFlag("with-refusal-scope", &flags.withRefusalScope)
	boolFlag("with-sentinel", &flags.withSentinel)
	boolFlag("with-statusline", &flags.withStatusline)
	// MCP
	boolFlag("with-figma-mcp", &flags.withFigmaMCP)
	boolFlag("with-stitch-mcp", &flags.withStitchMCP)
	// tools
	boolFlag("with-faru", &flags.withFaru)
	boolFlag("with-code-graph", &flags.withCodeGraph)
	// CLI bundles
	boolFlag("with-cloud-clis", &flags.withCloudCLIs)
	boolFlag("with-database-clis", &flags.withDatabaseCLIs)
	boolFlag("with-security-clis", &flags.withSecurityCLIs)
	boolFlag("with-notif-clis", &flags.withNotifCLIs)
	boolFlag("with-container-clis", &flags.withContainerCLIs)
	boolFlag("with-monitoring-clis", &flags.withMonitoringCLIs)
	boolFlag("with-ai-clis", &flags.withAICLIs)
	boolFlag("with-doc-clis", &flags.withDocCLIs)
	boolFlag("with-data-clis", &flags.withDataCLIs)
	boolFlag("with-design-clis", &flags.withDesignCLIs)
	boolFlag("with-devops-clis", &flags.withDevOpsCLIs)
	boolFlag("with-mobile-clis", &flags.withMobileCLIs)
	// behaviour
	boolFlag("dry-run", &flags.dryRun)
	boolFlag("no-tui", &flags.noTUI)
	boolFlag("audit-only", &flags.auditOnly)
	if err != nil {
		return flags, err
	}
	flags.profile, _ = f.GetString("profile")
	flags.source, _ = f.GetString("source")
	return flags, nil
}

// applyFlags enables modules from --with-* flags (additive only).
func applyFlags(flags installFlags, state *installer.State) {
	set := func(key string, v bool) {
		if v {
			state.SetEnabled(key, true)
		}
	}
	// skills
	set("vps", flags.withVPS)
	set("agent-teams", flags.withTeams)
	set("addy-skills", flags.withAddy)
	set("a11y-skills", flags.withA11y)
	set("nothing-design", flags.withNothing)
	set("cwb-app-icon", flags.withCWBAppIcon)
	set("hue-skill", flags.withHueSkill)
	set("logo-generator-skill", flags.withLogoGenerator)
	set("kami-skill", flags.withKami)
	set("caveman-skill", flags.withCavemanSkill)
	set("caveman-output-skill", flags.withCavemanOutput)
	set("managed-agents", flags.withManagedAgents)
	// hooks
	set("memory-loop", flags.withMemoryLoop)
	set("xavier-hook", flags.withXavier)
	set("cli-telemetry", flags.withTelemetry)
	set("accountability", flags.withAccountability)
	set("context-mode", flags.withContextMode)
	set("refusal-scope", flags.withRefusalScope)
	set("sentinel", flags.withSentinel)
	set("statusline", flags.withStatusline)
	// MCP
	set("figma-mcp", flags.withFigmaMCP)
	set("stitch-mcp", flags.withStitchMCP)
	// tools
	set("faru", flags.withFaru)
	set("code-graph", flags.withCodeGraph)
	// CLI bundles
	set("cloud-clis", flags.withCloudCLIs)
	set("database-clis", flags.withDatabaseCLIs)
	set("security-clis", flags.withSecurityCLIs)
	set("notif-clis", flags.withNotifCLIs)
	set("container-clis", flags.withContainerCLIs)
	set("monitoring-clis", flags.withMonitoringCLIs)
	set("ai-clis", flags.withAICLIs)
	set("doc-clis", flags.withDocCLIs)
	set("data-clis", flags.withDataCLIs)
	set("design-clis", flags.withDesignCLIs)
	set("devops-clis", flags.withDevOpsCLIs)
	set("mobile-clis", flags.withMobileCLIs)
}

// applyProfile adjusts module defaults based on --profile.
func applyProfile(profile string, state *installer.State) {
	switch profile {
	case "web":
		state.SetEnabled("swift-skills", false)
		state.SetEnabled("flutter-skills", false)
	case "ios":
		state.SetEnabled("swift-skills", true)
		state.SetEnabled("flutter-skills", false)
	case "mobile":
		state.SetEnabled("swift-skills", true)
		state.SetEnabled("flutter-skills", true)
	case "full":
		state.SetEnabled("figma-skills", true)
		state.SetEnabled("swift-skills", true)
		state.SetEnabled("flutter-skills", true)
	}
}

func loadOrNewState(flags installFlags, claudeDir string) (*installer.State, bool) {
	if state, err := installer.Load(); err == nil {
		return state, false
	}
	return installer.NewState(version, claudeDir), true
}

func resolveClaudeDir() (string, error) {
	if v := os.Getenv("CLAUDE_DIR"); v != "" {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude"), nil
}

// resolveSourceDir finds the ulk repo root containing framework/.
// Priority: explicit flag > ULK_SOURCE env > binary-adjacent > cwd > embedded assets.
func resolveSourceDir(explicit string) (string, error) {
	if explicit != "" {
		return validateSourceDir(explicit)
	}
	if v := os.Getenv("ULK_SOURCE"); v != "" {
		return validateSourceDir(v)
	}
	// Walk up from executable location
	if exe, err := os.Executable(); err == nil {
		for dir := filepath.Dir(exe); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
			if isSourceDir(dir) {
				return dir, nil
			}
		}
	}
	// Try cwd (dev usage)
	if cwd, err := os.Getwd(); err == nil {
		if isSourceDir(cwd) {
			return cwd, nil
		}
	}
	// Last resort: extract embedded assets to a temp dir
	if assets.IsPopulated() {
		tmp, err := os.MkdirTemp("", "ulk-assets-*")
		if err != nil {
			return "", fmt.Errorf("create temp dir: %w", err)
		}
		// Wrap in framework/ structure that isSourceDir expects
		fw := filepath.Join(tmp, "framework")
		if err := assets.ExtractTo(fw); err != nil {
			return "", fmt.Errorf("extract embedded assets: %w", err)
		}
		return tmp, nil
	}
	return "", fmt.Errorf("ulk source not found — set ULK_SOURCE or run from the ulk repo root")
}

func validateSourceDir(dir string) (string, error) {
	if !isSourceDir(dir) {
		return "", fmt.Errorf("%q does not contain framework/commands", dir)
	}
	return dir, nil
}

func isSourceDir(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "framework", "commands"))
	return err == nil
}

func printProgress(step, detail string) {
	fmt.Printf("  %-20s %s\n", step, detail)
}

func printModules(state *installer.State) {
	fmt.Println("\nModules:")
	for _, m := range installer.All {
		status := "○"
		if state.IsEnabled(m.Key) {
			status = "✓"
		}
		fmt.Printf("  %s  %-20s %s\n", status, m.Key, m.Description)
	}
}

type auditModuleEntry struct {
	Key         string `json:"key"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type auditManagedAgentsInfo struct {
	AntCLIAvailable  bool     `json:"antCLIAvailable"`
	AgentsToGenerate []string `json:"agentsToGenerate"`
	AgentCount       int      `json:"agentCount"`
}

type auditReport struct {
	GeneratedAt   string                  `json:"generatedAt"`
	Version       string                  `json:"version"`
	SourceDir     string                  `json:"sourceDir"`
	ClaudeDir     string                  `json:"claudeDir"`
	IsFirstRun    bool                    `json:"isFirstRun"`
	Modules       []auditModuleEntry      `json:"modules"`
	ManagedAgents *auditManagedAgentsInfo `json:"managedAgents,omitempty"`
}

// runAuditReport writes a pre-installation audit JSON to .ulk-reports/ without
// touching ~/.claude. Useful for CI dry-runs and governance checks.
// When managed-agents module is enabled, writes ma-audit-<ts>.json with agent details.
func runAuditReport(state *installer.State, sourceDir, claudeDir string, isFirstRun bool) error {
	modules := make([]auditModuleEntry, 0, len(installer.All))
	enabled := 0
	for _, m := range installer.All {
		on := state.IsEnabled(m.Key)
		if on {
			enabled++
		}
		modules = append(modules, auditModuleEntry{Key: m.Key, Description: m.Description, Enabled: on})
	}

	now := time.Now().UTC()
	r := auditReport{
		GeneratedAt: now.Format(time.RFC3339),
		Version:     state.Version,
		SourceDir:   sourceDir,
		ClaudeDir:   claudeDir,
		IsFirstRun:  isFirstRun,
		Modules:     modules,
	}

	stamp := now.Format("2006-01-02T150405Z")
	prefix := "audit"

	if state.IsEnabled("managed-agents") {
		prefix = "ma-audit"
		r.ManagedAgents = collectManagedAgentsInfo(sourceDir)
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

// collectManagedAgentsInfo runs the generator in dry-run and checks ant CLI availability.
func collectManagedAgentsInfo(sourceDir string) *auditManagedAgentsInfo {
	info := &auditManagedAgentsInfo{}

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
