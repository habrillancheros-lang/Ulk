package dashboard

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func renderAgents(snap *Snapshot, cursor, height int, query string) string {
	agents := snap.Agents
	if query != "" {
		agents = filteredAgents(agents, query)
	}
	var b strings.Builder

	if len(agents) == 0 {
		b.WriteString(styleTitle.Render("  Agents"))
		b.WriteString("\n")
		b.WriteString(styleMuted.Render("  Registry not found. Set ULK_REPO or run:\n"))
		b.WriteString(styleMono.Render("    node framework/cheatheet/generate-registry.cjs\n"))
		return b.String()
	}

	title := fmt.Sprintf("  Agents — %d  (↑↓ scroll · c copy invocation)", len(snap.Agents))
	if query != "" {
		title = fmt.Sprintf("  Agents — %d/%d  (↑↓ scroll · c copy invocation)", len(agents), len(snap.Agents))
	}
	b.WriteString(styleTitle.Render(title))
	b.WriteString("\n")

	pageSize := height - 8
	if pageSize < 5 {
		pageSize = 5
	}
	start := cursor - pageSize/2
	if start < 0 {
		start = 0
	}
	end := start + pageSize
	if end > len(agents) {
		end = len(agents)
		start = end - pageSize
		if start < 0 {
			start = 0
		}
	}

	if start > 0 {
		b.WriteString(styleMuted.Render(fmt.Sprintf("  … %d above\n", start)))
	}

	prevCat := ""
	for i := start; i < end; i++ {
		a := agents[i]
		if a.Category != prevCat {
			if prevCat != "" {
				b.WriteString("\n")
			}
			b.WriteString(styleMuted.Render(fmt.Sprintf("  — %s\n", a.Category)))
			prevCat = a.Category
		}
		prefix := "  "
		if i == cursor {
			prefix = styleCursor.Render(">") + " "
		}
		numName := fmt.Sprintf("%s:%s", a.Number, a.Name)
		inv := a.Invocation
		if len(inv) > 46 {
			inv = inv[:43] + "…"
		}
		b.WriteString(fmt.Sprintf("%s%s  %s  %s\n",
			prefix,
			lipgloss.NewStyle().Foreground(cText).Width(22).Render(numName),
			lipgloss.NewStyle().Foreground(agentModelColor(a.Model)).Width(7).Render(a.Model),
			styleMuted.Render(inv),
		))
	}

	if end < len(agents) {
		b.WriteString(styleMuted.Render(fmt.Sprintf("\n  … %d more (↓)\n", len(agents)-end)))
	}
	return b.String()
}

func agentModelColor(model string) lipgloss.Color {
	switch model {
	case "opus":
		return cMauve
	case "haiku":
		return cGreen
	default:
		return cBlue
	}
}

func filteredAgents(agents []agentEntry, query string) []agentEntry {
	if query == "" {
		return agents
	}
	q := strings.ToLower(query)
	var out []agentEntry
	for _, a := range agents {
		text := strings.ToLower(a.Name + " " + a.Description + " " + a.Invocation + " " + a.Category)
		if strings.Contains(text, q) {
			out = append(out, a)
		}
	}
	return out
}

func copyToClipboard(text string) tea.Cmd {
	return func() tea.Msg {
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("pbcopy")
		case "windows":
			cmd = exec.Command("clip")
		default:
			if _, err := exec.LookPath("xclip"); err == nil {
				cmd = exec.Command("xclip", "-selection", "clipboard")
			} else if _, err := exec.LookPath("xsel"); err == nil {
				cmd = exec.Command("xsel", "--clipboard", "--input")
			}
		}
		if cmd == nil {
			return nil
		}
		cmd.Stdin = strings.NewReader(text)
		_ = cmd.Run()
		return nil
	}
}

func loadAgents() []agentEntry {
	registryPath := findRegistryPath()
	if registryPath == "" {
		return nil
	}
	data, err := os.ReadFile(registryPath)
	if err != nil {
		return nil
	}
	var raw struct {
		Agents []struct {
			Name        string `json:"name"`
			File        string `json:"file"`
			Category    string `json:"category"`
			Model       string `json:"model"`
			Description string `json:"description"`
			Invocation  string `json:"invocation"`
		} `json:"agents"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	entries := make([]agentEntry, 0, len(raw.Agents))
	for _, a := range raw.Agents {
		entries = append(entries, agentEntry{
			Number:      extractAgentNumber(a.File),
			Name:        a.Name,
			Category:    a.Category,
			Model:       a.Model,
			Description: a.Description,
			Invocation:  a.Invocation,
		})
	}
	return entries
}

func findRegistryPath() string {
	candidates := []string{}
	if repo := os.Getenv("ULK_REPO"); repo != "" {
		candidates = append(candidates, filepath.Join(repo, "framework", "agents", "registry.json"))
	}
	home, _ := os.UserHomeDir()
	// ~/.ulk/source-path written by install.sh — most reliable pointer to the repo
	if data, err := os.ReadFile(filepath.Join(home, ".ulk", "source-path")); err == nil {
		repo := strings.TrimSpace(string(data))
		if repo != "" {
			candidates = append(candidates, filepath.Join(repo, "framework", "agents", "registry.json"))
		}
	}
	candidates = append(candidates, filepath.Join(home, ".ulk", "repo", "framework", "agents", "registry.json"))
	if ulkPath, err := exec.LookPath("ulk"); err == nil {
		// ulk binary is typically at <repo>/bin/ulk or <repo>/framework/cli/bin/ulk
		// walk up looking for framework/agents/registry.json
		dir := filepath.Dir(ulkPath)
		for i := 0; i < 4; i++ {
			p := filepath.Join(dir, "framework", "agents", "registry.json")
			candidates = append(candidates, p)
			dir = filepath.Dir(dir)
		}
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func extractAgentNumber(file string) string {
	base := filepath.Base(file)
	parts := strings.SplitN(base, "-", 2)
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}
