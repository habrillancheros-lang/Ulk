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

	"github.com/izo/ulk/internal/installer"
	"github.com/izo/ulk/tui"
	"github.com/spf13/cobra"
)

// installFlags holds all parsed flags for `ulk install`.
type installFlags struct {
	// module toggles
	withVPS                 bool
	withTeams               bool
	withFigmaMCP            bool
	withAddy                bool
	withA11y                bool
	withObsidian            bool
	withNothing             bool
	withMemoryLoop          bool
	withXavier              bool
	withTelemetry           bool
	withCWBAppIcon          bool
	withManagedAgents       bool
	withHue                 bool
	withCaveman             bool
	withCavemanOutput       bool
	withTechDebt            bool
	withEngineeringRules    bool
	withCavemanShrink       bool
	withLogoGenerator       bool
	withWebDesign           bool
	withUXMovement          bool
	withLawsOfUX            bool
	withLangGame            bool
	withVisualExplainer     bool
	withAIAdoption          bool
	withEhmoWeb             bool
	withAccountability      bool
	withContextMode         bool
	withRefusalScope        bool
	withSentinel            bool
	withReviewGate          bool
	withWorktreeGuard       bool
	withStatusline          bool
	withFaru                bool
	withoutFaru             bool
	withoutObsidianSkills   bool
	withUpdateCheck         bool
	withoutUpdateCheck      bool
	withHandoff             bool
	withAgentBootstrap      bool
	withAutoSkillReview     bool
	withKami                bool
	withCodeGraph           bool
	withCloudCLIs           bool
	withDatabaseCLIs        bool
	withSecurityCLIs        bool
	withNotifCLIs           bool
	withContainerCLIs       bool
	withMonitoringCLIs      bool
	withAICLIs              bool
	withDocCLIs             bool
	withDataCLIs            bool
	withDesignCLIs          bool
	withDevOpsCLIs          bool
	withMobileCLIs          bool
	withCurlMD              bool
	withMiniBrowser         bool
	withSessionDefaults     bool
	withTokenEfficient      bool
	withBestPractice        bool
	withClaudeSEO           bool
	withClaudeHealth        bool
	withUnderstandAnything  bool
	withJeffallanSkills     bool
	withClaudeHUD           bool
	withClaudeSubconscious  bool
	withCodeburn            bool
	withClaudoscope         bool
	withClaudeReplay        bool
	withDesktopRecorder     bool
	withOneshot             bool
	withPromptCreator       bool
	withMerge               bool
	withSkillManager        bool
	withEnvironmentsManager bool
	withAgentsManagers      bool
	withNextJSSkills        bool
	withPlaywrightQA        bool
	withFigmaSkills         bool
	// behaviour
	dryRun    bool
	noTUI     bool
	fast      bool
	explain   bool
	auditOnly bool
	wizard    bool // deprecated: wizard is now the default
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
	f.Bool("with-vps", false, "Include VPS agents")
	f.Bool("with-teams", false, "Enable Agent Teams (experimental)")
	f.Bool("with-figma-skills", false, "Install Figma skills (figma-use · implement-design · code-connect · generate-library · generate-design · create-design-system-rules · create-new-file)")
	f.Bool("with-figma-mcp", false, "Configure Figma MCP server")
	f.Bool("with-addy-skills", false, "Install addyosmani community skills")
	f.Bool("with-a11y-skills", false, "Install accessibility skills (RAWeb/RAAM)")
	f.Bool("with-obsidian-skills", false, "Install Obsidian skills (kepano)")
	f.Bool("with-nothing-design", false, "Install Nothing design system skill")
	f.Bool("with-memory-loop", false, "Install memory loop hooks")
	f.Bool("with-xavier-hook", false, "Install Xavier context check hook")
	f.Bool("with-auto-skill-review", false, "Enable Auto Dream skill generation with pending review mode")
	f.Bool("with-cli-telemetry", false, "Install CLI usage tracking hook")
	f.Bool("with-cwb-app-icon", false, "Install cwb-app-icon skill (requires OpenAI key)")
	f.Bool("with-managed-agents", false, "Install Managed Agents support (ant CLI + YAML generator, Anthropic beta)")
	f.Bool("with-hue-skill", false, "Install Hue design language generator skill")
	f.Bool("with-caveman-skill", false, "Install caveman token compression skill")
	f.Bool("with-caveman-output-skill", false, "Install /caveman output mode skill (-79% tokens)")
	f.Bool("with-tech-debt-skill", false, "Install /tech-debt-audit skill (ksimback, MIT) — file-cited tech debt audit → TECH_DEBT_AUDIT.md")
	f.Bool("with-engineering-rules", false, "Install path-scoped engineering rules (Clean Code, Clean Arch, DDD Distilled, Pragmatic Programmer, Release It! — ciembor/agent-rules-books, MIT) → ~/.claude/rules/books/")
	f.Bool("with-caveman-shrink", false, "Install caveman-shrink MCP proxy (-60% cache write on tools/list descriptions)")
	f.Bool("with-logo-generator-skill", false, "Install logo generator skill (requires GEMINI_API_KEY)")
	f.Bool("with-web-design-skill", false, "Install /web-design-guidelines skill (vercel-labs, MIT) — UI code review against Web Interface Guidelines")
	f.Bool("with-ux-movement-skill", false, "Install ux-movement-design skill (rogertinch, MIT) — UX advisor on UX Movement corpus (319 articles, Anthony Hobday)")
	f.Bool("with-laws-of-ux-skill", false, "Install laws-of-ux-design skill (rogertinch, MIT) — audit UI against the 30 Laws of UX (lawsofux.com)")
	f.Bool("with-lang-game-skill", false, "Install lang-game-design skill (rogertinch, MIT) — tabletop game design consultant on Eric M. Lang's 28 tenets")
	f.Bool("with-visual-explainer-skill", false, "Install visual-explainer skill (nicobailon, MIT) — terminal output → self-contained HTML (Mermaid diagrams, diff/plan review, slides, tables) → ~/.agent/diagrams/")
	f.Bool("with-ai-adoption-skill", false, "Install /ai-adoption skill (ulk, MIT; methodology from StephanSchmidt/loupe) — measure AI authorship from git commit signals, render deck via visual-explainer")
	f.Bool("with-ehmo-web-skill", false, "Install web-platform-guidelines skill (ehmo, MIT) — web platform design + WCAG 2.2 reference (renamed from web-design-guidelines to avoid the vercel-labs collision)")
	f.Bool("with-accountability", false, "Install accountability audit trail hook (mutations → accountability.jsonl + read coverage ratio → read-coverage.jsonl)")
	f.Bool("with-context-mode", false, "Install context-mode SQLite hook (saves -$8 to -$24/month)")
	f.Bool("with-refusal-scope", false, "Install refusal-scope PreToolUse enforcer hook")
	f.Bool("with-sentinel", false, "Install Sentinel cascade hook (pre-push + pre-deploy gates)")
	f.Bool("with-review-gate", false, "Install review-gate Stop hook (reminds /code-review + /simplify when non-doc files changed without a fresh review — 0 tokens)")
	f.Bool("with-worktree-guard", false, "Install worktree-guard SessionStart hook (warns when another Claude session shares the working tree, recommends ulk wt — 0 tokens)")
	f.Bool("with-statusline", false, "Install ulk statusline (cwd · model · ctx% · P0 Kanban · git hash)")
	f.Bool("with-faru", false, "Install faru kanban CLI (default since 2026-05-18; flag kept for compat)")
	f.Bool("without-faru", false, "Skip faru install (keeps project in obsidian legacy mode)")
	f.Bool("without-obsidian-skills", false, "Skip the bundled Obsidian/kepano skills (enabled by default)")
	f.Bool("with-update-check", false, "Install daily update-check hook (default on; flag kept for compat)")
	f.Bool("without-update-check", false, "Skip the daily update-check hook (Bruce Phase 0.6)")
	f.Bool("with-handoff-hook", false, "Install /ulk:handoff skill + Stop/SessionStart hooks (session continuity snapshot — 0 tokens)")
	f.Bool("with-agent-bootstrap", false, "Install opt-in SessionStart agent-discovery forcing-function (bounded pivot mini-card + Red Flags — 0 tokens)")
	f.Bool("with-kami-skill", false, "Install kami documents skill (npx skills add tw93/kami)")
	f.Bool("with-code-graph", false, "Print Code Review Graph install instructions (Python 3.10+ required)")
	f.Bool("with-session-defaults", false, "Install /session-defaults skill (writes CLAUDE_CODE_DISABLE_1M_CONTEXT + CLAUDE_AUTOCOMPACT_PCT_OVERRIDE to settings.json)")
	f.Bool("with-cloud-clis", false, "Install cloud CLIs (aws, gcloud, doctl, railway, fly…)")
	f.Bool("with-database-clis", false, "Install database CLIs (neonctl, supabase, psql…)")
	f.Bool("with-security-clis", false, "Install security CLIs (trivy, snyk, semgrep…)")
	f.Bool("with-notif-clis", false, "Install notification CLIs (resend, twilio, ntfy…)")
	f.Bool("with-container-clis", false, "Install container CLIs (docker, kubectl, helm, k9s…)")
	f.Bool("with-monitoring-clis", false, "Install monitoring CLIs (vegeta, hyperfine, gping, mtr…)")
	f.Bool("with-ai-clis", false, "Install AI CLIs (ollama, apfel, aider, llm…)")
	f.Bool("with-doc-clis", false, "Install documentation CLIs (mdbook, vale, markdownlint…)")
	f.Bool("with-data-clis", false, "Install data CLIs (jq, yq, csvkit, duckdb…)")
	f.Bool("with-design-clis", false, "Install design CLIs (imagemagick, ffmpeg, svgo…)")
	f.Bool("with-devops-clis", false, "Install DevOps CLIs (terraform, ansible, pulumi, act…)")
	f.Bool("with-mobile-clis", false, "Install mobile CLIs (fastlane, expo, eas-cli…)")
	f.Bool("with-curl-md", false, "Install curl.md CLI (URL → Markdown for agents — enabled by default)")
	f.Bool("with-mini-browser", false, "Install mb (mini-browser) CLI — primary browser tool for agents (enabled by default)")
	f.Bool("with-token-efficient-skill", false, "Install token-efficient CLAUDE.md drop-in skill (drona23, MIT) — cuts Claude output tokens by ~63%")
	f.Bool("with-best-practice-skill", false, "Install Claude Code best-practice reference skill (shanraisshan)")
	f.Bool("with-claude-seo-skill", false, "Install /claude-seo universal SEO + GEO skill (AgriciDaniel, MIT)")
	f.Bool("with-claude-health-skill", false, "Install /health Claude Code config audit skill (tw93, MIT)")
	f.Bool("with-understand-anything-skill", false, "Install /understand-anything codebase knowledge-graph skill (Lum1104, MIT)")
	f.Bool("with-jeffallan-skills", false, "Install Jeffallan/claude-skills catalog reference (cherry-pick, do NOT auto-install all 66)")
	f.Bool("with-claude-hud", false, "Print install instructions for claude-hud Claude Code plugin (jarrodwatts, MIT)")
	f.Bool("with-claude-subconscious", false, "Print install instructions for claude-subconscious memory plugin (letta-ai, experimental)")
	f.Bool("with-codeburn", false, "Print install instructions for codeburn TUI cost dashboard (AgentSeal, MIT)")
	f.Bool("with-claudoscope", false, "Print install instructions for Claudoscope macOS dashboard (cordwainersmith)")
	f.Bool("with-claude-replay", false, "Print install instructions for claude-replay HTML session replayer (es617)")
	f.Bool("with-desktop-recorder-skill", false, "Install desktop-recorder skill (MobAI-App, MIT) + deskagent CLI (brew, macOS 14+ Apple Silicon) — macOS screencasts via ScreenCaptureKit")
	f.Bool("with-oneshot-skill", false, "Install /oneshot skill (izo, MIT) — ultra-fast Explore→Code→Test→Ship workflow, absorbs commit+ultrathink")
	f.Bool("with-prompt-creator-skill", false, "Install /prompt-creator skill (izo, MIT) — expert prompt engineering for Claude/GPT, Phase 0 discovery interview (from grill-me)")
	f.Bool("with-merge-skill", false, "Install /merge skill (izo, MIT) — intelligent branch merge + Mode FIX for PR review comments (absorbs fix-pr-comments)")
	f.Bool("with-skill-manager-skill", false, "Install /skill-manager skill (izo, MIT) — SKILL.md authoring across platforms + AGENTS.md/rules management (absorbs rules-manager)")
	f.Bool("with-environments-manager-skill", false, "Install /environments-manager skill (izo, MIT) — per-worktree setup for Claude Code, Cursor, Codex; worktree-up/down/dev scripts")
	f.Bool("with-agents-managers-skill", false, "Install /agents-managers skill (izo, MIT) — expert guide for creating Claude Code agents with ulk conventions")
	f.Bool("with-nextjs-skills", false, "Install Next.js skill bundle (izo, MIT) — 4 skills: nextjs-setup-project, nextjs-add-prisma-db, nextjs-setup-better-auth, create-vitejs-app")
	f.Bool("with-playwright-qa-skill", false, "Install /playwright-qa skill (Shubham Sharma, MIT) — live QA audit: headed browser, video+chapters, console errors, HTML report")
	f.Bool("dry-run", false, "Simulate without writing anything")
	f.Bool("no-tui", false, "Non-interactive mode (CI/CD friendly)")
	f.Bool("fast", false, "Quick reinstall — skips wizard, plain output")
	f.Bool("explain", false, "Show didactic micro-explanations during install (re-enables pedagogy in --fast mode)")
	f.Bool("wizard", false, "Deprecated: wizard is now the default")
	f.Bool("audit-only", false, "Report what would change, write JSON to .ulk-reports/, no install")
	f.String("profile", "full", "Skill profile: web|ios|mobile|minimal|full|token-saver")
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

	// Load existing state or create new one; always stamp the current binary version.
	state, isFirstRun := loadOrNewState(flags, claudeDir)
	if version != "dev" {
		state.Version = version
	}

	// Merge --with-* flags into modules (additive: flags only enable, never disable)
	applyFlags(flags, state)
	applyProfile(flags.profile, state)

	// Wizard is the default — skip only with --fast, --no-tui, --dry-run, or --audit-only
	if !flags.fast && !flags.noTUI && !flags.dryRun && !flags.auditOnly {
		tui.PrintSplash(state.Version, len(installer.All))
		result, err := tui.RunWizard(state.Modules)
		if err != nil {
			fmt.Fprintf(os.Stderr, "TUI unavailable, continuing with defaults: %v\n", err)
		} else if result.Canceled {
			fmt.Println("Installation canceled.")
			return nil
		} else {
			state.Modules = result.Modules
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

	// Fast mode: compact header (no wizard); no-tui: plain header
	if flags.fast && !flags.noTUI {
		tui.PrintFastHeader(state.Version, len(installer.All))
	} else if flags.noTUI {
		if isFirstRun {
			fmt.Printf("First installation — source: %s\n", sourceDir)
		} else {
			fmt.Printf("Reinstalling ulk %s\n", state.Version)
		}
	}
	// default (wizard) mode: header already shown via PrintSplash above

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

	// Run installer — animated TUI progress for all interactive modes, plain for --no-tui
	opts := installer.Options{
		SourceDir: sourceDir,
		ClaudeDir: claudeDir,
		Modules:   state.Modules,
		DryRun:    false,
	}
	// Didactic content: shown in TUI (always) and --no-tui (always); in --fast
	// it is muted by default and only re-enabled with --explain.
	pedagogy := buildPedagogyMap()
	tuiPedagogy := pedagogy
	if flags.fast && !flags.explain {
		tuiPedagogy = nil
	}

	var result *installer.Result
	var installErr error
	if !flags.noTUI {
		total := countEnabledModules(state) + 2
		installErr = tui.RunInstallProgress(total, tuiPedagogy, func(cb tui.ProgressCallbacks) error {
			opts.Progress = cb.Step
			opts.ProgressTool = cb.SubStep
			var err error
			result, err = installer.New(opts).Run()
			return err
		})
	} else {
		total := countEnabledModules(state) + 2
		printer := tui.NewProgressPrinter(total, pedagogy)
		opts.Progress = printer.Step
		opts.ProgressTool = printSubStep
		result, installErr = installer.New(opts).Run()
	}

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

	// Persist source dir so future invocations from any cwd can find the repo
	_ = persistSourceDir(sourceDir)

	// Clean up backup now that state is persisted
	rb.Cleanup(backup)

	// Count enabled modules
	enabled := 0
	for _, v := range state.Modules {
		if v {
			enabled++
		}
	}
	tui.PrintDone(tui.DoneResult{
		Commands: result.Commands,
		Agents:   result.Agents,
		Skills:   result.Skills,
		Modules:  enabled,
		Version:  state.Version,
		Tools:    toToolOutcomes(result.Tools),
		Outcomes: buildModuleOutcomes(state),
	})
	return nil
}

// buildModuleOutcomes joins the enabled modules in state.Modules with
// installer.All to produce the didactic ModuleOutcome list consumed by the
// Done screen. Only enabled modules are included — the recap is filtered, not
// a wall of 54 lines.
func buildModuleOutcomes(state *installer.State) []tui.ModuleOutcome {
	var out []tui.ModuleOutcome
	for _, m := range installer.All {
		if !state.Modules[m.Key()] {
			continue
		}
		out = append(out, tui.ModuleOutcome{
			Key:      m.Key(),
			Label:    m.Label(),
			Category: m.Category(),
			Pedagogy: m.Pedagogy(),
		})
	}
	return out
}

// toToolOutcomes converts installer.ToolOutcome → tui.ToolOutcome so the
// presentation layer stays decoupled from the installer package.
func toToolOutcomes(in []installer.ToolOutcome) []tui.ToolOutcome {
	if len(in) == 0 {
		return nil
	}
	out := make([]tui.ToolOutcome, len(in))
	for i, t := range in {
		out[i] = tui.ToolOutcome{
			Bundle: t.Bundle,
			Tool:   t.Tool,
			Status: t.Status,
			Detail: t.Detail,
			Recipe: t.Recipe,
		}
	}
	return out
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
	boolFlag("with-vps", &flags.withVPS)
	boolFlag("with-teams", &flags.withTeams)
	boolFlag("with-figma-skills", &flags.withFigmaSkills)
	boolFlag("with-figma-mcp", &flags.withFigmaMCP)
	boolFlag("with-addy-skills", &flags.withAddy)
	boolFlag("with-a11y-skills", &flags.withA11y)
	boolFlag("with-obsidian-skills", &flags.withObsidian)
	boolFlag("with-nothing-design", &flags.withNothing)
	boolFlag("with-memory-loop", &flags.withMemoryLoop)
	boolFlag("with-xavier-hook", &flags.withXavier)
	boolFlag("with-cli-telemetry", &flags.withTelemetry)
	boolFlag("with-cwb-app-icon", &flags.withCWBAppIcon)
	boolFlag("with-managed-agents", &flags.withManagedAgents)
	boolFlag("with-hue-skill", &flags.withHue)
	boolFlag("with-caveman-skill", &flags.withCaveman)
	boolFlag("with-caveman-output-skill", &flags.withCavemanOutput)
	boolFlag("with-tech-debt-skill", &flags.withTechDebt)
	boolFlag("with-engineering-rules", &flags.withEngineeringRules)
	boolFlag("with-caveman-shrink", &flags.withCavemanShrink)
	boolFlag("with-logo-generator-skill", &flags.withLogoGenerator)
	boolFlag("with-web-design-skill", &flags.withWebDesign)
	boolFlag("with-ux-movement-skill", &flags.withUXMovement)
	boolFlag("with-laws-of-ux-skill", &flags.withLawsOfUX)
	boolFlag("with-lang-game-skill", &flags.withLangGame)
	boolFlag("with-visual-explainer-skill", &flags.withVisualExplainer)
	boolFlag("with-ai-adoption-skill", &flags.withAIAdoption)
	boolFlag("with-ehmo-web-skill", &flags.withEhmoWeb)
	boolFlag("with-accountability", &flags.withAccountability)
	boolFlag("with-context-mode", &flags.withContextMode)
	boolFlag("with-refusal-scope", &flags.withRefusalScope)
	boolFlag("with-sentinel", &flags.withSentinel)
	boolFlag("with-review-gate", &flags.withReviewGate)
	boolFlag("with-worktree-guard", &flags.withWorktreeGuard)
	boolFlag("with-statusline", &flags.withStatusline)
	boolFlag("with-faru", &flags.withFaru)
	boolFlag("without-faru", &flags.withoutFaru)
	boolFlag("without-obsidian-skills", &flags.withoutObsidianSkills)
	boolFlag("with-update-check", &flags.withUpdateCheck)
	boolFlag("without-update-check", &flags.withoutUpdateCheck)
	boolFlag("with-handoff-hook", &flags.withHandoff)
	boolFlag("with-agent-bootstrap", &flags.withAgentBootstrap)
	boolFlag("with-auto-skill-review", &flags.withAutoSkillReview)
	boolFlag("with-kami-skill", &flags.withKami)
	boolFlag("with-code-graph", &flags.withCodeGraph)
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
	boolFlag("with-curl-md", &flags.withCurlMD)
	boolFlag("with-mini-browser", &flags.withMiniBrowser)
	boolFlag("with-session-defaults", &flags.withSessionDefaults)
	boolFlag("with-token-efficient-skill", &flags.withTokenEfficient)
	boolFlag("with-best-practice-skill", &flags.withBestPractice)
	boolFlag("with-claude-seo-skill", &flags.withClaudeSEO)
	boolFlag("with-claude-health-skill", &flags.withClaudeHealth)
	boolFlag("with-understand-anything-skill", &flags.withUnderstandAnything)
	boolFlag("with-jeffallan-skills", &flags.withJeffallanSkills)
	boolFlag("with-claude-hud", &flags.withClaudeHUD)
	boolFlag("with-claude-subconscious", &flags.withClaudeSubconscious)
	boolFlag("with-codeburn", &flags.withCodeburn)
	boolFlag("with-claudoscope", &flags.withClaudoscope)
	boolFlag("with-claude-replay", &flags.withClaudeReplay)
	boolFlag("with-desktop-recorder-skill", &flags.withDesktopRecorder)
	boolFlag("with-oneshot-skill", &flags.withOneshot)
	boolFlag("with-prompt-creator-skill", &flags.withPromptCreator)
	boolFlag("with-merge-skill", &flags.withMerge)
	boolFlag("with-skill-manager-skill", &flags.withSkillManager)
	boolFlag("with-environments-manager-skill", &flags.withEnvironmentsManager)
	boolFlag("with-agents-managers-skill", &flags.withAgentsManagers)
	boolFlag("with-nextjs-skills", &flags.withNextJSSkills)
	boolFlag("with-playwright-qa-skill", &flags.withPlaywrightQA)
	boolFlag("dry-run", &flags.dryRun)
	boolFlag("no-tui", &flags.noTUI)
	boolFlag("fast", &flags.fast)
	boolFlag("explain", &flags.explain)
	boolFlag("wizard", &flags.wizard)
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
			state.Modules[key] = true
		}
	}
	set("vps", flags.withVPS)
	set("agent-teams", flags.withTeams)
	set("figma-skills", flags.withFigmaSkills)
	set("figma-mcp", flags.withFigmaMCP)
	set("addy-skills", flags.withAddy)
	set("a11y-skills", flags.withA11y)
	set("obsidian-skills", flags.withObsidian)
	set("nothing-design", flags.withNothing)
	set("memory-loop", flags.withMemoryLoop)
	set("xavier-hook", flags.withXavier)
	set("cli-telemetry", flags.withTelemetry)
	set("cwb-app-icon", flags.withCWBAppIcon)
	set("managed-agents", flags.withManagedAgents)
	set("hue", flags.withHue)
	set("caveman", flags.withCaveman)
	set("caveman-output", flags.withCavemanOutput)
	set("tech-debt-audit", flags.withTechDebt)
	set("engineering-rules", flags.withEngineeringRules)
	set("caveman-shrink", flags.withCavemanShrink)
	set("logo-generator", flags.withLogoGenerator)
	set("web-design-guidelines", flags.withWebDesign)
	set("ux-movement-design", flags.withUXMovement)
	set("laws-of-ux-design", flags.withLawsOfUX)
	set("lang-game-design", flags.withLangGame)
	set("visual-explainer", flags.withVisualExplainer)
	set("ai-adoption", flags.withAIAdoption)
	set("ehmo-web-platform", flags.withEhmoWeb)
	set("accountability", flags.withAccountability)
	set("context-mode", flags.withContextMode)
	set("refusal-scope", flags.withRefusalScope)
	set("sentinel", flags.withSentinel)
	set("review-gate", flags.withReviewGate)
	set("worktree-guard", flags.withWorktreeGuard)
	set("statusline", flags.withStatusline)
	set("faru", flags.withFaru)
	set("handoff-hook", flags.withHandoff)
	set("agent-bootstrap", flags.withAgentBootstrap)
	set("auto-skill-review", flags.withAutoSkillReview)
	set("kami", flags.withKami)
	set("code-graph", flags.withCodeGraph)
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
	set("curl-md", flags.withCurlMD)
	set("mini-browser", flags.withMiniBrowser)
	set("session-defaults", flags.withSessionDefaults)
	set("token-efficient", flags.withTokenEfficient)
	set("best-practice", flags.withBestPractice)
	set("claude-seo", flags.withClaudeSEO)
	set("claude-health", flags.withClaudeHealth)
	set("understand-anything", flags.withUnderstandAnything)
	set("jeffallan-skills", flags.withJeffallanSkills)
	set("claude-hud", flags.withClaudeHUD)
	set("claude-subconscious", flags.withClaudeSubconscious)
	set("codeburn", flags.withCodeburn)
	set("claudoscope", flags.withClaudoscope)
	set("claude-replay", flags.withClaudeReplay)
	set("desktop-recorder", flags.withDesktopRecorder)
	set("oneshot", flags.withOneshot)
	set("prompt-creator", flags.withPromptCreator)
	set("merge", flags.withMerge)
	set("skill-manager", flags.withSkillManager)
	set("environments-manager", flags.withEnvironmentsManager)
	set("agents-managers", flags.withAgentsManagers)
	set("nextjs-skills", flags.withNextJSSkills)
	set("playwright-qa", flags.withPlaywrightQA)

	// --without-* flags: explicit opt-out for modules that are enabledByDefault.
	// These run AFTER the additive --with-* loop so the user's intent wins.
	if flags.withoutFaru {
		state.Modules["faru"] = false
	}
	if flags.withoutObsidianSkills {
		state.Modules["obsidian-skills"] = false
	}
	if flags.withoutUpdateCheck {
		state.Modules["update-check"] = false
	}
}

