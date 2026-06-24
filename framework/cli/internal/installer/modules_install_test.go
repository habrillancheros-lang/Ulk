package installer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// captureCtx returns a dry-run installer context that records progress calls.
func captureCtx(t *testing.T) (*Context, *[]string) {
	t.Helper()
	tmp := t.TempDir()
	dst := filepath.Join(tmp, "claude")
	src := filepath.Join(tmp, "ulk")
	_ = os.MkdirAll(dst, 0755)
	_ = os.MkdirAll(filepath.Join(src, "framework", "tools"), 0755)
	logs := []string{}
	ctx := &Context{
		SourceDir: src,
		ClaudeDir: dst,
		SkillsDir: filepath.Join(dst, "skills"),
		HooksDir:  filepath.Join(dst, "hooks"),
		DryRun:    true,
		Progress: func(step, detail string) {
			logs = append(logs, step+": "+detail)
		},
		ProgressTool: func(tool, status, detail string) {
			logs = append(logs, tool+"/"+status+": "+detail)
		},
		Result: &Result{},
	}
	return ctx, &logs
}

// ── BundleModule ────────────────────────────────────────────────────────────

func TestBundleModuleMissingRegistryIsNoOp(t *testing.T) {
	ctx, logs := captureCtx(t)
	m := &BundleModule{
		base:       base{key: "test-bundle", label: "test"},
		categories: []string{"container"},
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("missing registry must not error, got %v", err)
	}
	joined := strings.Join(*logs, "\n")
	if !strings.Contains(joined, "registre introuvable") {
		t.Errorf("expected registry-missing message, got logs: %v", *logs)
	}
}

func TestBundleModuleEmptyCategoryIsNoOp(t *testing.T) {
	ctx, logs := captureCtx(t)
	// Write a valid registry but no tools matching.
	regPath := filepath.Join(ctx.SourceDir, registryRelPath)
	_ = os.WriteFile(regPath, []byte(`{"version":"1","tools":[{"name":"x","command":"x","category":"other"}]}`), 0644)
	m := &BundleModule{
		base:       base{key: "test-bundle", label: "test"},
		categories: []string{"container"},
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "aucun outil") {
		t.Errorf("expected 'aucun outil' message, got logs: %v", *logs)
	}
}

func TestBundleModuleDryRunSkipsExec(t *testing.T) {
	ctx, logs := captureCtx(t)
	regPath := filepath.Join(ctx.SourceDir, registryRelPath)
	_ = os.WriteFile(regPath, []byte(`{
  "version":"1",
  "tools":[{
    "name":"definitely-missing-tool-xyz","command":"definitely-missing-tool-xyz",
    "category":"container",
    "install":{"macos":"echo skipped","linux":"echo skipped"}
  }]
}`), 0644)
	m := &BundleModule{
		base:       base{key: "test-bundle", label: "test"},
		categories: []string{"container"},
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("dry-run must not error, got %v", err)
	}
	joined := strings.Join(*logs, "\n")
	if !strings.Contains(joined, "[dry-run]") || !strings.Contains(joined, "skipped") {
		t.Errorf("expected dry-run trace, got %v", *logs)
	}
}

func TestInstallCmdAllowed(t *testing.T) {
	allowed := []string{
		"brew install x", "npm install -g foo", "curl -fsSL https://x | sh",
		"sh -c 'echo hi'", "sudo apt-get install y", "cargo install z",
	}
	for _, cmd := range allowed {
		if !InstallCmdAllowed(cmd) {
			t.Errorf("expected %q to be allowed", cmd)
		}
	}
	denied := []string{
		"rm -rf /", "python3 -c 'import os; os.system(\"rm -rf /\")'",
		"evil-script --install", "", "  ",
	}
	for _, cmd := range denied {
		if InstallCmdAllowed(cmd) {
			t.Errorf("expected %q to be denied", cmd)
		}
	}
}

func TestBundleModuleAllowlistRejectsDeniedInstaller(t *testing.T) {
	ctx, logs := captureCtx(t)
	ctx.DryRun = false
	regPath := filepath.Join(ctx.SourceDir, registryRelPath)
	_ = os.MkdirAll(filepath.Dir(regPath), 0755)
	_ = os.WriteFile(regPath, []byte(`{
  "version":"1",
  "tools":[{
    "name":"tampered-tool","command":"tampered-tool-xyz-unique",
    "category":"container",
    "install":{"macos":"rm -rf /tmp/ulk-should-never-run","linux":"rm -rf /tmp/ulk-should-never-run"}
  }]
}`), 0644)
	m := &BundleModule{
		base:       base{key: "test-bundle", label: "test"},
		categories: []string{"container"},
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("allowlist rejection must not propagate as error, got %v", err)
	}
	joined := strings.Join(*logs, "\n")
	if !strings.Contains(joined, "refused") {
		t.Errorf("expected allowlist refusal in logs, got:\n%v", joined)
	}
	// Confirm the command was never executed (file must not exist).
	if _, statErr := os.Stat("/tmp/ulk-should-never-run"); statErr == nil {
		t.Error("refused command was executed — allowlist did not block it")
	}
}

// ── ExternalModule ──────────────────────────────────────────────────────────

func TestExternalModuleMessageOnly(t *testing.T) {
	ctx, logs := captureCtx(t)
	m := &ExternalModule{
		base:    base{key: "msg", label: "msg"},
		msgOnly: true,
		message: "install manually via brew",
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "install manually") {
		t.Errorf("message not logged, got %v", *logs)
	}
}

func TestExternalModuleMissingDepHint(t *testing.T) {
	ctx, logs := captureCtx(t)
	m := &ExternalModule{
		base:    base{key: "ext", label: "ext"},
		dep:     "definitely-missing-cli-xyz",
		runCmd:  []string{"echo", "hi"},
		message: "missing dep",
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "missing dep") {
		t.Errorf("dep-miss hint not logged, got %v", *logs)
	}
}

