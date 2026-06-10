package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/izo/ulk/internal/installer"
)

// pedagogy_integration_test.go — J6 : test d'intégration de bout en bout.
//
// Les jalons J1 à J5 ont câblé la pédagogie sur quatre surfaces distinctes,
// chacune dans son propre fichier :
//
//   - progression TUI      → progress.go     (progressModel)
//   - mode --no-tui        → progress.go     (ProgressPrinter)
//   - récap final          → screens.go      (PrintDone / DoneResult)
//   - wizard drill-down    → wizard.go       (wizardModel, stepModules)
//
// Ce fichier vérifie qu'un install complet rend la pédagogie sur les quatre
// surfaces SANS PANIQUE. Le test échoue franchement (t.Errorf / t.Fatalf) si
// une surface régresse — il ne panique jamais : un recover() englobe chaque
// surface pour transformer un panic éventuel en échec de test lisible.

// firstModuleWithPedagogy renvoie un module réel d'installer.All dont la
// pédagogie est complète (Why + Unlocks + Without non vides). Sert d'ancrage
// commun aux quatre surfaces pour que le test reflète un module du catalogue
// et non une fixture synthétique.
func firstModuleWithPedagogy(t *testing.T) installer.Installable {
	t.Helper()
	for _, m := range installer.All {
		p := m.Pedagogy()
		if p.Why != "" && p.Unlocks != "" && p.Without != "" {
			return m
		}
	}
	t.Fatal("aucun module d'installer.All ne porte une pédagogie complète")
	return nil
}

// guard exécute fn et convertit tout panic en échec de test attribué à la
// surface nommée. C'est la garantie « sans panique » de la carte J6 : une
// régression doit se voir comme un échec ciblé, jamais comme un crash brut.
func guard(t *testing.T, surface string, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("surface %q a paniqué : %v", surface, r)
		}
	}()
	fn()
}

// TestPedagogyRenderedOnAllFourSurfaces simule un install complet et vérifie
// que la pédagogie est rendue sur les quatre surfaces, sans panique.
func TestPedagogyRenderedOnAllFourSurfaces(t *testing.T) {
	mod := firstModuleWithPedagogy(t)
	label := mod.Label()
	ped := mod.Pedagogy()

	// La map label → Pedagogy est l'équivalent de buildPedagogyMap() côté
	// cmd/install.go : on la reconstruit ici à partir d'installer.All.
	pedagogy := make(map[string]installer.Pedagogy, len(installer.All))
	for _, m := range installer.All {
		pedagogy[m.Label()] = m.Pedagogy()
	}

	// ── Surface 1 — progression TUI ─────────────────────────────────────────
	// Un StepMsg avec une clé connue doit faire surgir le Why dans View().
	guard(t, "progression TUI", func() {
		m := NewProgressModel(len(installer.All), pedagogy)
		updated, _ := m.Update(StepMsg{Step: label, Detail: "install"})
		view := updated.(progressModel).View()
		if !strings.Contains(view, ped.Why) {
			t.Errorf("progression TUI : View() ne contient pas le Why du module %q\nWhy attendu : %q\nView :\n%s",
				mod.Key(), ped.Why, view)
		}
	})

	// ── Surface 2 — mode --no-tui (ProgressPrinter) ─────────────────────────
	// ProgressPrinter.Step doit imprimer la ligne pédagogique sur stdout.
	guard(t, "--no-tui", func() {
		out := captureOut(func() {
			p := NewProgressPrinter(len(installer.All), pedagogy)
			p.Step(label, "install")
		})
		if !strings.Contains(out, ped.Why) {
			t.Errorf("--no-tui : ProgressPrinter.Step n'imprime pas la ligne pédagogique\nWhy attendu : %q\nstdout :\n%s",
				ped.Why, out)
		}
	})

	// ── Surface 3 — récap final (PrintDone) ─────────────────────────────────
	// PrintDone avec des Outcomes doit rendre la section « débloqué ».
	guard(t, "récap final", func() {
		var outcomes []ModuleOutcome
		for _, m := range installer.All {
			if m.Pedagogy().Why == "" {
				continue
			}
			outcomes = append(outcomes, ModuleOutcome{
				Key:      m.Key(),
				Label:    m.Label(),
				Category: m.Category(),
				Pedagogy: m.Pedagogy(),
			})
		}
		out := captureOut(func() {
			PrintDone(DoneResult{
				Commands: 12, Agents: 87, Skills: 21,
				Modules: len(outcomes), Version: "v6.5.0",
				Outcomes: outcomes,
			})
		})
		if !strings.Contains(out, "Ce que vous venez de débloquer") {
			t.Errorf("récap final : PrintDone ne rend pas la section « débloqué »\nstdout :\n%s", out)
		}
	})

	// ── Surface 4 — wizard (stepModules drill-down) ─────────────────────────
	// Le wizard descendu jusqu'à stepModules doit rendre le panneau RÉVÉLATION
	// avec ses trois étiquettes et surfacer le Why du module sous le curseur.
	guard(t, "wizard", func() {
		m := newWizardModel(installer.DefaultModules())
		m.width = 100 // largeur réaliste pour que le panneau ne se réduise pas

		// Profil Avancé → étape Sections.
		m = pressKey(m, "j")
		m = pressSpecial(m, tea.KeyEnter)
		if m.step != stepSections {
			t.Fatalf("wizard : attendu stepSections, obtenu %d", m.step)
		}

		// Drill-down dans la première section non vide → stepModules.
		idx := firstNonEmptySection(m)
		if idx < 0 {
			t.Fatal("wizard : aucune section non vide pour le drill-down")
		}
		m.cursor = idx
		m = pressSpecial(m, tea.KeyRight)
		if m.step != stepModules {
			t.Fatalf("wizard : → sur une section devait entrer stepModules, obtenu %d", m.step)
		}

		// Le panneau RÉVÉLATION et ses trois étiquettes doivent être présents.
		view := m.View()
		if !strings.Contains(view, "RÉVÉLATION") {
			t.Errorf("wizard : View() ne contient pas le panneau RÉVÉLATION\nView :\n%s", view)
		}
		for _, tag := range []string{"À quoi ça sert", "Débloque", "Sans lui"} {
			if !strings.Contains(view, tag) {
				t.Errorf("wizard : View() ne contient pas l'étiquette %q", tag)
			}
		}

		// Positionner le curseur sur un module porteur de pédagogie et vérifier
		// que son Why surface (tronqué à la largeur du terminal — on teste un
		// fragment de tête, comme TestWizardModulesViewContainsPedagogy).
		mods := m.sections[m.drillSection].group.Modules
		surfaced := false
		for i, candidate := range mods {
			cped := candidate.Pedagogy()
			if cped.Why == "" {
				continue
			}
			m.modCursor = i
			v := m.View()
			frag := []rune(cped.Why)
			probe := string(frag[:minInt(20, len(frag))])
			if !strings.Contains(v, probe) {
				t.Errorf("wizard : View() ne surface pas le Why du module %q (sonde %q)",
					candidate.Key(), probe)
			}
			surfaced = true
			break
		}
		if !surfaced {
			t.Errorf("wizard : la section %q ne contient aucun module à pédagogie testable",
				m.sections[m.drillSection].group.Title)
		}
	})
}
