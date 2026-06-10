package dashboard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func renderMCPs(snap *Snapshot) string {
	var b strings.Builder
	b.WriteString(styleTitle.Render(fmt.Sprintf("  MCPs — %d configured", len(snap.MCPs))))
	b.WriteString("\n")

	if len(snap.MCPs) == 0 {
		b.WriteString(styleMuted.Render("  No MCPs configured. Run: claude mcp add <name> <url>\n"))
		return b.String()
	}
	for _, m := range snap.MCPs {
		b.WriteString(fmt.Sprintf("  %s  %s  %s\n",
			styleOK.Render("●"),
			styleKey.Render(m.Name),
			styleMuted.Render(m.Transport),
		))
	}
	return b.String()
}

func loadMCPs(claudeDir string) []mcpEntry {
	data, err := os.ReadFile(filepath.Join(claudeDir, "mcp.json"))
	if err != nil {
		return nil
	}
	var raw map[string]map[string]any
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	var entries []mcpEntry
	for name, cfg := range raw {
		transport := "unknown"
		if t, ok := cfg["transport"].(string); ok {
			transport = t
		} else if _, ok := cfg["url"]; ok {
			transport = "http"
		} else if _, ok := cfg["command"]; ok {
			transport = "stdio"
		}
		entries = append(entries, mcpEntry{Name: name, Transport: transport})
	}
	return entries
}
