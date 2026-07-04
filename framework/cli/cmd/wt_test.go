package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTestRepo initialise un repo git avec un commit initial et retourne sa racine.
func newTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	// macOS: /var/folders → /private/var/folders ; git renvoie des chemins résolus.
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(resolved, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.email", "test@ulk.dev"}, // nocheck — identité git fixture, pas une PII
		{"config", "user.name", "ulk test"},
		{"commit", "--allow-empty", "-q", "-m", "init"},
	} {
		if _, err := wtGit(repo, args...); err != nil {
			t.Fatalf("setup git %v: %v", args, err)
		}
	}
	return repo
}

func TestWtCreateAndFind(t *testing.T) {
	repo := newTestRepo(t)

	path, err := wtCreate(repo, "issue-228", "", "HEAD")
	if err != nil {
		t.Fatalf("wtCreate: %v", err)
	}
	want := filepath.Join(filepath.Dir(repo), "repo-wt-issue-228")
	if path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("worktree absent sur disque: %v", err)
	}
	// La branche wt/issue-228 doit exister et être checkout dans le worktree.
	branch, err := wtGit(path, "branch", "--show-current")
	if err != nil {
		t.Fatal(err)
	}
	if branch != "wt/issue-228" {
		t.Errorf("branch = %q, want wt/issue-228", branch)
	}

	foundPath, foundBranch, err := wtFind(repo, "issue-228")
	if err != nil {
		t.Fatalf("wtFind: %v", err)
	}
	if foundPath != path || foundBranch != "wt/issue-228" {
		t.Errorf("wtFind = (%q, %q), want (%q, wt/issue-228)", foundPath, foundBranch, path)
	}
}

func TestWtCreateRejectsInvalidSlug(t *testing.T) {
	repo := newTestRepo(t)
	for _, slug := range []string{"", "UPPER", "a_b", "-lead", "trail-", "é"} {
		if _, err := wtCreate(repo, slug, "", "HEAD"); err == nil {
			t.Errorf("slug %q accepté, refus attendu", slug)
		}
	}
}

func TestWtCreatePropagatesGitFailure(t *testing.T) {
	repo := newTestRepo(t)

	// Base inexistante → `git worktree add -b` échoue, l'erreur doit remonter
	// (régression : shadowing de err avalait l'échec et retournait succès).
	if _, err := wtCreate(repo, "bad-base", "", "refs/heads/nope"); err == nil {
		t.Fatal("wtCreate a retourné succès avec une base inexistante")
	}
	if _, err := os.Stat(wtPath(repo, "bad-base")); err == nil {
		t.Error("un worktree a été créé malgré l'échec attendu")
	}

	// Branche existante déjà checkout dans un autre worktree → add échoue aussi.
	if _, err := wtCreate(repo, "busy", "", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if _, err := wtCreate(repo, "busy-two", "wt/busy", "HEAD"); err == nil {
		t.Fatal("wtCreate a retourné succès avec une branche déjà checkout ailleurs")
	}
}

func TestWtCreateRejectsDuplicatePath(t *testing.T) {
	repo := newTestRepo(t)
	if _, err := wtCreate(repo, "dup", "", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if _, err := wtCreate(repo, "dup", "", "HEAD"); err == nil {
		t.Fatal("second wtCreate accepté, refus attendu (chemin existant)")
	}
}

func TestWtMainRepoFromInsideWorktree(t *testing.T) {
	repo := newTestRepo(t)
	path, err := wtCreate(repo, "nested", "", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	got, err := wtMainRepo(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != repo {
		t.Errorf("wtMainRepo depuis worktree = %q, want %q", got, repo)
	}
}

func TestWtRemovalBlockers(t *testing.T) {
	repo := newTestRepo(t)
	path, err := wtCreate(repo, "clean", "", "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	// Worktree propre → aucune raison de bloquer.
	if blockers := wtRemovalBlockers(path); len(blockers) != 0 {
		t.Errorf("worktree propre bloqué: %v", blockers)
	}

	// Fichier non committé → bloque (politique #228 : protéger le travail).
	if err := os.WriteFile(filepath.Join(path, "wip.txt"), []byte("wip"), 0o644); err != nil {
		t.Fatal(err)
	}
	blockers := wtRemovalBlockers(path)
	if len(blockers) != 1 || !strings.Contains(blockers[0], "non committé") {
		t.Errorf("worktree sale non bloqué correctement: %v", blockers)
	}
}

func TestWtDoneFlowRemovesWorktreeKeepsUnmergedBranch(t *testing.T) {
	repo := newTestRepo(t)
	path, err := wtCreate(repo, "flow", "", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	// Commit non mergé dans le worktree → branche non mergée après suppression.
	if _, err := wtGit(path, "commit", "--allow-empty", "-q", "-m", "wip"); err != nil {
		t.Fatal(err)
	}
	if blockers := wtRemovalBlockers(path); len(blockers) != 0 {
		t.Fatalf("worktree committé bloqué à tort: %v", blockers)
	}
	if _, err := wtGit(repo, "worktree", "remove", path); err != nil {
		t.Fatalf("worktree remove: %v", err)
	}
	// La branche non mergée doit survivre (politique : protéger le travail).
	if _, err := wtGit(repo, "rev-parse", "--verify", "refs/heads/wt/flow"); err != nil {
		t.Errorf("branche wt/flow supprimée alors que non mergée: %v", err)
	}
	// Et `git branch -d` doit la refuser (fail-safe utilisé par runWtDone).
	if _, err := wtGit(repo, "branch", "-d", "wt/flow"); err == nil {
		t.Error("branch -d a supprimé une branche non mergée — fail-safe attendu")
	}
}
