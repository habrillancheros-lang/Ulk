package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/izo/ulk/internal/backlog"
)

// backlogInfo is the faru-aware slice of the Snapshot: project doc-mode plus
// the parsed cards of docs/backlog/ when the project uses faru.
type backlogInfo struct {
	DocMode string         `json:"docMode"`
	Root    string         `json:"root"`
	Counts  map[string]int `json:"counts"`
	Open    []backlog.Card `json:"open"`
	Total   int            `json:"total"`
}

// backlogStatusOrder fixes the counter display order.
var backlogStatusOrder = []string{"todo", "wip", "blocked", "defer", "done", "cancelled"}

// loadBacklog builds the backlogInfo from the current working directory.
func loadBacklog() *backlogInfo {
	cwd, err := os.Getwd()
	if err != nil {
		return nil
	}
	return loadBacklogFrom(cwd)
}

// loadBacklogFrom resolves the project root from start, detects the doc-mode
// and parses the cards in faru/coexist modes.
func loadBacklogFrom(start string) *backlogInfo {
	root := backlog.FindProjectRoot(start)
	if root == "" {
		return &backlogInfo{DocMode: backlog.ModeObsidian}
	}
	info := &backlogInfo{DocMode: backlog.DetectDocMode(root), Root: root}
	if info.DocMode == backlog.ModeObsidian {
		return info
	}
	cards, err := backlog.LoadCards(filepath.Join(root, "docs", "backlog"))
	if err != nil || len(cards) == 0 {
		return info
	}
	info.Total = len(cards)
	info.Counts = backlog.CountByStatus(cards)
	info.Open = backlog.OpenCards(cards)
	return info
}

var backlogPrioStyles = map[string]lipgloss.Style{
	"critical": lipgloss.NewStyle().Foreground(cRed).Bold(true),
	"high":     lipgloss.NewStyle().Foreground(cPeach),
	"medium":   lipgloss.NewStyle().Foreground(cYellow),
	"low":      lipgloss.NewStyle().Foreground(cOverlay),
}

var backlogStatusStyles = map[string]lipgloss.Style{
	"todo":      lipgloss.NewStyle().Foreground(cBlue),
	"wip":       lipgloss.NewStyle().Foreground(cMauve).Bold(true),
	"blocked":   lipgloss.NewStyle().Foreground(cRed),
	"defer":     lipgloss.NewStyle().Foreground(cOverlay),
	"done":      lipgloss.NewStyle().Foreground(cGreen),
	"cancelled": lipgloss.NewStyle().Foreground(cOverlay),
}

func backlogPrioStyle(p string) lipgloss.Style {
	if s, ok := backlogPrioStyles[p]; ok {
		return s
	}
	return styleMuted
}

func backlogStatusStyle(s string) lipgloss.Style {
	if st, ok := backlogStatusStyles[s]; ok {
		return st
	}
	return styleMuted
}

func renderBacklog(snap *Snapshot) string {
	var b strings.Builder
	info := snap.Backlog

	if info == nil || info.DocMode == backlog.ModeObsidian {
		b.WriteString(styleTitle.Render("  Backlog"))
		b.WriteString("\n")
		b.WriteString(styleMuted.Render("  mode obsidian — voir docs/todo.md\n"))
		return b.String()
	}

	b.WriteString(styleTitle.Render(fmt.Sprintf("  Backlog — %d cartes (%s)", info.Total, info.DocMode)))
	b.WriteString("\n")

	if info.Total == 0 {
		b.WriteString(styleMuted.Render("  docs/backlog/ vide — créez une carte avec faru.\n"))
		return b.String()
	}

	// Counters per status, fixed order.
	var parts []string
	for _, st := range backlogStatusOrder {
		if n := info.Counts[st]; n > 0 {
			parts = append(parts, backlogStatusStyle(st).Render(fmt.Sprintf("%s %d", st, n)))
		}
	}
	b.WriteString("  " + strings.Join(parts, styleMuted.Render("  ·  ")) + "\n\n")

	if len(info.Open) == 0 {
		b.WriteString(styleMuted.Render("  Aucune carte ouverte — backlog à jour.\n"))
		return b.String()
	}

	b.WriteString(styleMuted.Render(fmt.Sprintf("  — %d ouvertes (priorité puis date)", len(info.Open))) + "\n")
	for _, c := range info.Open {
		title := c.Title
		if title == "" {
			title = c.Dir
		}
		b.WriteString(fmt.Sprintf("  %s  %s  %s  %s\n",
			backlogStatusStyle(c.Status).Width(9).Render(c.Status),
			backlogPrioStyle(c.Priority).Width(9).Render(c.Priority),
			styleMuted.Render(fmt.Sprintf("%-9s", c.Type)),
			lipgloss.NewStyle().Foreground(cText).Render(truncateTitle(title, 64)),
		))
	}
	return b.String()
}

// truncateTitle cuts at the last whole word before max runes (word-safe, like
// tui.TruncateWords — duplicated locally to keep the dashboard import graph flat).
func truncateTitle(s string, max int) string {
	r := []rune(s)
	if max <= 0 || len(r) <= max {
		return s
	}
	cut := -1
	for i := 0; i < max; i++ {
		if r[i] == ' ' {
			cut = i
		}
	}
	if cut <= 0 {
		if max == 1 {
			return "…"
		}
		return string(r[:max-1]) + "…"
	}
	return strings.TrimRight(string(r[:cut]), " ") + "…"
}
