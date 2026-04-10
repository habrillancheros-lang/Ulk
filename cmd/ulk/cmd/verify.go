package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/log"
	"github.com/izo/ulk/internal/config"
	"github.com/izo/ulk/internal/styles"
	"github.com/spf13/cobra"
)

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Vérification complète de l'installation ulk",
	Long: `Effectue 9 vérifications de l'installation ulk :
installation, fichiers agents, symlinks, lisibilité, permissions,
repo source, subagents mémoire, settings, skills.

Exemples:
  ulk verify`,
	RunE: runVerifyCmd,
}

// ── Verify state ──────────────────────────────────────────────────────────────

type verifyState struct {
	total   int
	passed  int
	failed  int
	warns   int
	logger  *log.Logger
}

func newVerifyState() *verifyState {
	l := log.NewWithOptions(os.Stderr, log.Options{ReportTimestamp: false, ReportCaller: false})
	return &verifyState{logger: l}
}

func (v *verifyState) pass(msg string) {
	fmt.Println(styles.ItemOk(msg))
	v.total++
	v.passed++
}

func (v *verifyState) fail(msg string) {
	fmt.Println(styles.ItemError(msg))
	v.total++
	v.failed++
}

func (v *verifyState) warn(msg string) {
	fmt.Println(styles.ItemWarn(msg))
	v.warns++
}

func (v *verifyState) info(msg string) {
	fmt.Println(styles.ItemInfo(msg))
}

func section(title string) {
	fmt.Println(styles.Box(title))
}

// ── Main verify ───────────────────────────────────────────────────────────────

var errVerifyFailed = fmt.Errorf("vérification échouée")

