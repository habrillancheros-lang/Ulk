package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func buildFixtureSource(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"framework/commands/bruce.md":                         "# bruce",
		"framework/commands/agents/godspeed.md":               "# godspeed",
		"framework/skills/my-skill/SKILL.md":                  "# my-skill",
		"framework/community-skills/figma/figma-use/SKILL.md": "# figma-use",
		".claude/agents/ulk-bruce.md":                         "# memory bruce",
	}
	for path, content := range files {
		full := filepath.Join(root, path)
		os.MkdirAll(filepath.Dir(full), 0755)
		os.WriteFile(full, []byte(content), 0644)
	}
	return root
}

func TestComputeChecksums(t *testing.T) {
	src := buildFixtureSource(t)
	modules := map[string]bool{"figma-skills": true}

	checksums, err := ComputeChecksums(src, modules)
	if err != nil {
		t.Fatalf("ComputeChecksums: %v", err)
	}
	if _, ok := checksums["commands"]; !ok {
		t.Error("commands bucket missing")
	}
	if _, ok := checksums["agents"]; !ok {
		t.Error("agents bucket missing")
	}
	if _, ok := checksums["skills/figma"]; !ok {
		t.Error("skills/figma bucket missing (module enabled)")
	}
	// swift not enabled
	if _, ok := checksums["skills/swift"]; ok {
		t.Error("skills/swift should not be present (module disabled)")
	}
}

func TestComputeChecksumsDeterministic(t *testing.T) {
	src := buildFixtureSource(t)
	modules := map[string]bool{"figma-skills": true}

	a, _ := ComputeChecksums(src, modules)
	b, _ := ComputeChecksums(src, modules)
	for key := range a {
		if a[key] != b[key] {
			t.Errorf("non-deterministic hash for %q", key)
		}
	}
}

func TestComputeChecksumsChangesOnModification(t *testing.T) {
	src := buildFixtureSource(t)
	modules := map[string]bool{}

	before, _ := ComputeChecksums(src, modules)
	// Modify a file
	os.WriteFile(filepath.Join(src, "framework/commands/bruce.md"), []byte("# bruce v2"), 0644)
	after, _ := ComputeChecksums(src, modules)

	if before["commands"] == after["commands"] {
		t.Error("commands checksum should change after file modification")
	}
}

func TestDiffEmpty(t *testing.T) {
	stored := map[string]string{"commands": "sha256:aaa", "agents": "sha256:bbb"}
	fresh := map[string]string{"commands": "sha256:aaa", "agents": "sha256:bbb"}
	if changed := Diff(stored, fresh); len(changed) != 0 {
		t.Errorf("expected no changes, got %v", changed)
	}
}

func TestDiffDetectsChanges(t *testing.T) {
	stored := map[string]string{"commands": "sha256:aaa", "agents": "sha256:bbb"}
	fresh := map[string]string{"commands": "sha256:ccc", "agents": "sha256:bbb"}
	changed := Diff(stored, fresh)
	if len(changed) != 1 || changed[0] != "commands" {
		t.Errorf("expected [commands], got %v", changed)
	}
}

func TestDiffDetectsNewBucket(t *testing.T) {
	stored := map[string]string{"commands": "sha256:aaa"}
	fresh := map[string]string{"commands": "sha256:aaa", "skills/figma": "sha256:ddd"}
	changed := Diff(stored, fresh)
	if len(changed) != 1 || changed[0] != "skills/figma" {
		t.Errorf("expected [skills/figma] for new bucket, got %v", changed)
	}
}

func TestDiffResultIsSorted(t *testing.T) {
	stored := map[string]string{}
	fresh := map[string]string{
		"skills/swift":   "sha256:111",
		"commands":       "sha256:222",
		"skills/figma":   "sha256:333",
	}
	changed := Diff(stored, fresh)
	if len(changed) < 2 {
		t.Fatal("expected multiple changes")
	}
	for i := 1; i < len(changed); i++ {
		if changed[i] < changed[i-1] {
			t.Errorf("Diff result not sorted: %v", changed)
		}
	}
}