// applyProfile adjusts module defaults based on --profile.
func applyProfile(profile string, state *installer.State) {
	switch profile {
	case "web":
		state.Modules["swift-skills"] = false
		state.Modules["flutter-skills"] = false
	case "ios":
		state.Modules["swift-skills"] = true
		state.Modules["flutter-skills"] = false
	case "mobile":
		state.Modules["swift-skills"] = true
		state.Modules["flutter-skills"] = true
	case "full":
		state.Modules["figma-skills"] = true
		state.Modules["swift-skills"] = true
		state.Modules["flutter-skills"] = true
	case "minimal":
		// Core agents only — no platform-specific skills
		state.Modules["swift-skills"] = false
		state.Modules["flutter-skills"] = false
		state.Modules["figma-skills"] = false
	case "token-saver":
		// Minimal base + token optimization bundle
		state.Modules["swift-skills"] = false
		state.Modules["flutter-skills"] = false
		state.Modules["figma-skills"] = false
		state.Modules["caveman-output"] = true
		state.Modules["session-defaults"] = true
		state.Modules["context-mode"] = true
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
// Priority: explicit flag > ULK_SOURCE env > binary-adjacent > persisted (~/.ulk/source-path) > cwd.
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
	// Persisted path from previous install
	if dir := loadPersistedSourceDir(); dir != "" && isSourceDir(dir) {
		return dir, nil
	}
	// Fallback: cwd (dev usage)
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return validateSourceDir(cwd)
}

func sourcePathFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".ulk", "source-path")
}

