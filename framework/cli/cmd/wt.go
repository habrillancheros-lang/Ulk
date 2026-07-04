package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
)

// wt — session worktrees (issue #228).
// Une session Claude = un worktree : isole répertoire de travail, branche et
// index entre sessions concurrentes sur un même repo (voir
// framework/agents/_shared/worktree-protocol.md § Sessions interactives).

var wtCmd = &cobra.Command{
	Use:   "wt",
	Short: "Session worktrees — un worktree git par session Claude",
	Long: `wt crée, liste et nettoie des worktrees git dédiés aux sessions Claude.

Lancer chaque session dans son propre worktree évite les collisions entre
sessions concurrentes (checkout qui bascule la branche, git add qui embarque
le travail d'une autre session, hooks .git/hooks écrasés).

Examples:
  ulk wt new issue-228            # crée ../<repo>-wt-issue-228 (branche wt/issue-228)
  ulk wt new issue-228 --launch   # idem, puis lance claude dedans
  ulk wt list                     # worktrees du repo courant
  ulk wt done issue-228           # supprime le worktree (refuse si travail non committé)`,
}

var wtNewCmd = &cobra.Command{
	Use:   "new <slug>",
	Short: "Créer un worktree de session (branche wt/<slug>)",
	Args:  cobra.ExactArgs(1),
	RunE:  runWtNew,
}

var wtListCmd = &cobra.Command{
	Use:   "list",
	Short: "Lister les worktrees du repo courant",
	Args:  cobra.NoArgs,
	RunE:  runWtList,
}

var wtDoneCmd = &cobra.Command{
	Use:   "done <slug>",
	Short: "Supprimer un worktree de session terminé",
	Args:  cobra.ExactArgs(1),
	RunE:  runWtDone,
}

func init() {
	wtNewCmd.Flags().String("branch", "", "Nom de branche (défaut: wt/<slug>)")
	wtNewCmd.Flags().String("base", "HEAD", "Ref de départ de la branche")
	wtNewCmd.Flags().Bool("launch", false, "Lancer claude dans le worktree créé")
	wtDoneCmd.Flags().Bool("force", false, "Supprimer même si le worktree a des changements non committés")
	wtDoneCmd.Flags().Bool("keep-branch", false, "Conserver la branche après suppression du worktree")
	wtCmd.AddCommand(wtNewCmd, wtListCmd, wtDoneCmd)
	rootCmd.AddCommand(wtCmd)
}

var wtSlugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// git exécute git dans dir et retourne stdout trimé.
func wtGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// wtMainRepo résout la racine du repo principal depuis dir (main repo OU worktree lié).
func wtMainRepo(dir string) (string, error) {
	common, err := wtGit(dir, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", fmt.Errorf("pas un repo git: %w", err)
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	return filepath.Dir(filepath.Clean(common)), nil
}

// wtPath retourne le chemin canonique du worktree de session pour un slug.
func wtPath(mainRepo, slug string) string {
	name := filepath.Base(mainRepo) + "-wt-" + slug
	return filepath.Join(filepath.Dir(mainRepo), name)
}

// wtCreate crée le worktree (et sa branche si nécessaire). Retourne le chemin créé.
func wtCreate(startDir, slug, branch, base string) (string, error) {
	if !wtSlugRe.MatchString(slug) {
		return "", fmt.Errorf("slug invalide %q — attendu: kebab-case ([a-z0-9-])", slug)
	}
	mainRepo, err := wtMainRepo(startDir)
	if err != nil {
		return "", err
	}
	if branch == "" {
		branch = "wt/" + slug
	}
	path := wtPath(mainRepo, slug)
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("le chemin %s existe déjà — `ulk wt done %s` d'abord, ou choisissez un autre slug", path, slug)
	}
	// Branche existante → réutiliser ; sinon la créer depuis base.
	// addErr distinct : un `_, err =` dans les branches assignerait le err
	// shadowé par l'init du if, et l'échec de worktree add serait avalé.
	var addErr error
	if _, err := wtGit(mainRepo, "rev-parse", "--verify", "refs/heads/"+branch); err == nil {
		_, addErr = wtGit(mainRepo, "worktree", "add", path, branch)
	} else {
		_, addErr = wtGit(mainRepo, "worktree", "add", "-b", branch, path, base)
	}
	if addErr != nil {
		return "", addErr
	}
	return path, nil
}