func runVerifyCmd(_ *cobra.Command, _ []string) error {
	fmt.Println(styles.Header("Diagnostic ulk"))

	v := newVerifyState()

	// 1. Installation directory
	section("1. Vérification de l'installation")
	if _, err := os.Stat(config.ULKDir); err != nil {
		v.fail("Dossier ~/.claude/commands/ulk n'existe pas")
		fmt.Println()
		v.info("Solution : ulk install")
		fmt.Println()
		printVerifySummary(v)
		return nil
	}
	v.pass("Dossier ~/.claude/commands/ulk existe")

	agentsLink := filepath.Join(config.ULKDir, "agents")
	if info, err := os.Lstat(agentsLink); err != nil {
		v.fail("Sous-dossier agents/ manquant")
	} else if info.Mode()&os.ModeSymlink != 0 {
		v.pass("Sous-dossier agents/ existe (symlink)")
	} else {
		v.pass("Sous-dossier agents/ existe")
	}

	// 2. File count
	section("2. Nombre de fichiers agents")
	agentCount := countMD(agentsLink)
	v.info(fmt.Sprintf("Fichiers .md trouvés : %s", styles.Bold.Render(fmt.Sprintf("%d", agentCount))))
	if agentCount < 20 {
		v.warn(fmt.Sprintf("Nombre anormalement bas (attendu: 50+)"))
	} else if agentCount >= 50 {
		v.pass(fmt.Sprintf("Nombre de fichiers correct (%d ≥ 50)", agentCount))
	} else {
		v.info("Nombre acceptable mais potentiellement incomplet")
	}

	// 3. Critical symlinks
	section("3. Vérification des symlinks critiques")
	critical := []string{"bruce.md", "25-bruce.md", "shuri.md", "01-shuri.md", "robocop.md", "11-robocop.md"}
	for _, fname := range critical {
		p := filepath.Join(agentsLink, fname)
		info, err := os.Lstat(p)
		if err != nil {
			v.fail(fname + " n'existe pas")
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, _ := os.Readlink(p)
			if _, err := os.Stat(p); err != nil {
				v.fail(fname + " → symlink brisé (cible inexistante)")
			} else {
				v.pass(fname + " → " + styles.Dim.Render(target))
			}
		} else {
			v.warn(fname + " existe mais n'est pas un symlink")
		}
	}

	// 4. File readability
	section("4. Test de lecture des fichiers")
	brucePath := filepath.Join(agentsLink, "bruce.md")
	if data, err := os.ReadFile(brucePath); err != nil {
		v.fail("Problème de lecture de bruce.md")
	} else if strings.Contains(string(data[:min(500, len(data))]), "name: bruce") {
		v.pass("Fichier bruce.md lisible et valide")
	} else {
		v.fail("Problème de lecture ou format YAML invalide dans bruce.md")
	}

	bruce25Path := filepath.Join(agentsLink, "25-bruce.md")
	if data, err := os.ReadFile(bruce25Path); err == nil {
		if strings.Contains(string(data[:min(500, len(data))]), "type: custom-command") {
			v.pass("Frontmatter YAML correct (type: custom-command)")
		} else {
			v.warn("Type 'custom-command' non trouvé dans le frontmatter")
		}
	}

	// 5. Permissions
	section("5. Permissions des fichiers")
	if info, err := os.Stat(brucePath); err == nil {
		perm := info.Mode().Perm()
		v.info(fmt.Sprintf("Permissions : %s", styles.Bold.Render(fmt.Sprintf("%04o", perm))))
		if perm&0400 != 0 {
			v.pass("Fichiers lisibles (permission 'r' présente)")
		} else {
			v.warn("Permissions potentiellement insuffisantes")
			v.info("Correction : chmod -R u+r ~/.claude/commands/ulk/")
		}
	}

	// 6. Source repository
	section("6. Vérification du repo source")
	if info, err := os.Lstat(brucePath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		target, _ := os.Readlink(brucePath)
		// Walk up to find .git
		repoPath := target
		for {
			parent := filepath.Dir(repoPath)
			if parent == repoPath {
				break
			}
			if _, err := os.Stat(filepath.Join(parent, ".git")); err == nil {
				v.pass("Repo source trouvé : " + styles.Dim.Render(parent))
				// Check commit
				headFile := filepath.Join(parent, ".git", "refs", "heads", "main")
				if data, err := os.ReadFile(headFile); err == nil {
					commit := strings.TrimSpace(string(data))
					if len(commit) >= 7 {
						v.info("Commit actuel : " + styles.Bold.Render(commit[:7]))
					}
				}
				break
			}
			repoPath = parent
		}
	} else {
		v.warn("Repo source non détecté (normal en mode --global)")
	}

	// 7. Subagents with memory
	section("7. Subagents avec mémoire persistante")
	expectedSubagents := []string{
		"ulk-bruce.md", "ulk-godspeed.md", "ulk-gandalf.md",
		"ulk-task-runner.md", "ulk-2b3.md",
	}
	if _, statErr := os.Stat(config.AgentsDir); statErr != nil {
		v.fail("Dossier ~/.claude/agents n'existe pas")
		v.info("Solution : ulk install")
	} else {
		v.pass("Dossier ~/.claude/agents existe")
		for _, sa := range expectedSubagents {
			p := filepath.Join(config.AgentsDir, sa)
			info, err := os.Lstat(p)
			if err != nil {
				v.fail(sa + " manquant")
				continue
			}
			if info.Mode()&os.ModeSymlink != 0 {
				target, _ := os.Readlink(p)
				if _, err := os.Stat(p); err != nil {
					v.fail(sa + " → symlink brisé")
				} else {
					v.pass(sa + " → " + styles.Dim.Render(target))
				}
			} else {
				v.pass(sa + " " + styles.Dim.Render("(copie)"))
			}
		}

		memCount := 0
		_ = filepath.Walk(config.MemoryDir, func(path string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() && info.Name() == "MEMORY.md" {
				memCount++
			}
			return nil
		})
		if memCount > 0 {
			v.info(fmt.Sprintf("Fichiers mémoire actifs : %s", styles.Bold.Render(fmt.Sprintf("%d", memCount))))
		} else {
			v.info("Pas encore de mémoire persistante " + styles.Dim.Render("(se crée à l'usage)"))
		}
	}

	// 8. Claude settings
	section("8. Configuration Claude Code")
	if data, err := os.ReadFile(config.SettingsFile); err != nil {
		v.warn("Fichier settings.json non trouvé (optionnel)")
	} else {
		v.pass("Fichier settings.json existe")
		if strings.Contains(string(data), "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS") {
			v.info("Agent Teams : " + styles.Green.Render("activé"))
		} else {
			v.info("Agent Teams : " + styles.Dim.Render("désactivé"))
		}
	}

	// 9. CLI Skills
	section("9. Skills CLI")
	if _, err := os.Stat(config.SkillsDir); err != nil {
		v.warn("Dossier ~/.claude/skills non trouvé (optionnel)")
		v.info("Solution : ulk install")
	} else {
		v.pass("Dossier ~/.claude/skills existe")

		ulkCount := 0
		communityCount := 0
		if entries, err := os.ReadDir(config.SkillsDir); err == nil {
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				if _, err := os.Stat(filepath.Join(config.SkillsDir, e.Name(), "SKILL.md")); err != nil {
					continue
				}
				if strings.HasPrefix(e.Name(), "ulk-") {
					ulkCount++
				} else {
					communityCount++
				}
			}
		}

		if ulkCount >= 10 {
			v.pass(fmt.Sprintf("Skills ulk custom : %d installés", ulkCount))
		} else if ulkCount > 0 {
			v.warn(fmt.Sprintf("Skills ulk custom : %d installés (attendu: 12+)", ulkCount))
		} else {
			v.fail("Aucun skill ulk installé")
			v.info("Solution : ulk install")
		}
		v.info(fmt.Sprintf("Skills communautaires : %s", styles.Bold.Render(fmt.Sprintf("%d", communityCount))))
	}

	return printVerifySummary(v)
}

