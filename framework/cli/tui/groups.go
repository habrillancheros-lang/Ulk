package tui

import (
	"github.com/izo/ulk/internal/installer"
)

// groups.go — regroupement des modules du catalogue par section. Partagé par
// le wizard (étapes 2a/2b) et par la sortie --no-tui / dry-run (cmd/install).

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

// ModuleGroup is one wizard section: a titled slice of catalog modules.
type ModuleGroup struct {
	Title   string
	Modules []installer.Installable
}

// BuildGroups groups installer.All by category, in the canonical wizard order.
func BuildGroups() []ModuleGroup {
	byCategory := map[string][]installer.Installable{}
	for _, m := range installer.All {
		cat := m.Category()
		if cat == "" {
			cat = "tools"
		}
		byCategory[cat] = append(byCategory[cat], m)
	}
	var groups []ModuleGroup
	for _, cat := range categoryOrder {
		mods := byCategory[cat]
		if len(mods) == 0 {
			continue
		}
		label, ok := categoryLabels[cat]
		if !ok {
			label = cat
		}
		groups = append(groups, ModuleGroup{Title: label, Modules: mods})
	}
	return groups
}
