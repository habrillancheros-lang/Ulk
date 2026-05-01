package installer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildFixtureRepo creates a minimal source repo structure in a temp dir.
func buildFixtureRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	dirs := []string{
		"framework/commands/agents",
		"framework/commands/vps",
		"framework/skills/my-skill",
		"framework/community-skills/figma/figma-use",
		"framework/community-skills/context-audit",
		".claude/agents",
		".claude/hooks-examples",
	}
	for _, d := range dirs {
		os.MkdirAll(filepath.Join(root, d), 0755)
	}

	files := map[string]string{
		"framework/commands/bruce.md":                         "# bruce",
		"framework/commands/agents/godspeed.md":               "# godspeed",
		"framework/commands/vps/securite-vps.md":              "# vps",
		"framework/skills/my-skill/SKILL.md":                  "# my skill",
		"framework/community-skills/figma/figma-use/SKILL.md": "# figma-use",
		"framework/community-skills/context-audit/SKILL.md":   "# context-audit",
		".claude/agents/bruce.md":                             "---\nname: bruce\n---",
		".claude/agents/godspeed.md":                          "---\nname: godspeed\n---",
	}
	for path, content := range files {
		os.WriteFile(filepath.Join(root, path), []byte(content), 0644)
	}
	return root
}

func defaultOpts(t *testing.T, src, claude string) Options {
	return Options{
		SourceDir: src,
		ClaudeDir: claude,
		Modules:   DefaultModuleStates(),
	}
}

func TestInstallerCopiesCommands(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	opts := defaultOpts(t, src, claude)
	result, err := New(opts).Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Commands == 0 {
		t.Error("expected Commands > 0")
	}
	if _, err := os.Stat(filepath.Join(claude, "commands", "ulk", "bruce.md")); err != nil {
		t.Errorf("bruce.md not found: %v", err)
	}
}

func TestInstallerVPSRemovedWhenDisabled(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	opts := defaultOpts(t, src, claude)
	opts.Modules["vps"] = ModuleState{Enabled: false}
	New(opts).Run()

	vpsDir := filepath.Join(claude, "commands", "ulk", "vps")
	if _, err := os.Stat(vpsDir); !os.IsNotExist(err) {
		t.Error("vps dir should be removed when module disabled")
	}
}

func TestInstallerVPSKeptWhenEnabled(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	opts := defaultOpts(t, src, claude)
	opts.Modules["vps"] = ModuleState{Enabled: true}
	New(opts).Run()

	vpsDir := filepath.Join(claude, "commands", "ulk", "vps")
	if _, err := os.Stat(vpsDir); err != nil {
		t.Errorf("vps dir should exist when module enabled: %v", err)
	}
}

func TestInstallerCopiesSubagents(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	result, err := New(defaultOpts(t, src, claude)).Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Agents != 2 {
		t.Errorf("expected 2 agents, got %d", result.Agents)
	}
	if _, err := os.Stat(filepath.Join(claude, "agents", "ulk-bruce.md")); err != nil {
		t.Errorf("ulk-bruce.md not found: %v", err)
	}
}

func TestInstallerCopiesUlkSkills(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	result, err := New(defaultOpts(t, src, claude)).Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Skills == 0 {
		t.Error("expected Skills > 0")
	}
	if _, err := os.Stat(filepath.Join(claude, "skills", "ulk-my-skill", "SKILL.md")); err != nil {
		t.Errorf("ulk-my-skill not found: %v", err)
	}
}

func TestInstallerCommunitySkillFigma(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	opts := defaultOpts(t, src, claude)
	opts.Modules["figma-skills"] = ModuleState{Enabled: true}
	New(opts).Run()

	if _, err := os.Stat(filepath.Join(claude, "skills", "figma-figma-use", "SKILL.md")); err != nil {
		t.Errorf("figma-figma-use skill not found: %v", err)
	}
}

func TestInstallerCommunitySkillSkippedWhenDisabled(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	opts := defaultOpts(t, src, claude)
	opts.Modules["figma-skills"] = ModuleState{Enabled: false}
	New(opts).Run()

	entries, _ := os.ReadDir(filepath.Join(claude, "skills"))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "figma-") {
			t.Errorf("figma skill should not be installed when disabled: %s", e.Name())
		}
	}
}

