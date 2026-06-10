package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/installer"
)

// wizard_detail.go — étape 2b (drill-down module par module) et Bande 3
// (panneau pédagogique RÉVÉLATION) du wizard. Voir wizard.go pour le modèle.

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	// Module drill-down (étape 2b)
	styleModLabel    = lipgloss.NewStyle().Foreground(cText)
	styleModLabelDim = lipgloss.NewStyle().Foreground(cOverlay0)
	styleCrumb       = lipgloss.NewStyle().Foreground(cOverlay0)
	styleCrumbHere   = lipgloss.NewStyle().Foreground(cMauve).Bold(true)
	styleOverflow    = lipgloss.NewStyle().Foreground(cSurface2)

	// Bande 3 — RÉVÉLATION : panneau d'explication fixe
	styleRevealBorder = lipgloss.NewStyle().Foreground(cSurface2)
	styleRevealTag    = lipgloss.NewStyle().Foreground(cSubtext0)
	styleRevealVal    = lipgloss.NewStyle().Foreground(cText)
	styleRevealAgent  = lipgloss.NewStyle().Foreground(cMauve)
	styleRevealMuted  = lipgloss.NewStyle().Foreground(cOverlay0)
)

// ── Bande 3 — constantes de la grille fixe ──────────────────────────────────

const (
	// modulesViewport est le nombre de modules visibles simultanément dans la
	// Bande 2 de l'étape 2b avant déclenchement de l'indicateur d'overflow.
	modulesViewport = 8
	// revealTagWidth est la largeur réservée aux étiquettes de la Bande 3,
	// pour que les trois valeurs soient alignées verticalement.
	revealTagWidth = 16
)

// revealTags sont les trois étiquettes de la Bande 3, dans l'ordre d'affichage.
var revealTags = [3]string{"À quoi ça sert", "Débloque", "Sans lui"}

// ── Update (étape 2b) ────────────────────────────────────────────────────────

// updateModules pilote l'étape 2b — navigation module par module dans la
// section ouverte via le drill-down. `←` remonte aux sections (1 seul niveau).
func (m wizardModel) updateModules(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	mods := m.sections[m.drillSection].group.Modules
	switch key.String() {
	case "ctrl+c", "q":
		m.canceled = true
		return m, tea.Quit
	case "up", "k":
		if m.modCursor > 0 {
			m.modCursor--
		}
	case "down", "j":
		if m.modCursor < len(mods)-1 {
			m.modCursor++
		}
	case "g", "home":
		m.modCursor = 0
	case "G", "end":
		m.modCursor = len(mods) - 1
	case " ":
		m = m.toggleModule(m.drillSection, m.modCursor)
	case "left", "backspace":
		// Remontée d'un seul niveau : retour à la liste des sections.
		m.step = stepSections
		m.cursor = m.drillSection
	}
	m = m.clampModScroll()
	return m, nil
}

// ── Module helpers (étape 2b) ───────────────────────────────────────────────

// toggleModule bascule la sélection d'un module isolé et resynchronise le
// compteur countOn de sa section parente.
func (m wizardModel) toggleModule(secIdx, modIdx int) wizardModel {
	mods := m.sections[secIdx].group.Modules
	key := mods[modIdx].Key()
	m.selected[key] = !m.selected[key]
	countOn := 0
	for _, mod := range mods {
		if m.selected[mod.Key()] {
			countOn++
		}
	}
	m.sections[secIdx].countOn = countOn
	return m
}

// clampModScroll maintient le curseur module dans le viewport visible de la
// Bande 2 en ajustant le défilement.
func (m wizardModel) clampModScroll() wizardModel {
	if m.modCursor < m.modScroll {
		m.modScroll = m.modCursor
	}
	if m.modCursor >= m.modScroll+modulesViewport {
		m.modScroll = m.modCursor - modulesViewport + 1
	}
	if m.modScroll < 0 {
		m.modScroll = 0
	}
	return m
}

// ── Bande 3 — panneau RÉVÉLATION ────────────────────────────────────────────
//
// Position FIXE en bas de l'écran. Le panneau est TOUJOURS rendu (même quand
// la pédagogie est vide) : il ne surgit jamais, ne se déplace jamais — seul
// son contenu change selon le curseur. Hauteur constante : un cadre + une
// ligne de titre + 3 lignes (une par étiquette).

// revealWidth calcule la largeur intérieure utile du panneau, dérivée de
// m.width — jamais codée en dur. Bornée pour rester lisible.
func (m wizardModel) revealWidth() int {
	w := m.width - 6 // marge gauche (2) + bordures+padding (4)
	if w < 40 {
		w = 40
	}
	if w > 110 {
		w = 110
	}
	return w
}