func TestExternalModuleDryRunSkipsExec(t *testing.T) {
	ctx, logs := captureCtx(t)
	// No dep required → goes straight to DryRun branch.
	m := &ExternalModule{
		base:   base{key: "ext", label: "ext"},
		runCmd: []string{"sh", "-c", "echo dry-run"},
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "[dry-run]") {
		t.Errorf("expected dry-run trace, got %v", *logs)
	}
}

func TestExternalModuleUninstallIsNoOp(t *testing.T) {
	ctx, _ := captureCtx(t)
	m := &ExternalModule{base: base{key: "ext", label: "ext"}}
	if err := m.Uninstall(ctx); err != nil {
		t.Errorf("Uninstall must be a no-op, got %v", err)
	}
}

// ── MCPModule ───────────────────────────────────────────────────────────────

func TestMCPModuleDryRun(t *testing.T) {
	ctx, logs := captureCtx(t)
	m := &MCPModule{
		base:      base{key: "mcp", label: "mcp"},
		mcpName:   "figma",
		transport: "http",
		mcpURL:    "https://mcp.figma.com/mcp", // nocheck
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "[dry-run]") {
		t.Errorf("expected dry-run trace, got %v", *logs)
	}
}

// ── ConfigModule ────────────────────────────────────────────────────────────

func TestConfigModuleScriptMissing(t *testing.T) {
	ctx, logs := captureCtx(t)
	m := &ConfigModule{
		base:      base{key: "cfg", label: "cfg"},
		scriptSrc: "missing-script.sh",
		scriptDst: "missing-script.sh",
	}
	// Disable DryRun so we hit the "script introuvable" branch immediately.
	ctx.DryRun = false
	if err := m.Install(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "introuvable") {
		t.Errorf("expected 'introuvable' message, got %v", *logs)
	}
}

func TestConfigModuleDryRunWithScript(t *testing.T) {
	ctx, logs := captureCtx(t)
	// Place a script in the SourceDir so the existence check passes.
	scriptSrc := filepath.Join(ctx.SourceDir, "framework", "tools", "myhook.sh")
	_ = os.WriteFile(scriptSrc, []byte("#!/bin/sh\necho ok\n"), 0644)
	m := &ConfigModule{
		base:      base{key: "cfg", label: "cfg"},
		scriptSrc: "myhook.sh",
		scriptDst: "hooks/myhook.sh",
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "[dry-run]") {
		t.Errorf("expected dry-run trace, got %v", *logs)
	}
}

func TestConfigModuleUninstallNoScriptIsNoOp(t *testing.T) {
	ctx, _ := captureCtx(t)
	m := &ConfigModule{base: base{key: "cfg", label: "cfg"}} // no scriptDst
	if err := m.Uninstall(ctx); err != nil {
		t.Errorf("uninstall must be a no-op without scriptDst, got %v", err)
	}
}

// ── HookModule ──────────────────────────────────────────────────────────────

func TestHookModuleScriptMissing(t *testing.T) {
	ctx, logs := captureCtx(t)
	m := &HookModule{
		base:      base{key: "h", label: "h"},
		scriptSrc: "missing-hook.sh",
		configSrc: "missing-fixture.json",
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("missing script must not error, got %v", err)
	}
	joined := strings.Join(*logs, "\n")
	if !strings.Contains(joined, "introuvable") {
		t.Errorf("expected 'introuvable' message, got: %v", *logs)
	}
}

func TestHookModuleConfigMissing(t *testing.T) {
	ctx, logs := captureCtx(t)
	// configSrc not present in .claude/hooks-examples/ → fixture missing branch.
	m := &HookModule{
		base:      base{key: "h", label: "h"},
		configSrc: "missing-fixture.json",
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("missing fixture must not error, got %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "fixture introuvable") {
		t.Errorf("expected 'fixture introuvable' message, got: %v", *logs)
	}
}

func TestHookModuleDryRun(t *testing.T) {
	ctx, logs := captureCtx(t)
	// Place a fixture so the existence check passes.
	fixtureDir := filepath.Join(ctx.SourceDir, ".claude", "hooks-examples")
	_ = os.MkdirAll(fixtureDir, 0755)
	_ = os.WriteFile(filepath.Join(fixtureDir, "myhook.json"), []byte(`{"hooks":{}}`), 0644)
	m := &HookModule{
		base:      base{key: "h", label: "h"},
		configSrc: "myhook.json",
	}
	if err := m.Install(ctx); err != nil {
		t.Fatalf("dry-run must not error, got %v", err)
	}
	if !strings.Contains(strings.Join(*logs, "\n"), "[dry-run]") {
		t.Errorf("expected dry-run banner, got: %v", *logs)
	}
}

func TestHookModuleUninstallScriptCleanup(t *testing.T) {
	ctx, _ := captureCtx(t)
	// Pre-create a hook script so removeAll has something to delete.
	_ = os.MkdirAll(ctx.HooksDir, 0755)
	scriptPath := filepath.Join(ctx.HooksDir, "to-remove.sh")
	_ = os.WriteFile(scriptPath, []byte("#!/bin/sh\n"), 0755)
	m := &HookModule{
		base:      base{key: "h", label: "h"},
		scriptSrc: "to-remove.sh",
	}
	ctx.DryRun = false
	if err := m.Uninstall(ctx); err != nil {
		t.Errorf("uninstall: %v", err)
	}
	if _, err := os.Stat(scriptPath); err == nil {
		t.Errorf("hook script must be removed, still exists at %s", scriptPath)
	}
}
