package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/installer"
)

// ── ulk Design System palette (docs/DESIGN.md — dark terminal adaptation) ────

var (
	cMauve    = lipgloss.Color("#74ADE8") // Primary Blue — brand accent
	cGreen    = lipgloss.Color("#A1C181") // Syntax Green — on/success
	cYellow   = lipgloss.Color("#DEC184") // Syntax Yellow — partial/warning
	cPeach    = lipgloss.Color("#BF956A") //nolint:unused // Syntax Brown
	cBlue     = lipgloss.Color("#3B5FA8") //nolint:unused // Primary Interactive
	cText     = lipgloss.Color("#DADDE2") // Neutral 80 — primary text
	cSubtext0 = lipgloss.Color("#ACB2BE") // Neutral 60 — secondary text
	cOverlay0 = lipgloss.Color("#A9AFBC") // Neutral 40 — muted/inactive
	cSurface2 = lipgloss.Color("#A9AFBC") // Neutral 40 — counts, divider text
	cSurface1 = lipgloss.Color("#464B57") // Interactive Secondary — kbd bg
	cSurface0 = lipgloss.Color("#2F343E") // Interactive Foreground — cmd bg
	cBase     = lipgloss.Color("#1e1e2e") //nolint:unused
	cMantle   = lipgloss.Color("#181825") //nolint:unused
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	// Shared
	styleCursorArrow = lipgloss.NewStyle().Foreground(cMauve).Bold(true)
	styleCheckOn     = lipgloss.NewStyle().Foreground(cGreen)
	styleCheckOff    = lipgloss.NewStyle().Foreground(cSubtext0)
	styleCheckPart   = lipgloss.NewStyle().Foreground(cYellow)
	styleSubtext     = lipgloss.NewStyle().Foreground(cOverlay0)
	styleCountVal    = lipgloss.NewStyle().Foreground(cGreen)
	styleDivider     = lipgloss.NewStyle().Foreground(cSurface1)

	// Help bar
	styleHelpKey  = lipgloss.NewStyle().Foreground(cText).Background(cSurface1).PaddingLeft(1).PaddingRight(1).Bold(true)
	styleHelpDesc = lipgloss.NewStyle().Foreground(cSubtext0)

	// Header
	styleStepTitle = lipgloss.NewStyle().Foreground(cOverlay0)
	styleStepName  = lipgloss.NewStyle().Foreground(cMauve).Bold(true)

	// Profile step
	styleProfTitle = lipgloss.NewStyle().Bold(true).Foreground(cText)
	styleProfLabel = lipgloss.NewStyle().Foreground(cText).Bold(true).Width(10)
	styleProfDesc  = lipgloss.NewStyle().Foreground(cOverlay0)

	// Sections step
	styleSecLabel    = lipgloss.NewStyle().Foreground(cText).Bold(true)
	styleSecLabelDim = lipgloss.NewStyle().Foreground(cOverlay0)
	styleSecCount    = lipgloss.NewStyle().Foreground(cSurface2)

	// Confirm step
	styleConfirmTitle   = lipgloss.NewStyle().Bold(true).Foreground(cGreen)
	styleConfirmSection = lipgloss.NewStyle().Foreground(cMauve)
	styleConfirmDim     = lipgloss.NewStyle().Foreground(cOverlay0)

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

// ── Steps ─────────────────────────────────────────────────────────────────────

type wizardStep int

const (
	stepProfile  wizardStep = iota
	stepSections            // étape 2a — coche de sections entières (Avancé)
	stepModules             // étape 2b — drill-down module par module (Avancé)
	stepConfirm
)

type profileChoice int

const (
	profileRapide profileChoice = iota
	profileAvance
)

// ── Section state ─────────────────────────────────────────────────────────────

type sectionState struct {
	group   moduleGroup
	countOn int
	total   int
}

// ── Category ordering ─────────────────────────────────────────────────────────

var categoryOrder = []string{"skills", "infra", "skills-opt", "hooks", "tools", "clis", "rules"}

var categoryLabels = map[string]string{
	"skills":     "Skills — activées par défaut",
	"infra":      "Infrastructure",
	"skills-opt": "Skills opt-in",
	"hooks":      "Hooks",
	"tools":      "Outils externes",
	"clis":       "Bundles CLI",
	"rules":      "Règles qualité (path-scoped)",
}

type moduleGroup struct {
	title   string
	modules []installer.Installable
}

func buildGroups() []moduleGroup {
	byCategory := map[string][]installer.Installable{}
	for _, m := range installer.All {
		cat := m.Category()
		if cat == "" {
			cat = "tools"
		}
		byCategory[cat] = append(byCategory[cat], m)
	}
	var groups []moduleGroup
	for _, cat := range categoryOrder {
		mods := byCategory[cat]
		if len(mods) == 0 {
			continue
		}
		label, ok := categoryLabels[cat]
		if !ok {
			label = cat
		}
		groups = append(groups, moduleGroup{title: label, modules: mods})
	}
	return groups
}

// ── Model ─────────────────────────────────────────────────────────────────────

// WizardResult is returned when the user confirms.
type WizardResult struct {
	Modules  map[string]bool
	Canceled bool
}

type wizardModel struct {
	step     wizardStep
	profile  profileChoice
	sections []sectionState
	selected map[string]bool
	cursor   int
	width    int
	height   int
	defaults int // count of default-enabled modules
	done     bool
	canceled bool

	// Drill-down (étape 2b)
	drillSection int // index dans m.sections de la section ouverte
	modCursor    int // curseur module dans la section ouverte
	modScroll    int // premier module visible (défilement Bande 2)
}

func newWizardModel(overrides map[string]bool) wizardModel {
	groups := buildGroups()

	sel := make(map[string]bool, len(installer.All))
	defaults := 0
	for _, m := range installer.All {
		if v, ok := overrides[m.Key()]; ok {
			sel[m.Key()] = v
		} else {
			sel[m.Key()] = m.EnabledByDefault()
		}
		if m.EnabledByDefault() {
			defaults++
		}
	}

	sections := make([]sectionState, len(groups))
	for i, grp := range groups {
		countOn := 0
		for _, m := range grp.modules {
			if sel[m.Key()] {
				countOn++
			}
		}
		sections[i] = sectionState{group: grp, countOn: countOn, total: len(grp.modules)}
	}

	return wizardModel{
		step:     stepProfile,
		profile:  profileRapide,
		sections: sections,
		selected: sel,
		width:    80,
		defaults: defaults,
	}
}

func (m wizardModel) Init() tea.Cmd { return nil }

func (m wizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		switch m.step {
		case stepProfile:
			return m.updateProfile(msg)
		case stepSections:
			return m.updateSections(msg)
		case stepModules:
			return m.updateModules(msg)
		case stepConfirm:
			return m.updateConfirm(msg)
		}
	}
	return m, nil
}

