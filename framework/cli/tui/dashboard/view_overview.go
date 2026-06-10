package dashboard

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderOverview(snap *Snapshot, cache updateCache) string {
	var b strings.Builder

	versionLabel := snap.Status.Version
	if u := cache.Ulk; u != nil && u.HasUpdate {
		versionLabel += styleUpdateBadge.Render(fmt.Sprintf(" ↑ %s", u.Latest))
	}

	cards := []struct {
		label string
		value string
		color lipgloss.Color
	}{
		{"Agents", fmt.Sprintf("%d", snap.Status.Agents), cBlue},
		{"Skills", fmt.Sprintf("%d", snap.Status.Skills), cMauve},
		{"Commands", fmt.Sprintf("%d", snap.Status.Commands), cTeal},
		{"Version", versionLabel, cGreen},
	}

	var cardRow []string
	for _, c := range cards {
		card := styleStat.Copy().BorderForeground(c.color).Render(
			lipgloss.NewStyle().Foreground(c.color).Bold(true).Render(c.value) + "\n" +
				styleMuted.Render(c.label),
		)
		cardRow = append(cardRow, card)
	}
	b.WriteString("  ")
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, cardRow...))
	b.WriteString("\n\n")

	if snap.Doctor != nil {
		b.WriteString(styleTitle.Render("  System Health"))
		d := snap.Doctor
		b.WriteString(fmt.Sprintf("  %s %d pass  %s %d fail",
			styleOK.Render("✓"), d.Pass,
			styleFail.Render("✗"), d.Fail,
		))
		if d.Fixed > 0 {
			b.WriteString(fmt.Sprintf("  ~ %d fixed", d.Fixed))
		}
		b.WriteString("\n")
		for _, issue := range d.Issues {
			icon := styleFail.Render("!")
			if issue.WasFixed {
				icon = styleOK.Render("✓")
			}
			b.WriteString(fmt.Sprintf("  %s  %s\n", icon, issue.Label))
			if issue.Hint != "" {
				b.WriteString(styleMuted.Render(fmt.Sprintf("      %s\n", issue.Hint)))
			}
		}
		b.WriteString("\n")
	} else {
		b.WriteString(styleMuted.Render("  Press r to refresh and run doctor check.\n\n"))
	}

	b.WriteString(styleMuted.Render(fmt.Sprintf("  Loaded %s", snap.LoadedAt.Format("15:04:05"))))
	return b.String()
}
