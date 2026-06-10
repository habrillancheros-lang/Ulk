package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func renderSkills(snap *Snapshot, cursor int, query string) string {
	skills := snap.Skills
	if query != "" {
		skills = filteredSkills(skills, query)
	}
	var b strings.Builder
	title := fmt.Sprintf("  Skills — %d installed  (d = delete)", len(snap.Skills))
	if query != "" {
		title = fmt.Sprintf("  Skills — %d/%d  (d = delete)", len(skills), len(snap.Skills))
	}
	b.WriteString(styleTitle.Render(title))
	b.WriteString("\n")

	if len(skills) == 0 {
		b.WriteString(styleMuted.Render("  No results.\n"))
		return b.String()
	}
	for i, name := range skills {
		prefix := "  "
		if i == cursor {
			prefix = styleCursor.Render(">") + " "
		}
		b.WriteString(fmt.Sprintf("%s%s  %s\n", prefix, styleOK.Render("✓"), styleKey.Render(name)))
	}
	return b.String()
}

func listSkills(claudeDir string) []string {
	entries, err := os.ReadDir(filepath.Join(claudeDir, "skills"))
	if err != nil {
		return nil
	}
	var skills []string
	for _, e := range entries {
		if e.IsDir() {
			skills = append(skills, e.Name())
		}
	}
	return skills
}

func filteredSkills(skills []string, query string) []string {
	if query == "" {
		return skills
	}
	q := strings.ToLower(query)
	var out []string
	for _, s := range skills {
		if strings.Contains(strings.ToLower(s), q) {
			out = append(out, s)
		}
	}
	return out
}

func deleteSkill(claudeDir, name string) tea.Cmd {
	return func() tea.Msg {
		path := filepath.Join(claudeDir, "skills", name)
		err := os.RemoveAll(path)
		return actionDoneMsg{err: err}
	}
}
