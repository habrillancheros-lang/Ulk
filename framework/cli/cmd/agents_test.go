package cmd

import (
	"os"
	"path/filepath"
	"testing"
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
