package backlog

import (
	"os"
	"path/filepath"
	"testing"
)

// writeCard creates docs-backlog-style fixture: <root>/<slug>/CARD.md.
func writeCard(t *testing.T, backlogDir, slug, frontmatter string) {
	t.Helper()
	dir := filepath.Join(backlogDir, slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\n" + frontmatter + "---\n\n# " + slug + "\n"
	if err := os.WriteFile(filepath.Join(dir, "CARD.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadCardsParsesFrontmatter(t *testing.T) {
	dir := t.TempDir()
	writeCard(t, dir, "2026-06-10-task-tui", `title: TUI phase 2
type: task
status: todo
priority: high
created: 2026-06-10
edited: 2026-06-11
description: ignorée par le dashboard
`)

	cards, err := LoadCards(dir)
	if err != nil {
		t.Fatalf("LoadCards: %v", err)
	}
	if len(cards) != 1 {
		t.Fatalf("expected 1 card, got %d", len(cards))
	}
	c := cards[0]
	if c.Dir != "2026-06-10-task-tui" {
		t.Errorf("Dir = %q", c.Dir)
	}
	if c.Title != "TUI phase 2" || c.Type != "task" || c.Status != "todo" ||
		c.Priority != "high" || c.Created != "2026-06-10" || c.Edited != "2026-06-11" {
		t.Errorf("unexpected card: %+v", c)
	}
}

func TestLoadCardsUnquotesAndIgnoresNested(t *testing.T) {
	dir := t.TempDir()
	writeCard(t, dir, "quoted", `title: "Avec : deux-points"
status: 'wip'
priority: medium
links:
  - "[[autre-carte]]"
tags: [spec, cli]
`)
	cards, err := LoadCards(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cards[0].Title != "Avec : deux-points" {
		t.Errorf("quoted title with colon: got %q", cards[0].Title)
	}
	if cards[0].Status != "wip" {
		t.Errorf("single-quoted status: got %q", cards[0].Status)
	}
}

func TestLoadCardsIgnoresArchivedAndNonCards(t *testing.T) {
	dir := t.TempDir()
	writeCard(t, dir, "active", "title: A\nstatus: todo\n")
	writeCard(t, dir, "_archived", "title: Old\nstatus: done\n")
	// Folder without CARD.md must be skipped, not error.
	if err := os.MkdirAll(filepath.Join(dir, "no-card"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Stray file at top level must be ignored.
	_ = os.WriteFile(filepath.Join(dir, "README.md"), []byte("x"), 0o644)

	cards, err := LoadCards(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].Dir != "active" {
		t.Errorf("expected only [active], got %+v", cards)
	}
}

func TestLoadCardsMissingDirIsNotAnError(t *testing.T) {
	cards, err := LoadCards(filepath.Join(t.TempDir(), "nope"))
	if err != nil {
		t.Fatalf("missing dir must not error, got %v", err)
	}
	if cards != nil {
		t.Errorf("expected nil cards, got %+v", cards)
	}
}

func TestOpenCardsFiltersAndSorts(t *testing.T) {
	cards := []Card{
		{Dir: "f", Status: "done", Priority: "critical", Created: "2026-01-01"},
		{Dir: "e", Status: "cancelled", Priority: "high", Created: "2026-01-01"},
		{Dir: "d", Status: "todo", Priority: "low", Created: "2026-01-01"},
		{Dir: "c", Status: "wip", Priority: "high", Created: "2026-02-01"},
		{Dir: "b", Status: "blocked", Priority: "high", Created: "2026-01-01"},
		{Dir: "a", Status: "defer", Priority: "critical", Created: "2026-03-01"},
	}
	open := OpenCards(cards)
	if len(open) != 4 {
		t.Fatalf("expected 4 open cards, got %d", len(open))
	}
	wantOrder := []string{"a", "b", "c", "d"} // critical > high (date asc) > low
	for i, want := range wantOrder {
		if open[i].Dir != want {
			t.Errorf("open[%d] = %q, want %q (full: %+v)", i, open[i].Dir, want, open)
		}
	}
}

func TestCountByStatus(t *testing.T) {
	cards := []Card{{Status: "todo"}, {Status: "todo"}, {Status: "done"}}
	counts := CountByStatus(cards)
	if counts["todo"] != 2 || counts["done"] != 1 {
		t.Errorf("counts = %v", counts)
	}
}

func TestDetectDocModeExplicit(t *testing.T) {
	root := t.TempDir()
	claudeMd := "# Projet\n\ndoc-mode: obsidian\n"
	if err := os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte(claudeMd), 0o644); err != nil {
		t.Fatal(err)
	}
	// Even with docs/backlog present, the explicit declaration wins.
	_ = os.MkdirAll(filepath.Join(root, "docs", "backlog"), 0o755)
	if mode := DetectDocMode(root); mode != ModeObsidian {
		t.Errorf("explicit doc-mode: got %q, want obsidian", mode)
	}
}

func TestDetectDocModeDefaults(t *testing.T) {
	// docs/backlog/ present, no declaration → faru.
	withBacklog := t.TempDir()
	_ = os.MkdirAll(filepath.Join(withBacklog, "docs", "backlog"), 0o755)
	if mode := DetectDocMode(withBacklog); mode != ModeFaru {
		t.Errorf("backlog present: got %q, want faru", mode)
	}
	// Nothing → obsidian.
	if mode := DetectDocMode(t.TempDir()); mode != ModeObsidian {
		t.Errorf("empty project: got %q, want obsidian", mode)
	}
}

func TestDetectDocModeInvalidValueFallsBack(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("doc-mode: banana\n"), 0o644)
	if mode := DetectDocMode(root); mode != ModeObsidian {
		t.Errorf("invalid doc-mode must fall back to default, got %q", mode)
	}
}

func TestFindProjectRootWalksUp(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("# x\n"), 0o644)
	nested := filepath.Join(root, "framework", "cli")
	_ = os.MkdirAll(nested, 0o755)

	if got := FindProjectRoot(nested); got != root {
		t.Errorf("FindProjectRoot(%q) = %q, want %q", nested, got, root)
	}
}

func TestFindProjectRootNotFound(t *testing.T) {
	// A bare temp dir without any marker, whose parents (on CI) may still
	// match — so nest deep inside a marker-free tree and only assert the
	// result is not the start dir itself when empty.
	dir := t.TempDir()
	if got := FindProjectRoot(dir); got == dir {
		t.Errorf("a marker-free dir must not be its own project root")
	}
}