func (m wizardModel) updateProfile(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c", "q":
		m.canceled = true
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < 1 {
			m.cursor++
		}
	case "enter", " ":
		m.profile = profileChoice(m.cursor)
		m.cursor = 0
		if m.profile == profileRapide {
			m.step = stepConfirm
		} else {
			m.step = stepSections
		}
	}
	return m, nil
}

func (m wizardModel) updateSections(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c", "q":
		m.canceled = true
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.sections)-1 {
			m.cursor++
		}
	case "g", "home":
		m.cursor = 0
	case "G", "end":
		m.cursor = len(m.sections) - 1
	case " ":
		m = m.toggleSection(m.cursor)
	case "a":
		m = m.toggleAllSections()
	case "enter", "tab":
		m.step = stepConfirm
		m.cursor = 0
	case "right":
		// Drill-down dans la section sous le curseur. Réservé au profil Avancé :
		// le profil Rapide ne descend jamais au niveau module.
		if m.profile == profileAvance && m.cursor < len(m.sections) {
			if len(m.sections[m.cursor].group.modules) > 0 {
				m.drillSection = m.cursor
				m.modCursor = 0
				m.modScroll = 0
				m.step = stepModules
			}
		}
	case "left", "backspace":
		m.step = stepProfile
		m.cursor = int(m.profile)
	}
	return m, nil
}