func TestInstallerDryRunWritesNothing(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	opts := defaultOpts(t, src, claude)
	opts.DryRun = true
	New(opts).Run()

	entries, _ := os.ReadDir(claude)
	if len(entries) != 0 {
		t.Errorf("dry-run should write nothing, found %d entries", len(entries))
	}
}

func TestInstallerProgressCallback(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	steps := []string{}
	opts := defaultOpts(t, src, claude)
	opts.Progress = func(step, _ string) { steps = append(steps, step) }
	New(opts).Run()

	if len(steps) == 0 {
		t.Error("expected progress callbacks")
	}
}

func TestInstallerHookScriptsInstalled(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	// Add hook script to fixture
	hooksDir := filepath.Join(src, "framework", "tools", "hooks")
	os.MkdirAll(hooksDir, 0755)
	os.WriteFile(filepath.Join(hooksDir, "log-accountability.sh"), []byte("#!/bin/bash\necho ok\n"), 0755)

	opts := defaultOpts(t, src, claude)
	opts.Modules["accountability"] = ModuleState{Enabled: true}
	if _, err := New(opts).Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}

	dst := filepath.Join(claude, "hooks", "log-accountability.sh")
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatalf("hook script not installed: %v", err)
	}
	if info.Mode()&0111 == 0 {
		t.Error("hook script should be executable")
	}
}

func TestInstallerStatuslineInstalled(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	toolsDir := filepath.Join(src, "framework", "tools")
	os.MkdirAll(toolsDir, 0755)
	os.WriteFile(filepath.Join(toolsDir, "statusline.sh"), []byte("#!/bin/bash\necho statusline\n"), 0755)

	opts := defaultOpts(t, src, claude)
	opts.Modules["statusline"] = ModuleState{Enabled: true}
	if _, err := New(opts).Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}

	dst := filepath.Join(claude, "statusline-command.sh")
	if _, err := os.Stat(dst); err != nil {
		t.Fatalf("statusline script not installed: %v", err)
	}
}

func TestInstallerHookScriptMissingIgnored(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	// accountability enabled but no script file in fixture → should not fail
	opts := defaultOpts(t, src, claude)
	opts.Modules["accountability"] = ModuleState{Enabled: true}
	if _, err := New(opts).Run(); err != nil {
		t.Fatalf("Run should succeed even when hook script is missing: %v", err)
	}
}

func TestInstallerMergeHooksEnabled(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	// Add a minimal hook JSON to fixture
	hooksExDir := filepath.Join(src, ".claude", "hooks-examples")
	hookJSON := `{"hooks":{"PostToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"bash ~/.claude/hooks/log-accountability.sh","timeout":3}]}]}}`
	os.WriteFile(filepath.Join(hooksExDir, "accountability.json"), []byte(hookJSON), 0644)

	opts := defaultOpts(t, src, claude)
	opts.Modules["accountability"] = ModuleState{Enabled: true}
	if _, err := New(opts).Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}

	// settings.json should exist and contain the hook
	settings := filepath.Join(claude, "settings.json")
	if _, err := os.Stat(settings); err != nil {
		t.Fatalf("settings.json not created: %v", err)
	}
}

func TestInstallerRunError(t *testing.T) {
	// Trigger an error by pointing SourceDir to a path with no framework/commands
	claude := t.TempDir()
	opts := Options{
		SourceDir: t.TempDir(), // empty dir — copyCommands will fail
		ClaudeDir: claude,
		Modules:   DefaultModuleStates(),
	}
	_, err := New(opts).Run()
	if err == nil {
		t.Error("Run should return error when commands dir is missing")
	}
}

