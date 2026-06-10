package dashboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/izo/ulk/internal/backlog"
)

func keyMsgFor(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// writeFixtureCard creates <root>/docs/backlog/<slug>/CARD.md.
func writeFixtureCard(t *testing.T, root, slug, frontmatter string) {
	t.Helper()
	dir := filepath.Join(root, "docs", "backlog", slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\n" + frontmatter + "---\n"
	if err := os.WriteFile(filepath.Join(dir, "CARD.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func faruFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("# x\n\ndoc-mode: faru\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFixtureCard(t, root, "2026-06-01-task-a", "title: Carte A très importante pour le projet\ntype: task\nstatus: todo\npriority: critical\ncreated: 2026-06-01\n")
	writeFixtureCard(t, root, "2026-06-02-feat-b", "title: Carte B\ntype: feature\nstatus: wip\npriority: medium\ncreated: 2026-06-02\n")
	writeFixtureCard(t, root, "2026-06-03-task-c", "title: Carte C\ntype: task\nstatus: done\npriority: high\ncreated: 2026-06-03\n")
	return root
}

func TestLoadBacklogFromFaruProject(t *testing.T) {
	info := loadBacklogFrom(faruFixture(t))
	if info == nil {
		t.Fatal("expected backlogInfo")
	}
	if info.DocMode != backlog.ModeFaru {
		t.Errorf("DocMode = %q, want faru", info.DocMode)
	}
	if info.Total != 3 {
		t.Errorf("Total = %d, want 3", info.Total)
	}
	if info.Counts["todo"] != 1 || info.Counts["wip"] != 1 || info.Counts["done"] != 1 {
		t.Errorf("Counts = %v", info.Counts)
	}
	if len(info.Open) != 2 {
		t.Fatalf("Open = %d, want 2", len(info.Open))
	}
	// critical before medium.
	if info.Open[0].Priority != "critical" {
		t.Errorf("first open card should be critical, got %+v", info.Open[0])
	}
}

func TestLoadBacklogFromObsidianProject(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("# x\n"), 0o644)
	info := loadBacklogFrom(root)
	if info.DocMode != backlog.ModeObsidian {
		t.Errorf("DocMode = %q, want obsidian", info.DocMode)
	}
	if info.Total != 0 || len(info.Open) != 0 {
		t.Errorf("obsidian project must carry no cards, got %+v", info)
	}
}

func TestRenderBacklogFaru(t *testing.T) {
	info := loadBacklogFrom(faruFixture(t))
	snap := &Snapshot{Backlog: info}
	view := renderBacklog(snap)

	for _, want := range []string{"Backlog", "todo 1", "wip 1", "done 1", "critical", "Carte B", "2 ouvertes"} {
		if !containsStr(view, want) {
			t.Errorf("backlog view missing %q\nview:\n%s", want, view)
		}
	}
	// Closed card must not be listed in the open table.
	if containsStr(view, "Carte C") {
		t.Errorf("done card should not appear in open list\nview:\n%s", view)
	}
}

func TestRenderBacklogObsidianMessage(t *testing.T) {
	snap := &Snapshot{Backlog: &backlogInfo{DocMode: backlog.ModeObsidian}}
	view := renderBacklog(snap)
	if !containsStr(view, "mode obsidian — voir docs/todo.md") {
		t.Errorf("obsidian mode must show the docs/todo.md hint\nview:\n%s", view)
	}
	// nil Backlog (snapshot collected before J7) degrades to the same message.
	if !containsStr(renderBacklog(&Snapshot{}), "mode obsidian") {
		t.Error("nil backlog should degrade to the obsidian message")
	}
}

func TestBacklogTabNavigation(t *testing.T) {
	m := New()
	m.loading = false
	m.snap = &Snapshot{Backlog: &backlogInfo{DocMode: backlog.ModeFaru, Total: 0}}
	updated, _ := m.Update(keyMsgFor("7"))
	if updated.(Model).tab != tabBacklog {
		t.Fatalf("expected tabBacklog after 7, got %d", updated.(Model).tab)
	}
	if v := updated.(Model).View(); !containsStr(v, "Backlog") {
		t.Errorf("backlog tab view missing title:\n%s", v)
	}
}

func TestTruncateTitleWordSafe(t *testing.T) {
	got := truncateTitle("dashboard faru-aware découpages god files", 25)
	if !strings.HasSuffix(got, "…") {
		t.Errorf("expected ellipsis, got %q", got)
	}
	if strings.Contains(got, "découp") {
		t.Errorf("must not cut mid-word, got %q", got)
	}
	if truncateTitle("court", 25) != "court" {
		t.Error("short titles must pass through")
	}
}