// updateModules pilote l'étape 2b — navigation module par module dans la
// section ouverte via le drill-down. `←` remonte aux sections (1 seul niveau).
func (m wizardModel) updateModules(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	mods := m.sections[m.drillSection].group.modules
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

func (m wizardModel) updateConfirm(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c", "q":
		m.canceled = true
		return m, tea.Quit
	case "enter":
		m.done = true
		return m, tea.Quit
	case "left", "backspace":
		m.cursor = 0
		if m.profile == profileAvance {
			m.step = stepSections
		} else {
			m.step = stepProfile
		}
	}
	return m, nil
}

// ── Section helpers ───────────────────────────────────────────────────────────

func (m wizardModel) toggleSection(idx int) wizardModel {
	sec := m.sections[idx]
	// partial or all-off → select all; all-on → deselect all
	newState := sec.countOn < sec.total
	countOn := 0
	for _, mod := range sec.group.modules {
		m.selected[mod.Key()] = newState
		if newState {
			countOn++
		}
	}
	m.sections[idx].countOn = countOn
	return m
}

func (m wizardModel) toggleAllSections() wizardModel {
	anyOff := false
	for _, sec := range m.sections {
		if sec.countOn < sec.total {
			anyOff = true
			break
		}
	}
	for i, sec := range m.sections {
		countOn := 0
		for _, mod := range sec.group.modules {
			m.selected[mod.Key()] = anyOff
			if anyOff {
				countOn++
			}
		}
		m.sections[i].countOn = countOn
	}
	return m
}

func (m wizardModel) totalSelected() int {
	n := 0
	for _, v := range m.selected {
		if v {
			n++
		}
	}
	return n
}

// ── Module helpers (étape 2b) ───────────────────────────────────────────────

// toggleModule bascule la sélection d'un module isolé et resynchronise le
// compteur countOn de sa section parente.
func (m wizardModel) toggleModule(secIdx, modIdx int) wizardModel {
	mods := m.sections[secIdx].group.modules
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

// ── View ──────────────────────────────────────────────────────────────────────

func (m wizardModel) View() string {
	switch m.step {
	case stepProfile:
		return m.viewProfile()
	case stepSections:
		return m.viewSections()
	case stepModules:
		return m.viewModules()
	case stepConfirm:
		return m.viewConfirm()
	}
	return ""
}

// ── Bande 1 — fil d'ariane + jauge ──────────────────────────────────────────

// breadcrumb rend le fil d'ariane des étapes Avancé avec une jauge à 3 points.
// L'étape courante est mise en valeur (cMauve) ; les autres sont atténuées.
// here ∈ {1,2,3} désigne respectivement Sections, Modules, Confirmation.
func (m wizardModel) breadcrumb(here int) string {
	steps := []string{"Sections", "Modules", "Confirmation"}
	var crumbs, gauge []string
	for i, label := range steps {
		if i+1 == here {
			crumbs = append(crumbs, styleCrumbHere.Render(label))
			gauge = append(gauge, styleCrumbHere.Render("●"))
		} else {
			crumbs = append(crumbs, styleCrumb.Render(label))
			gauge = append(gauge, styleCrumb.Render("─"))
		}
	}
	trail := strings.Join(crumbs, styleCrumb.Render("  ›  "))
	dots := strings.Join(gauge, styleCrumb.Render(" "))
	return trail + "    " + dots
}

func (m wizardModel) header(stepLabel string) string {
	return styleStepTitle.Render("ulk  /  ") + styleStepName.Render(stepLabel)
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
		styleRevealVal.Render(truncateRunes(title, valWidth)) + "\n")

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
			val = highlightAgents(truncateRunes(values[i], valWidth),
				styleRevealVal, styleRevealAgent)
		default:
			val = styleRevealVal.Render(truncateRunes(values[i], valWidth))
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

func (m wizardModel) divider() string {
	w := m.width - 4
	if w < 40 {
		w = 40
	}
	return styleDivider.Render(strings.Repeat("─", w))
}

func (m wizardModel) viewProfile() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString("  " + m.header("Mode d'installation") + "\n")
	b.WriteString("  " + m.divider() + "\n\n")

	b.WriteString("  " + styleProfTitle.Render("Comment souhaitez-vous installer ?") + "\n\n")

	opts := []struct{ label, desc string }{
		{"Rapide", fmt.Sprintf("modules recommandés · %d activés par défaut", m.defaults)},
		{"Avancé", "personnaliser section par section"},
	}

	for i, opt := range opts {
		arrow := "     "
		if m.cursor == i {
			arrow = "  " + styleCursorArrow.Render("▸") + "  "
		}
		var check string
		if m.cursor == i {
			check = styleCheckOn.Render("●")
		} else {
			check = styleCheckOff.Render("○")
		}
		label := styleProfLabel.Render(opt.label)
		desc := styleProfDesc.Render(opt.desc)
		b.WriteString(arrow + check + "  " + label + desc + "\n")
	}

	b.WriteString("\n\n")
	b.WriteString("  " + renderHelpBar([]helpItem{
		{"↑↓", "naviguer"},
		{"enter", "choisir"},
		{"q", "annuler"},
	}) + "\n")

	return b.String()
}