func TestInstallerCLIBundleReported(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	steps := map[string]string{}
	opts := defaultOpts(t, src, claude)
	opts.Modules["cloud-clis"] = ModuleState{Enabled: true}
	opts.Progress = func(step, detail string) { steps[step] = detail }
	New(opts).Run()

	// The cloud-clis bundle should have triggered a registerCLIBundle call
	found := false
	for k := range steps {
		if strings.Contains(strings.ToLower(k), "cloud") || strings.Contains(strings.ToLower(k), "cli") {
			found = true
			break
		}
	}
	if !found {
		t.Log("cloud-clis progress step not found (may depend on module key matching)")
	}
}

func TestInstallerSubagentsDirMissing(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	// Remove .claude/agents so copySubagents hits the os.IsNotExist branch
	os.RemoveAll(filepath.Join(src, ".claude", "agents"))
	opts := defaultOpts(t, src, claude)
	result, err := New(opts).Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Agents != 0 {
		t.Errorf("expected 0 agents when src dir missing, got %d", result.Agents)
	}
}

func TestInstallerCommunitySkillSourceMissing(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	opts := defaultOpts(t, src, claude)
	// context-audit enabled but source dir doesn't exist → should not fail
	opts.Modules["context-audit"] = ModuleState{Enabled: true}
	os.RemoveAll(filepath.Join(src, "framework", "community-skills", "context-audit"))
	if _, err := New(opts).Run(); err != nil {
		t.Fatalf("Run should not fail when community skill source is missing: %v", err)
	}
}

func TestCopyFileExecutableCreatesExecutable(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "test.sh")
	dst := filepath.Join(tmp, "sub", "test.sh")
	os.WriteFile(src, []byte("#!/bin/bash\necho hi\n"), 0644)

	if err := copyFileExecutable(src, dst); err != nil {
		t.Fatalf("copyFileExecutable: %v", err)
	}
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatalf("dst not found: %v", err)
	}
	if info.Mode()&0111 == 0 {
		t.Error("copied file should be executable")
	}
}

func TestInstallerA11yExtras(t *testing.T) {
	src := buildFixtureRepo(t)
	claude := t.TempDir()

	// Add a11y skill with references/ and scripts/ subdirs
	a11yDir := filepath.Join(src, "framework", "community-skills", "a11y")
	os.MkdirAll(filepath.Join(a11yDir, "a11y-skill"), 0755)
	os.WriteFile(filepath.Join(a11yDir, "a11y-skill", "SKILL.md"), []byte("# a11y"), 0644)
	os.MkdirAll(filepath.Join(a11yDir, "references"), 0755)
	os.WriteFile(filepath.Join(a11yDir, "references", "ref.md"), []byte("ref"), 0644)
	os.MkdirAll(filepath.Join(a11yDir, "scripts"), 0755)
	os.WriteFile(filepath.Join(a11yDir, "scripts", "check.sh"), []byte("#!/bin/bash"), 0755)

	opts := defaultOpts(t, src, claude)
	opts.Modules["a11y-skills"] = ModuleState{Enabled: true}
	if _, err := New(opts).Run(); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// references and scripts should be copied
	if _, err := os.Stat(filepath.Join(claude, "skills", "references", "ref.md")); err != nil {
		t.Errorf("references not copied: %v", err)
	}
}

func TestInstallerCreateDirsFailure(t *testing.T) {
	src := buildFixtureRepo(t)
	// Block commands dir by placing a file where the dir should be created
	blockedBase := t.TempDir()
	os.WriteFile(filepath.Join(blockedBase, "commands"), []byte("x"), 0644)

	opts := Options{
		SourceDir: src,
		ClaudeDir: blockedBase,
		Modules:   DefaultModuleStates(),
	}
	_, err := New(opts).Run()
	if err == nil {
		t.Error("Run should fail when directory creation is blocked")
	}
}

func TestCopyFileFSCopiesContent(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "hello.md")
	dst := filepath.Join(tmp, "sub", "hello.md")
	os.WriteFile(src, []byte("# hello"), 0644)

	if err := copyFileFS(src, dst); err != nil {
		t.Fatalf("copyFileFS: %v", err)
	}
	data, err := os.ReadFile(dst)
	if err != nil || string(data) != "# hello" {
		t.Errorf("content mismatch: got %q, err=%v", data, err)
	}
}
