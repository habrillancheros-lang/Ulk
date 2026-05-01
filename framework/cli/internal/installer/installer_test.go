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
