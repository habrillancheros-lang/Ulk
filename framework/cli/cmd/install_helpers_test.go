package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

// ── applyFlags opt-out (--without-*) ────────────────────────────────────────

func TestApplyFlagsWithoutObsidianSkills(t *testing.T) {
	// obsidian-skills is enabledByDefault; --without-obsidian-skills must flip
	// it off even though it starts true.
	state := &installer.State{Modules: map[string]bool{"obsidian-skills": true}}
	applyFlags(installFlags{withoutObsidianSkills: true}, state)
	if state.Modules["obsidian-skills"] {
		t.Error("--without-obsidian-skills must disable the obsidian-skills module")
	}
}

func TestApplyFlagsKeepsObsidianSkillsByDefault(t *testing.T) {
	// Without the opt-out, the default-enabled module stays on.
	state := &installer.State{Modules: map[string]bool{"obsidian-skills": true}}
	applyFlags(installFlags{}, state)
	if !state.Modules["obsidian-skills"] {
		t.Error("obsidian-skills must remain enabled when --without-obsidian-skills is absent")
	}
}

// ── countEnabledModules ─────────────────────────────────────────────────────

func TestCountEnabledModulesEmpty(t *testing.T) {
	state := &installer.State{Modules: map[string]bool{}}
	if got := countEnabledModules(state); got != 0 {
		t.Errorf("expected 0, got %d", got)
	}
}

func TestCountEnabledModulesMixed(t *testing.T) {
	state := &installer.State{Modules: map[string]bool{
		"vps":         true,
		"memory-loop": false,
		"statusline":  true,
		"sentinel":    false,
		"hue":         true,
	}}
	if got := countEnabledModules(state); got != 3 {
		t.Errorf("expected 3 enabled, got %d", got)
	}
}

// ── resolveClaudeDir ────────────────────────────────────────────────────────

func TestResolveClaudeDirEnvOverride(t *testing.T) {
	t.Setenv("CLAUDE_DIR", "/tmp/test-claude")
	got, err := resolveClaudeDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/tmp/test-claude" {
		t.Errorf("env override ignored, got %q", got)
	}
}

func TestResolveClaudeDirDefault(t *testing.T) {
	t.Setenv("CLAUDE_DIR", "")
	got, err := resolveClaudeDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(got, "/.claude") {
		t.Errorf("default must end with /.claude, got %q", got)
	}
}

// ── validateSourceDir ───────────────────────────────────────────────────────

func TestValidateSourceDirOK(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "framework", "commands"), 0755)
	got, err := validateSourceDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != dir {
		t.Errorf("expected %q, got %q", dir, got)
	}
}

func TestValidateSourceDirFails(t *testing.T) {
	dir := t.TempDir() // no framework/commands subdir
	_, err := validateSourceDir(dir)
	if err == nil {
		t.Fatal("expected error for dir without framework/commands")
	}
	if !strings.Contains(err.Error(), "framework/commands") {
		t.Errorf("error must mention framework/commands, got %v", err)
	}
}

// ── parseInstallFlags ───────────────────────────────────────────────────────