func printVerifySummary(v *verifyState) error {
	fmt.Println()
	fmt.Println(styles.Bold.Render("═══════════════════════════════════════════════"))
	fmt.Println()

	if v.failed == 0 {
		fmt.Println(styles.ItemOk(styles.Bold.Render("Tous les tests ont réussi !")))
		fmt.Println()
		fmt.Println("  " + styles.Dim.Render("Si les skills ne sont toujours pas détectés :"))
		fmt.Println("  " + styles.Blue.Render("1.") + " Redémarrez Claude Code complètement")
		fmt.Println("  " + styles.Blue.Render("2.") + " Attendez 10-15 secondes après le redémarrage")
		fmt.Println("  " + styles.Blue.Render("3.") + " Testez : " + styles.Bold.Render("ulk:agents:25-bruce"))
	} else {
		fmt.Println(styles.ItemError(fmt.Sprintf("%d test(s) ont échoué", v.failed)))
		fmt.Println()
		fmt.Println("  " + styles.Yellow.Render("→ Actions recommandées :"))
		fmt.Println("  " + styles.Blue.Render("1.") + " Relancez l'installation : " + styles.Dim.Render("ulk install"))
		fmt.Println("  " + styles.Blue.Render("2.") + " Vérifiez les erreurs ci-dessus")
	}

	if v.warns > 0 {
		fmt.Println()
		fmt.Println(styles.ItemWarn(fmt.Sprintf("%d avertissement(s) détecté(s)", v.warns)))
	}

	fmt.Println()
	fmt.Println(styles.Dim.Render(fmt.Sprintf("Résumé : %d/%d tests réussis", v.passed, v.total)))
	if v.warns > 0 {
		fmt.Println(styles.Dim.Render(fmt.Sprintf("         %d avertissement(s)", v.warns)))
	}
	fmt.Println()

	if v.failed > 0 {
		return errVerifyFailed
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
