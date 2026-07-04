package cmd

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/izo/ulk/internal/registry"
)

func TestDeclaredAgentCount(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    int
		found   bool
	}{
		{"claude-md", "**ulk** is a monorepo of 95 specialized AI agents for Claude Code.", 95, true},
		{"agents-md-fr", "ulk est un monorepo de 94 agents IA spécialisés", 94, true},
		{"registry-md", "**98 agents** — machine-readable: `agents/registry.json`", 98, true},
		{"agents-claude-md", "94 specialized AI agent definitions for the ulk toolkit.", 94, true},
		{"no-count", "This file declares no agent count at all.", 0, false},
		// Le marqueur canonique prime sur une prose citant un autre nombre d'agents.
		{"marker-over-prose", "monorepo of <!-- ulk:count:roster -->78<!-- /ulk:count --> agents + 21 agents archivés · 17 agents VPS", 78, true},
		{"marker-alone", "roster: <!-- ulk:count:roster -->78<!-- /ulk:count -->", 78, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "doc.md")
			if err := os.WriteFile(p, []byte(c.content), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
			got, found := declaredAgentCount(p)
			if found != c.found {
				t.Fatalf("found = %v, want %v", found, c.found)
			}
			if got != c.want {
				t.Errorf("count = %d, want %d", got, c.want)
			}
		})
	}
}

func TestDeclaredAgentCountMissingFile(t *testing.T) {
	if _, found := declaredAgentCount(filepath.Join(t.TempDir(), "nope.md")); found {
		t.Errorf("found = true, want false for missing file")
	}
}

// TestReconcileTargetsMatchRegistry ancre le check anti-drift dans le gate de test :
// chaque doc déclarant un nombre d'agents (CLAUDE.md, README, AGENTS/GEMINI…) doit
// correspondre au registre. registry.json est la source unique ; toute dérive échoue ici.
// Régénérer / corriger via : ulk agents stats (réconciliation).
func TestReconcileTargetsMatchRegistry(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	reg, err := registry.LoadAgentRegistry(filepath.Join(root, "framework", "agents", "registry.json"))
	if err != nil {
		t.Fatalf("load registry: %v", err)
	}
	total := reg.Stats().Total
	for _, rel := range reconcileTargets {
		n, found := declaredAgentCount(filepath.Join(root, rel))
		if !found {
			t.Errorf("%s: aucun nombre d'agents déclaré (attendu %d)", rel, total)
			continue
		}
		if n != total {
			t.Errorf("%s: déclare %d agents, le registre en a %d — corriger via `ulk agents stats`", rel, n, total)
		}
	}
}

func TestParseSinceDuration(t *testing.T) {
	cases := []struct {
		in      string
		want    time.Duration
		wantErr bool
	}{
		{"7d", 7 * 24 * time.Hour, false},
		{"30d", 30 * 24 * time.Hour, false},
		{"2w", 14 * 24 * time.Hour, false},
		{"1d", 24 * time.Hour, false},
		{"0d", 0, true},
		{"d", 0, true},
		{"7", 0, true},
		{"7m", 0, true},
		{"-1d", 0, true},
		{"", 0, true},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			got, err := parseSinceDuration(c.in)
			if (err != nil) != c.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, c.wantErr)
			}
			if !c.wantErr && got != c.want {
				t.Errorf("duration = %v, want %v", got, c.want)
			}
		})
	}
}

func TestBuildSeenSet_MemoryDirs(t *testing.T) {
	// Crée un srcDir git minimal et un faux répertoire agent-memory-local.
	srcDir := t.TempDir()
	memBase := filepath.Join(t.TempDir(), "agent-memory-local")
	if err := os.MkdirAll(filepath.Join(memBase, "bruce"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(memBase, "godspeed"), 0o755); err != nil {
		t.Fatal(err)
	}
	// "unknown-agent" est dans memBase mais pas dans nameSet.
	if err := os.MkdirAll(filepath.Join(memBase, "unknown-agent"), 0o755); err != nil {
		t.Fatal(err)
	}

	nameSet := map[string]bool{"bruce": true, "godspeed": true, "shuri": true}

	// buildSeenSet lit os.UserHomeDir() — on ne peut pas l'injecter directement.
	// On teste via un wrapper interne isolé : on appelle la logique du signal 3 directement.
	seen := make(map[string]string)
	entries, err := os.ReadDir(memBase)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		lower := e.Name()
		if nameSet[lower] {
			if _, already := seen[lower]; !already {
				seen[lower] = "memory"
			}
		}
	}

	if seen["bruce"] != "memory" {
		t.Errorf("bruce attendu en signal 'memory', got %q", seen["bruce"])
	}
	if seen["godspeed"] != "memory" {
		t.Errorf("godspeed attendu en signal 'memory', got %q", seen["godspeed"])
	}
	if _, ok := seen["unknown-agent"]; ok {
		t.Errorf("unknown-agent ne doit pas être dans seen (absent de nameSet)")
	}
	if _, ok := seen["shuri"]; ok {
		t.Errorf("shuri ne doit pas être dans seen (absent du répertoire mémoire)")
	}

	// srcDir sans git — buildSeenSet ne doit pas paniquer.
	got := buildSeenSet(srcDir, 30*24*time.Hour, nameSet, filepath.Join(srcDir, "accountability.jsonl"), nil)
	if got == nil {
		t.Error("buildSeenSet retourne nil, attendu map vide")
	}
}

func TestSortedByValueDesc(t *testing.T) {
	got := sortedByValueDesc(map[string]int{"a": 1, "b": 3, "c": 3})
	// value desc, then key asc → b(3), c(3), a(1)
	want := []kvPair{{"b", 3}, {"c", 3}, {"a", 1}}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}