func loadPersistedSourceDir() string {
	p := sourcePathFile()
	if p == "" {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func persistSourceDir(dir string) error {
	p := sourcePathFile()
	if p == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(dir+"\n"), 0644)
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

// buildPedagogyMap builds a label → Pedagogy lookup from installer.All.
// Keyed by module Label because that is the string modules emit as
// StepMsg.Step (see installer/*.go — ctx.progress(m.label, …)). Installer-level
// steps that have no backing module ("Agents", "Subagents", "Skills ulk")
// simply have no entry and degrade gracefully to no didactic line.
func buildPedagogyMap() map[string]installer.Pedagogy {
	m := make(map[string]installer.Pedagogy, len(installer.All))
	for _, mod := range installer.All {
		m[mod.Label()] = mod.Pedagogy()
	}
	return m
}

// printSubStep is the --no-tui counterpart of the bubbletea SubStepMsg flow.
// We swallow "installing" events (they would be replaced by a final state and
// just add noise on a flat stdout) and only print final outcomes indented.
func printSubStep(tool, status, detail string) {
	if status == tui.SubStatusInstalling {
		return
	}
	var glyph string
	switch status {
	case tui.SubStatusInstalled:
		glyph = "✓"
	case tui.SubStatusSkipped:
		glyph = "⊘"
	case tui.SubStatusFailed:
		glyph = "✗"
	default:
		glyph = "·"
	}
	if detail != "" {
		fmt.Printf("         %s %s — %s\n", glyph, tool, detail)
	} else {
		fmt.Printf("         %s %s\n", glyph, tool)
	}
}

func countEnabledModules(state *installer.State) int {
	n := 0
	for _, v := range state.Modules {
		if v {
			n++
		}
	}
	return n
}

func printModules(state *installer.State) {
	fmt.Println("\nModules:")
	for _, m := range installer.All {
		status := "○"
		if state.Modules[m.Key()] {
			status = "✓"
		}
		fmt.Printf("  %s  %-20s %s\n", status, m.Key(), m.Description())
	}
}

type auditModuleEntry struct {
	Key         string             `json:"key"`
	Description string             `json:"description"`
	Enabled     bool               `json:"enabled"`
	Pedagogy    auditPedagogyEntry `json:"pedagogy"`
}

// auditPedagogyEntry mirrors installer.Pedagogy in the --audit-only JSON so
// governance tooling (and the macOS app) can read the didactic content of
// each module without parsing the catalog.
type auditPedagogyEntry struct {
	Why     string `json:"why"`
	Unlocks string `json:"unlocks"`
	Without string `json:"without"`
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
		on := state.Modules[m.Key()]
		if on {
			enabled++
		}
		p := m.Pedagogy()
		modules = append(modules, auditModuleEntry{
			Key:         m.Key(),
			Description: m.Description(),
			Enabled:     on,
			Pedagogy: auditPedagogyEntry{
				Why:     p.Why,
				Unlocks: p.Unlocks,
				Without: p.Without,
			},
		})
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

	if state.Modules["managed-agents"] {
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
