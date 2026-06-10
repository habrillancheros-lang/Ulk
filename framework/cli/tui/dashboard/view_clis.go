package dashboard

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

func renderCLIs(snap *Snapshot, cursor int, cache updateCache, query string) string {
	var b strings.Builder
	b.WriteString(styleTitle.Render("  CLIs  (i = install missing)"))
	b.WriteString("\n")

	clis := snap.CLIs
	if query != "" {
		clis = filteredCLIs(clis, query)
	}
	if len(clis) == 0 {
		b.WriteString(styleMuted.Render("  No results.\n"))
		return b.String()
	}

	missingInView := missingCLIs(clis)
	groups := map[string][]cliEntry{}
	for _, c := range clis {
		groups[c.Priority] = append(groups[c.Priority], c)
	}

	missingIdx := 0
	for _, prio := range []string{"required", "recommended", "optional"} {
		items, ok := groups[prio]
		if !ok {
			continue
		}
		b.WriteString(styleMuted.Render(fmt.Sprintf("  — %s\n", prio)))
		for _, c := range items {
			if !c.Installed {
				prefix := "  "
				if missingIdx < len(missingInView) && missingInView[missingIdx].Cmd == c.Cmd {
					if missingIdx == cursor {
						prefix = styleCursor.Render(">") + " "
					}
					missingIdx++
				}
				b.WriteString(fmt.Sprintf("%s%s  %s  %s\n",
					prefix, styleFail.Render("✗"),
					styleKey.Render(c.Cmd), styleMuted.Render("not found"),
				))
				continue
			}
			updateCol := ""
			if u := cache.CLIs[c.Cmd]; u != nil && u.HasUpdate {
				updateCol = styleUpdateBadge.Render(fmt.Sprintf(" ↑ %s", u.Latest))
			}
			b.WriteString(fmt.Sprintf("  %s  %s  %s%s\n",
				styleOK.Render("✓"),
				styleKey.Render(c.Cmd),
				styleMuted.Render(c.Version),
				updateCol,
			))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func probeCLIs() []cliEntry {
	goos := runtime.GOOS
	tools := []struct {
		cmd, name, prio, macos, linux string
	}{
		{"gh", "GitHub CLI", "required", "brew install gh", "see cli.github.com"},
		{"rtk", "RTK", "required", "brew install rtk", "curl -fsSL https://raw.githubusercontent.com/rtk-ai/rtk/refs/heads/master/install.sh | sh"}, // nocheck
		{"curl.md", "curl.md", "required", "npm install -g curl.md", "npm install -g curl.md"},
		{"notesmd-cli", "NotesMD CLI", "required", "brew install yakitrak/yakitrak/notesmd-cli", "go install github.com/yakitrak/notesmd-cli@latest"},
		{"pandoc", "Pandoc", "required", "brew install pandoc", "apt install pandoc"},
		{"shot-scraper", "Shot Scraper", "required", "pip install shot-scraper", "pip install shot-scraper"},
		{"mb", "mini-browser", "required", "npm install -g @runablehq/mini-browser", "npm install -g @runablehq/mini-browser"},
		{"vercel", "Vercel CLI", "recommended", "npm install -g vercel", "npm install -g vercel"},
		{"neonctl", "Neon CLI", "recommended", "npm install -g neonctl", "npm install -g neonctl"},
		{"defuddle", "Defuddle", "recommended", "npm install -g defuddle", "npm install -g defuddle"},
		{"obscura", "Obscura", "recommended", "", ""},
		{"ollama", "Ollama", "optional", "brew install ollama", "curl -fsSL https://ollama.ai/install.sh | sh"}, // nocheck
		{"apfel", "Apfel", "optional", "", ""},
		{"faru", "Faru", "optional", "npm install -g github:fluado/faru", "npm install -g github:fluado/faru"},
	}

	var result []cliEntry
	for _, t := range tools {
		installCmd := t.macos
		if goos == "linux" {
			installCmd = t.linux
		}

		path, err := exec.LookPath(t.cmd)
		e := cliEntry{
			Name:       t.name,
			Cmd:        t.cmd,
			Priority:   t.prio,
			Installed:  err == nil,
			InstallCmd: installCmd,
		}
		if err == nil {
			out, verr := exec.Command(path, "--version").Output()
			if verr == nil {
				line := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)[0]
				if len(line) > 40 {
					line = line[:40]
				}
				e.Version = line
			}
		}
		result = append(result, e)
	}
	return result
}

// missingCLIs returns only the uninstalled entries, preserving order.
func missingCLIs(clis []cliEntry) []cliEntry {
	var out []cliEntry
	for _, c := range clis {
		if !c.Installed {
			out = append(out, c)
		}
	}
	return out
}

func filteredCLIs(clis []cliEntry, query string) []cliEntry {
	if query == "" {
		return clis
	}
	q := strings.ToLower(query)
	var out []cliEntry
	for _, c := range clis {
		if strings.Contains(strings.ToLower(c.Cmd+" "+c.Name), q) {
			out = append(out, c)
		}
	}
	return out
}

func filteredMissingCLIs(clis []cliEntry, query string) []cliEntry {
	return missingCLIs(filteredCLIs(clis, query))
}
