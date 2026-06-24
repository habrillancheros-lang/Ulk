package installer

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// buildCleanFixture creates a minimal installed state in a temp dir that includes
// one orphaned command, one orphaned agent, and one orphaned skill.
func buildCleanFixture(t *testing.T) (sourceDir, claudeDir string) {
	t.Helper()
	sourceDir = t.TempDir()
	claudeDir = t.TempDir()

	// --- Source (what should exist) ---
	mkdirs(t, sourceDir,
		"framework/commands/agents",
		"framework/community-skills/figma/figma-use",
		"framework/community-skills/context-audit",
		".claude/agents",
	)
	writeFiles(t, sourceDir, map[string]string{
		"framework/commands/agents/godspeed.md":               "# godspeed",
		"framework/community-skills/figma/figma-use/SKILL.md": "# figma-use",
		"framework/community-skills/context-audit/SKILL.md":   "# context-audit",
		".claude/agents/bruce.md":                             "---\nname: bruce\n---",
	})

	// --- Installed state (includes orphans) ---
	// fsSkillDir prefixes the subdir name: "figma-" + "figma-use" → "figma-figma-use"
	mkdirs(t, claudeDir,
		"commands/ulk/agents",
		"agents",
		"skills/figma-figma-use",
		"skills/figma-old-skill", // orphan skill (no matching source)
		"skills/context-audit",
	)
	writeFiles(t, claudeDir, map[string]string{
		"commands/ulk/agents/godspeed.md":  "# godspeed",
		"commands/ulk/agents/old-agent.md": "# removed agent", // orphan command
		"agents/ulk-bruce.md":              "---\nname: bruce\n---",
		"agents/ulk-removed.md":            "---\nname: removed\n---", // orphan agent
		"skills/figma-figma-use/SKILL.md":  "# figma-use",
		"skills/figma-old-skill/SKILL.md":  "# orphan",
		"skills/context-audit/SKILL.md":    "# context-audit",
	})

	return sourceDir, claudeDir
}

func TestFindOrphans(t *testing.T) {
	src, claude := buildCleanFixture(t)
	report, err := FindOrphans(src, claude)
	if err != nil {
		t.Fatalf("FindOrphans: %v", err)
	}

	if len(report.Commands) != 1 || report.Commands[0] != filepath.Join("agents", "old-agent.md") {
		t.Errorf("Commands orphans = %v, want [agents/old-agent.md]", report.Commands)
	}
	if len(report.Agents) != 1 || report.Agents[0] != "ulk-removed.md" {
		t.Errorf("Agent orphans = %v, want [ulk-removed.md]", report.Agents)
	}
	if len(report.Skills) != 1 || report.Skills[0] != "figma-old-skill" {
		t.Errorf("Skill orphans = %v, want [figma-old-skill]\n(hint: fsSkillDir prefixes: figma- + figma-use → figma-figma-use)", report.Skills)
	}
}

func TestRemoveOrphans(t *testing.T) {
	src, claude := buildCleanFixture(t)
	report, err := FindOrphans(src, claude)
	if err != nil {
		t.Fatalf("FindOrphans: %v", err)
	}
	if report.Total() == 0 {
		t.Fatal("expected orphans, got none")
	}

	if err := RemoveOrphans(claude, report, false); err != nil {
		t.Fatalf("RemoveOrphans: %v", err)
	}

	// Orphans should be gone
	assertAbsent(t, claude, "commands/ulk/agents/old-agent.md")
	assertAbsent(t, claude, "agents/ulk-removed.md")
	assertAbsent(t, claude, "skills/figma-old-skill")

	// Non-orphans should remain
	assertPresent(t, claude, "commands/ulk/agents/godspeed.md")
	assertPresent(t, claude, "agents/ulk-bruce.md")
	assertPresent(t, claude, "skills/figma-figma-use/SKILL.md")
}

func TestRemoveOrphansDryRun(t *testing.T) {
	src, claude := buildCleanFixture(t)
	report, err := FindOrphans(src, claude)
	if err != nil {
		t.Fatalf("FindOrphans: %v", err)
	}

	if err := RemoveOrphans(claude, report, true); err != nil { // dry-run
		t.Fatalf("RemoveOrphans dry-run: %v", err)
	}

	// Nothing should have been removed (dry-run)
	assertPresent(t, claude, "commands/ulk/agents/old-agent.md")
	assertPresent(t, claude, "agents/ulk-removed.md")
	assertPresent(t, claude, "skills/figma-old-skill/SKILL.md")
}

func TestFindOrphansClean(t *testing.T) {
	src, claude := buildCleanFixture(t)

	// Remove the orphan manually so the installation is clean
	if err := RemoveOrphans(claude, &OrphanReport{
		Commands: []string{filepath.Join("agents", "old-agent.md")},
		Agents:   []string{"ulk-removed.md"},
		Skills:   []string{"figma-old-skill"},
	}, false); err != nil {
		t.Fatalf("RemoveOrphans: %v", err)
	}

	report, err := FindOrphans(src, claude)
	if err != nil {
		t.Fatalf("FindOrphans: %v", err)
	}
	if report.Total() != 0 {
		t.Errorf("expected 0 orphans after cleanup, got %d: %+v", report.Total(), report)
	}
}

// TestRemoveOrphansReportsRemovalError verifies a failed deletion surfaces as an
// error instead of being swallowed (W3). Simulated by making the parent dir
// read-only so removing the child file is denied.
func TestRemoveOrphansReportsRemovalError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permission semantics differ on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("permission-denied removal is not reproducible as root")
	}
	claude := t.TempDir()
	agentsDir := filepath.Join(claude, "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentsDir, "ulk-ghost.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(agentsDir, 0o500); err != nil { // read+exec, no write → child removal denied
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(agentsDir, 0o755) }) // restore so TempDir cleanup succeeds

	if err := RemoveOrphans(claude, &OrphanReport{Agents: []string{"ulk-ghost.md"}}, false); err == nil {
		t.Fatal("expected an error when removal is denied, got nil")
	}
}

// --- helpers ---

func mkdirs(t *testing.T, root string, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0755); err != nil {
			t.Fatal(err)
		}
	}
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for path, content := range files {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func assertPresent(t *testing.T, root, rel string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(root, rel)); os.IsNotExist(err) {
		t.Errorf("expected %s to exist, but it does not", rel)
	}
}

func assertAbsent(t *testing.T, root, rel string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(root, rel)); err == nil {
		t.Errorf("expected %s to be removed, but it still exists", rel)
	}
}
