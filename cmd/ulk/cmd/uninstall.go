package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/izo/ulk/internal/config"
	"github.com/izo/ulk/internal/styles"
	"github.com/spf13/cobra"
)

type uninstallFlags struct {
	force  bool
	dryRun bool
}

var uFlags uninstallFlags

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Désinstaller ulk de ~/.claude",
	Long: `Supprime les commandes, subagents et skills ulk installés.

Exemples:
  ulk uninstall           # Mode interactif (confirmation)
  ulk uninstall --force   # Suppression immédiate
  ulk uninstall --dry-run # Prévisualiser sans supprimer`,
	RunE: runUninstall,
}

func init() {
	f := uninstallCmd.Flags()
	f.BoolVarP(&uFlags.force, "force", "f", false, "Supprimer sans confirmation")
	f.BoolVarP(&uFlags.dryRun, "dry-run", "n", false, "Prévisualiser sans supprimer")
}

// target describes a file/dir to remove.
type target struct {
	path     string
	label    string
	typeDesc string
}

func collectTargets() []target {
	var targets []target

	addTarget := func(path, label, typeDesc string) {
		if info, err := os.Lstat(path); err == nil {
			desc := typeDesc
			if info.Mode()&os.ModeSymlink != 0 {
				if resolved, err := os.Readlink(path); err == nil {
					desc = "symlink → " + resolved
				} else {
					desc = "symlink"
				}
			}
			targets = append(targets, target{path: path, label: label, typeDesc: desc})
		}
	}

	addTarget(config.ULKDir, "~/.claude/commands/ulk", "directory")

	for _, legacy := range config.LegacyDirs {
		name := filepath.Base(legacy)
		addTarget(legacy, "~/.claude/commands/"+name, "legacy")
	}

	// Subagents ulk-*
	if entries, err := os.ReadDir(config.AgentsDir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "ulk-") && strings.HasSuffix(e.Name(), ".md") {
				p := filepath.Join(config.AgentsDir, e.Name())
				addTarget(p, "agents/"+e.Name(), "subagent memory")
			}
		}
	}

	// Skills ulk-*
	if entries, err := os.ReadDir(config.SkillsDir); err == nil {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "ulk-") {
				p := filepath.Join(config.SkillsDir, e.Name())
				addTarget(p, "skills/"+e.Name(), "skill")
			}
		}
	}

	return targets
}

func runUninstall(_ *cobra.Command, _ []string) error {
	headerStyle := styles.Header("Uninstaller")
	// Replace cyan border with red
	fmt.Println(headerStyle)

	// Mode info
	switch {
	case uFlags.dryRun:
		fmt.Println("  " + styles.Dim.Render("Mode:") + " " + styles.Yellow.Render("dry-run") + " " + styles.Dim.Render("(preview)"))
	case uFlags.force:
		fmt.Println("  " + styles.Dim.Render("Mode:") + " " + styles.Red.Render("force") + " " + styles.Dim.Render("(no confirmation)"))
	default:
		fmt.Println("  " + styles.Dim.Render("Mode:") + " " + styles.Green.Render("interactive"))
	}

	targets := collectTargets()
	if len(targets) == 0 {
		fmt.Println(styles.Box("Status"))
		fmt.Println()
		fmt.Println(styles.ItemWarn("ulk n'est pas installé"))
		fmt.Println()
		fmt.Println("  " + styles.Dim.Render("Emplacement vérifié: "+config.CommandsDir))
		fmt.Println()
		return nil
	}

	fmt.Println(styles.Box("Éléments trouvés"))
	fmt.Println()
	for _, t := range targets {
		fmt.Println(styles.Red.Render("  ●") + " " + styles.Bold.Render(t.label))
		fmt.Println("    " + styles.Dim.Render(t.typeDesc))
	}
	fmt.Println()

	if uFlags.dryRun {
		fmt.Println(styles.Sep)
		fmt.Println(styles.ItemWarn(styles.Bold.Render("Mode dry-run — aucune suppression effectuée")))
		fmt.Println()
		return nil
	}

	// Confirmation via Huh (unless --force)
	if !uFlags.force {
		var confirmed bool
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("Confirmer la suppression ?").
					Description(fmt.Sprintf("%d élément(s) seront supprimés.", len(targets))).
					Affirmative("Oui, supprimer").
					Negative("Non, annuler").
					Value(&confirmed),
			),
		)
		if err := form.Run(); err != nil {
			return err
		}
		if !confirmed {
			fmt.Println(styles.ItemWarn(styles.Bold.Render("Annulé")))
			fmt.Println()
			return nil
		}
	}

	fmt.Println(styles.Box("Suppression"))
	fmt.Println()

	for _, t := range targets {
		if err := os.RemoveAll(t.path); err != nil {
			fmt.Println(styles.ItemError(t.label + ": " + err.Error()))
		} else {
			fmt.Println(styles.ItemDelete(t.label + " supprimé"))
		}
	}
	fmt.Println()

	fmt.Println(styles.Sep)
	fmt.Println(styles.ItemOk(styles.Bold.Render("Désinstallation terminée")))
	fmt.Println()
	fmt.Println("  " + styles.Dim.Render("Réinstaller: ulk install"))
	fmt.Println()

	return nil
}