func registeredCmd() *cobra.Command {
	c := &cobra.Command{Use: "install"}
	f := c.Flags()
	// Mirror the subset we care about — same flag names as install.go init().
	for _, name := range []string{
		"with-vps", "with-teams", "with-figma-mcp", "with-addy-skills", "with-a11y-skills",
		"with-obsidian-skills", "with-nothing-design", "with-memory-loop", "with-xavier-hook", "with-handoff-hook", "with-agent-bootstrap", "with-auto-skill-review",
		"with-cli-telemetry", "with-cwb-app-icon", "with-managed-agents", "with-hue-skill",
		"with-caveman-skill", "with-caveman-output-skill", "with-tech-debt-skill", "with-engineering-rules", "with-caveman-shrink",
		"with-logo-generator-skill", "with-web-design-skill",
		"with-ux-movement-skill", "with-laws-of-ux-skill", "with-lang-game-skill", "with-visual-explainer-skill", "with-ai-adoption-skill", "with-ehmo-web-skill", "with-curl-md",
		"with-accountability", "with-context-mode", "with-refusal-scope", "with-sentinel", "with-review-gate", "with-worktree-guard",
		"with-statusline", "with-faru", "without-faru", "without-obsidian-skills", "with-update-check", "without-update-check", "with-kami-skill", "with-code-graph",
		"with-cloud-clis", "with-database-clis", "with-security-clis", "with-notif-clis",
		"with-container-clis", "with-monitoring-clis", "with-ai-clis", "with-doc-clis",
		"with-data-clis", "with-design-clis", "with-devops-clis", "with-mobile-clis",
		"with-mini-browser", "with-session-defaults",
		"with-token-efficient-skill", "with-best-practice-skill", "with-claude-seo-skill",
		"with-claude-health-skill", "with-understand-anything-skill", "with-jeffallan-skills",
		"with-claude-hud", "with-claude-subconscious", "with-codeburn", "with-claudoscope", "with-claude-replay",
		"with-desktop-recorder-skill",
		"with-oneshot-skill", "with-prompt-creator-skill", "with-merge-skill",
		"with-skill-manager-skill", "with-environments-manager-skill", "with-agents-managers-skill",
		"with-nextjs-skills", "with-playwright-qa-skill", "with-figma-skills",
		"dry-run", "no-tui", "fast", "explain", "wizard", "audit-only",
	} {
		f.Bool(name, false, "")
	}
	f.String("profile", "", "")
	f.String("source", "", "")
	return c
}

func TestParseInstallFlagsDefaults(t *testing.T) {
	c := registeredCmd()
	flags, err := parseInstallFlags(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if flags.dryRun || flags.noTUI || flags.withVPS || flags.fast {
		t.Errorf("expected all flags false by default, got %+v", flags)
	}
	if flags.profile != "" || flags.source != "" {
		t.Errorf("expected empty profile/source, got %q / %q", flags.profile, flags.source)
	}
}

func TestParseInstallFlagsBoolsPropagate(t *testing.T) {
	c := registeredCmd()
	if err := c.Flags().Set("with-vps", "true"); err != nil {
		t.Fatal(err)
	}
	if err := c.Flags().Set("with-statusline", "true"); err != nil {
		t.Fatal(err)
	}
	if err := c.Flags().Set("dry-run", "true"); err != nil {
		t.Fatal(err)
	}
	if err := c.Flags().Set("profile", "ios"); err != nil {
		t.Fatal(err)
	}
	flags, err := parseInstallFlags(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !flags.withVPS || !flags.withStatusline || !flags.dryRun {
		t.Errorf("bool flags not propagated, got %+v", flags)
	}
	if flags.profile != "ios" {
		t.Errorf("profile not propagated, got %q", flags.profile)
	}
}

// ── printModules ────────────────────────────────────────────────────────────

func TestPrintModulesOutputsAll(t *testing.T) {
	state := &installer.State{Modules: map[string]bool{
		"vps":        true,
		"statusline": false,
	}}

	// Capture stdout — printModules writes to fmt.Print*.
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	printModules(state)
	_ = w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	out := buf.String()

	if !strings.Contains(out, "Modules:") {
		t.Errorf("missing header, got %q", out)
	}
	// There must be at least one ✓ and one ○ given mixed input plus the
	// installer.All catalogue ; we check for both glyphs.
	if !strings.Contains(out, "✓") {
		t.Errorf("no enabled marker found, got %q", out)
	}
	if !strings.Contains(out, "○") {
		t.Errorf("no disabled marker found, got %q", out)
	}
}

// ── printProgress ───────────────────────────────────────────────────────────

func TestPrintProgress(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	printProgress("step1", "doing X")
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	out := buf.String()
	if !strings.Contains(out, "step1") || !strings.Contains(out, "doing X") {
		t.Errorf("printProgress output missing fields, got %q", out)
	}
}

// ── loadOrNewState ──────────────────────────────────────────────────────────

func TestLoadOrNewStateNew(t *testing.T) {
	// Force installer.Load to fail by pointing HOME at an empty tmpdir.
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("ULK_HOME", tmp+"/.ulk-nonexistent")

	state, isNew := loadOrNewState(installFlags{}, "/tmp/claude")
	if state == nil {
		t.Fatal("expected non-nil state")
	}
	if !isNew {
		t.Errorf("expected isNew=true on missing state.json")
	}
	if state.Modules == nil {
		t.Errorf("new state must have non-nil Modules map")
	}
}