// viewSections — étape 2a. Grille à 4 bandes : contexte / liste de sections /
// panneau RÉVÉLATION (reflète la section sous le curseur) / touches.
func (m wizardModel) viewSections() string {
	var b strings.Builder

	total := m.totalSelected()
	counter := styleSubtext.Render(fmt.Sprintf("%s / %d sélectionnés",
		styleCountVal.Render(fmt.Sprintf("%d", total)),
		len(installer.All),
	))

	// ── Bande 1 — contexte ──────────────────────────────────────────────
	b.WriteString("\n")
	b.WriteString("  " + m.header("Modules") + "\n")
	b.WriteString("  " + m.breadcrumb(1) + "\n")
	b.WriteString("  " + m.divider() + "\n\n")

	// ── Bande 2 — liste des sections ────────────────────────────────────
	w := m.width
	if w < 60 {
		w = 60
	}

	for i, sec := range m.sections {
		isCursor := m.cursor == i

		cur := "     "
		if isCursor {
			cur = "  " + styleCursorArrow.Render("▸") + "  "
		}

		var check string
		switch {
		case sec.countOn == sec.total:
			check = styleCheckOn.Render("●")
		case sec.countOn > 0:
			check = styleCheckPart.Render("◐")
		default:
			check = styleCheckOff.Render("○")
		}

		var label string
		if isCursor {
			label = styleSecLabel.Render(sec.group.title)
		} else {
			label = styleSecLabelDim.Render(sec.group.title)
		}

		countStyle := styleSecCount
		if isCursor {
			countStyle = lipgloss.NewStyle().Foreground(cSubtext0)
		}
		count := countStyle.Render(fmt.Sprintf("%d/%d", sec.countOn, sec.total))

		prefix := cur + check + "  " + label
		prefixW := lipgloss.Width(prefix)
		countW := lipgloss.Width(count)
		gap := w - prefixW - countW - 2
		if gap < 2 {
			gap = 2
		}

		b.WriteString(prefix + strings.Repeat(" ", gap) + count + "\n")
	}

	b.WriteString("\n")
	b.WriteString("  " + counter + "\n\n")

	// ── Bande 3 — RÉVÉLATION (fixe, reflète la section sous le curseur) ─
	b.WriteString(m.sectionReveal(m.cursor) + "\n\n")

	// ── Bande 4 — touches ──────────────────────────────────────────────
	b.WriteString("  " + renderHelpBar([]helpItem{
		{"↑↓", "naviguer"},
		{"space", "toggle"},
		{"→", "détailler"},
		{"a", "tout"},
		{"enter", "confirmer"},
		{"←", "retour"},
	}) + "\n")

	return b.String()
}