// wtFind localise le worktree d'un slug via `git worktree list --porcelain`.
func wtFind(mainRepo, slug string) (path, branch string, err error) {
	out, err := wtGit(mainRepo, "worktree", "list", "--porcelain")
	if err != nil {
		return "", "", err
	}
	want := wtPath(mainRepo, slug)
	wantBranch := "refs/heads/wt/" + slug
	var curPath, curBranch string
	flush := func() (string, string, bool) {
		if curPath == "" {
			return "", "", false
		}
		if curPath == want || curBranch == wantBranch {
			return curPath, strings.TrimPrefix(curBranch, "refs/heads/"), true
		}
		return "", "", false
	}
	for _, line := range strings.Split(out+"\n", "\n") {
		switch {
		case strings.HasPrefix(line, "worktree "):
			curPath = strings.TrimPrefix(line, "worktree ")
			curBranch = ""
		case strings.HasPrefix(line, "branch "):
			curBranch = strings.TrimPrefix(line, "branch ")
		case strings.TrimSpace(line) == "":
			if p, b, ok := flush(); ok {
				return p, b, nil
			}
			curPath, curBranch = "", ""
		}
	}
	return "", "", fmt.Errorf("aucun worktree trouvé pour le slug %q (ni chemin %s, ni branche wt/%s)", slug, want, slug)
}

// wtRemovalBlockers retourne les raisons de refuser la suppression du worktree.
// Politique (choix Mathieu, #228) : on protège le TRAVAIL, pas la branche — un
// worktree sale (fichiers non committés) bloque ; une branche non mergée ne bloque
// PAS la suppression du worktree (elle survit via le fail-safe `git branch -d`).
func wtRemovalBlockers(path string) []string {
	var blockers []string
	status, err := wtGit(path, "status", "--porcelain")
	if err != nil {
		blockers = append(blockers, fmt.Sprintf("état git illisible: %v", err))
	} else if status != "" {
		n := len(strings.Split(status, "\n"))
		blockers = append(blockers, fmt.Sprintf("%d fichier(s) non committé(s) dans %s — committez, stashez, ou --force", n, path))
	}
	return blockers
}

func runWtNew(cmd *cobra.Command, args []string) error {
	branch, _ := cmd.Flags().GetString("branch")
	base, _ := cmd.Flags().GetString("base")
	launch, _ := cmd.Flags().GetBool("launch")

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	path, err := wtCreate(cwd, args[0], branch, base)
	if err != nil {
		return err
	}
	fmt.Printf("✅ Worktree créé : %s\n", path)
	if launch {
		claude, err := exec.LookPath("claude")
		if err != nil {
			return fmt.Errorf("claude introuvable dans le PATH — lancez manuellement: cd %s && claude", path)
		}
		if err := os.Chdir(path); err != nil {
			return err
		}
		return syscall.Exec(claude, []string{claude}, os.Environ())
	}
	fmt.Printf("   Session isolée : cd %s && claude\n", path)
	return nil
}

func runWtList(cmd *cobra.Command, _ []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	mainRepo, err := wtMainRepo(cwd)
	if err != nil {
		return err
	}
	out, err := wtGit(mainRepo, "worktree", "list")
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

func runWtDone(cmd *cobra.Command, args []string) error {
	force, _ := cmd.Flags().GetBool("force")
	keepBranch, _ := cmd.Flags().GetBool("keep-branch")

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	mainRepo, err := wtMainRepo(cwd)
	if err != nil {
		return err
	}
	path, branch, err := wtFind(mainRepo, args[0])
	if err != nil {
		return err
	}
	if abs, err := filepath.Abs(cwd); err == nil && strings.HasPrefix(abs+string(os.PathSeparator), path+string(os.PathSeparator)) {
		return fmt.Errorf("vous êtes dans le worktree à supprimer — sortez d'abord (cd %s)", mainRepo)
	}
	if !force {
		if blockers := wtRemovalBlockers(path); len(blockers) > 0 {
			return fmt.Errorf("suppression refusée:\n  - %s", strings.Join(blockers, "\n  - "))
		}
	}
	rmArgs := []string{"worktree", "remove", path}
	if force {
		rmArgs = append(rmArgs, "--force")
	}
	if _, err := wtGit(mainRepo, rmArgs...); err != nil {
		return err
	}
	fmt.Printf("✅ Worktree supprimé : %s\n", path)
	if branch != "" && !keepBranch {
		// -d (pas -D) : git refuse si non mergée — la branche survit, on le signale.
		if _, err := wtGit(mainRepo, "branch", "-d", branch); err != nil {
			fmt.Printf("   Branche %s conservée (non mergée) — `git branch -D %s` pour forcer\n", branch, branch)
		} else {
			fmt.Printf("   Branche %s supprimée (mergée)\n", branch)
		}
	}
	return nil
}