// revealPanel rend la Bande 3 pour une pédagogie donnée. title est le nom de
// l'élément sous le curseur (module ou section). Quand ped est vide, un texte
// d'attente atténué est affiché — le panneau garde la même hauteur.
func (m wizardModel) revealPanel(title string, ped installer.Pedagogy) string {
	inner := m.revealWidth()
	valWidth := inner - revealTagWidth
	if valWidth < 20 {
		valWidth = 20
	}

	var body strings.Builder

	// Ligne de titre du panneau.
	body.WriteString(styleRevealTag.Render("RÉVÉLATION") + "  " +
		styleRevealVal.Render(TruncateWords(title, valWidth)) + "\n")

	values := [3]string{ped.Why, ped.Unlocks, ped.Without}
	empty := ped.Why == "" && ped.Unlocks == "" && ped.Without == ""

	for i, tag := range revealTags {
		label := styleRevealTag.Render(padRight(tag, revealTagWidth))
		var val string
		switch {
		case empty:
			val = styleRevealMuted.Render("—")
		case values[i] == "":
			val = styleRevealMuted.Render("—")
		case i == 1:
			// « Débloque » : noms d'agents mis en valeur en cMauve.
			val = highlightAgents(TruncateWords(values[i], valWidth),
				styleRevealVal, styleRevealAgent)
		default:
			val = styleRevealVal.Render(TruncateWords(values[i], valWidth))
		}
		body.WriteString(label + val)
		if i < len(revealTags)-1 {
			body.WriteString("\n")
		}
	}

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(cSurface2).
		Padding(0, 1).
		Render(body.String())

	return lipgloss.NewStyle().MarginLeft(2).Render(panel)
}

// padRight complète s avec des espaces jusqu'à width runes (sans tronquer).
func padRight(s string, width int) string {
	n := width - len([]rune(s))
	if n <= 0 {
		return s
	}
	return s + strings.Repeat(" ", n)
}

// sectionReveal rend la Bande 3 pour une section : agrège la pédagogie de ses
// modules en une vue de section (le « Débloque » liste les premiers modules).
func (m wizardModel) sectionReveal(idx int) string {
	if idx < 0 || idx >= len(m.sections) {
		return m.revealPanel("—", installer.Pedagogy{})
	}
	sec := m.sections[idx]
	var names []string
	for _, mod := range sec.group.Modules {
		names = append(names, mod.Label())
	}
	ped := installer.Pedagogy{
		Why: fmt.Sprintf("Regroupe %s. « → » pour détailler module par module.",
			pluralize(sec.total, "module", "modules")),
		Unlocks: strings.Join(names, ", "),
		Without: fmt.Sprintf("%s sur %d dans cette section.",
			pluralize(sec.countOn, "module actif", "modules actifs"), sec.total),
	}
	return m.revealPanel(sec.group.Title, ped)
}

// ── View (étape 2b) ──────────────────────────────────────────────────────────

// viewModules — étape 2b. Drill-down : liste les modules de la section ouverte
// un par un, chacun reflété dans le panneau RÉVÉLATION via sa Pedagogy.
func (m wizardModel) viewModules() string {
	var b strings.Builder

	sec := m.sections[m.drillSection]
	mods := sec.group.Modules

	// ── Bande 1 — contexte : fil d'ariane unique fusionné (D1) ──────────
	b.WriteString("\n")
	b.WriteString("  " + m.header("Modules") + "\n")
	b.WriteString("  " + m.drillBreadcrumb(sec) + "\n")
	b.WriteString("  " + m.divider() + "\n\n")

	// ── Bande 2 — liste scrollable des modules ──────────────────────────
	end := m.modScroll + modulesViewport
	if end > len(mods) {
		end = len(mods)
	}
	for i := m.modScroll; i < end; i++ {
		mod := mods[i]
		isCursor := m.modCursor == i

		cur := "     "
		if isCursor {
			cur = "  " + styleCursorArrow.Render("▸") + "  "
		}

		var check string
		if m.selected[mod.Key()] {
			check = styleCheckOn.Render("●")
		} else {
			check = styleCheckOff.Render("○")
		}

		var label string
		if isCursor {
			label = styleModLabel.Render(mod.Label())
		} else {
			label = styleModLabelDim.Render(mod.Label())
		}

		b.WriteString(cur + check + "  " + label + "\n")
	}

	// Indicateur d'overflow.
	if rest := len(mods) - end; rest > 0 {
		b.WriteString("  " + styleOverflow.Render(
			fmt.Sprintf("     ⋯ %s de plus — ↓",
				pluralize(rest, "module", "modules"))) + "\n")
	}

	b.WriteString("\n")

	// ── Bande 3 — RÉVÉLATION (fixe, reflète le module sous le curseur) ─
	var ped installer.Pedagogy
	title := "—"
	if m.modCursor >= 0 && m.modCursor < len(mods) {
		ped = mods[m.modCursor].Pedagogy()
		title = mods[m.modCursor].Label()
	}
	b.WriteString(m.revealPanel(title, ped) + "\n\n")

	// ── Bande 4 — touches ──────────────────────────────────────────────
	b.WriteString("  " + renderHelpBar([]helpItem{
		{"↑↓", "naviguer"},
		{"space", "toggle"},
		{"←", "retour sections"},
		{"q", "annuler"},
	}) + "\n")

	return b.String()
}

// drillBreadcrumb rend le fil d'ariane UNIQUE de l'étape 2b (D1) : la section
// ouverte avec son compteur, suivie de la jauge à 3 points positionnée sur
// l'étape Modules — une seule ligne au lieu de deux empilées.
func (m wizardModel) drillBreadcrumb(sec sectionState) string {
	trail := styleCrumb.Render("Sections  ›  ") +
		styleCrumbHere.Render(sec.group.Title) + " " +
		styleCrumb.Render(fmt.Sprintf("(%d/%d)", sec.countOn, sec.total))
	gauge := styleCrumb.Render("─") + " " +
		styleCrumbHere.Render("●") + " " +
		styleCrumb.Render("─")
	return trail + "    " + gauge
}
