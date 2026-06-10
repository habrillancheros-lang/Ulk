package dashboard

import (
	"fmt"
	"strings"
)

func renderModules(snap *Snapshot, cursor int) string {
	var b strings.Builder
	enabled := sortedKeys(snap.Status.Modules, true)
	disabled := sortedKeys(snap.Status.Modules, false)

	b.WriteString(styleTitle.Render(fmt.Sprintf("  Modules — %d enabled / %d disabled", len(enabled), len(disabled))))
	b.WriteString("\n")

	for i, k := range enabled {
		prefix := "  "
		if i == cursor {
			prefix = styleCursor.Render(">") + " "
		}
		b.WriteString(fmt.Sprintf("%s%s  %s  %s\n",
			prefix,
			styleOK.Render("✓"),
			styleKey.Render(k),
			styleMono.Render("./install.sh --with-"+k),
		))
	}
	if len(enabled) > 0 && len(disabled) > 0 {
		b.WriteString(styleMuted.Render("  ─────────────────────────────────\n"))
	}
	for i, k := range disabled {
		idx := len(enabled) + i
		prefix := "  "
		if idx == cursor {
			prefix = styleCursor.Render(">") + " "
		}
		b.WriteString(fmt.Sprintf("%s%s  %s  %s\n",
			prefix,
			styleMuted.Render("○"),
			styleMuted.Render(fmt.Sprintf("%-24s", k)),
			styleMuted.Render("./install.sh --with-"+k),
		))
	}
	return b.String()
}

func sortedKeys(m map[string]bool, enabled bool) []string {
	var keys []string
	for k, v := range m {
		if v == enabled {
			keys = append(keys, k)
		}
	}
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] > keys[j] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}