// sectionReveal rend la Bande 3 pour une section : agrège la pédagogie de ses
// modules en une vue de section (le « Débloque » liste les premiers modules).
func (m wizardModel) sectionReveal(idx int) string {
	if idx < 0 || idx >= len(m.sections) {
		return m.revealPanel("—", installer.Pedagogy{})
	}
	sec := m.sections[idx]
	var names []string
	for _, mod := range sec.group.modules {
		names = append(names, mod.Label())
	}
	ped := installer.Pedagogy{
		Why: fmt.Sprintf("Regroupe %d module(s). « → » pour détailler module par module.",
			sec.total),
		Unlocks: strings.Join(names, ", "),
		Without: fmt.Sprintf("%d module(s) actif(s) sur %d dans cette section.",
			sec.countOn, sec.total),
	}
	return m.revealPanel(sec.group.title, ped)
}

// viewModules — étape 2b. Drill-down : liste les modules de la section ouverte
// un par un, chacun reflété dans le panneau RÉVÉLATION via sa Pedagogy.
func (m wizardModel) viewModules() string {
	var b strings.Builder

	sec := m.sections[m.drillSection]
	mods := sec.group.modules

	// ── Bande 1 — contexte ──────────────────────────────────────────────
	b.WriteString("\n")
	b.WriteString("  " + m.header("Modules") + "\n")
	b.WriteString("  " + styleCrumb.Render("Sections  ›  ") +
		styleCrumbHere.Render(sec.group.title) + "\n")
	b.WriteString("  " + m.breadcrumb(2) + "\n")
	b.WriteString("  " + m.divider() + "\n\n")

	// ── Bande 2 — liste scrollable des modules ──────────────────────────
	w := m.width
	if w < 60 {
		w = 60
	}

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
			fmt.Sprintf("     ⋯ %d module(s) de plus — ↓", rest)) + "\n")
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

func (m wizardModel) viewConfirm() string {
	var b strings.Builder

	total := m.totalSelected()

	b.WriteString("\n")
	b.WriteString("  " + m.header("Confirmation") + "\n")
	b.WriteString("  " + m.divider() + "\n\n")

	b.WriteString("  " + styleCheckOn.Render("✓") + "  " +
		styleConfirmTitle.Render(fmt.Sprintf("%d modules sélectionnés", total)) + "\n\n")

	var parts []string
	for _, sec := range m.sections {
		if sec.countOn > 0 {
			parts = append(parts,
				styleConfirmSection.Render(sec.group.title)+
					styleConfirmDim.Render(fmt.Sprintf(" (%d)", sec.countOn)),
			)
		}
	}
	if len(parts) > 0 {
		b.WriteString("  " + strings.Join(parts, styleConfirmDim.Render("  ·  ")) + "\n")
	}

	b.WriteString("\n\n")
	b.WriteString("  " + renderHelpBar([]helpItem{
		{"enter", "installer"},
		{"←", "retour"},
		{"q", "annuler"},
	}) + "\n")

	return b.String()
}

// ── Help bar ──────────────────────────────────────────────────────────────────

type helpItem struct{ key, desc string }

func renderHelpBar(items []helpItem) string {
	var parts []string
	for _, it := range items {
		parts = append(parts, styleHelpKey.Render(it.key)+" "+styleHelpDesc.Render(it.desc))
	}
	return strings.Join(parts, "   ")
}

// ── Public API ────────────────────────────────────────────────────────────────

// RunWizard launches the interactive step-by-step installer TUI.
func RunWizard(defaults map[string]bool) (*WizardResult, error) {
	m := newWizardModel(defaults)
	p := tea.NewProgram(m)
	final, err := p.Run()
	if err != nil {
		return nil, err
	}
	result := final.(wizardModel)
	return &WizardResult{
		Modules:  result.selected,
		Canceled: result.canceled,
	}, nil
}
