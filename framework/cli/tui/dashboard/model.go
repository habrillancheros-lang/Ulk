package dashboard

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Catppuccin Mocha palette (mirrored from tui/output.go) ───────────────────

var (
	cBase    = lipgloss.Color("#1e1e2e")
	cSurface = lipgloss.Color("#313244")
	cOverlay = lipgloss.Color("#6c7086")
	cText    = lipgloss.Color("#cdd6f4")
	cMauve   = lipgloss.Color("#cba6f7")
	cGreen   = lipgloss.Color("#a6e3a1")
	cRed     = lipgloss.Color("#f38ba8")
	cPeach   = lipgloss.Color("#fab387")
	cTeal    = lipgloss.Color("#94e2d5")
	cBlue    = lipgloss.Color("#89b4fa")
	cYellow  = lipgloss.Color("#f9e2af")
)

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	styleTab = lipgloss.NewStyle().
		Foreground(cOverlay).
		Padding(0, 2)

	styleTabActive = lipgloss.NewStyle().
			Foreground(cMauve).
			Bold(true).
			Padding(0, 2).
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(cMauve)

	styleTitle = lipgloss.NewStyle().
			Foreground(cMauve).
			Bold(true).
			MarginBottom(1)

	styleOK   = lipgloss.NewStyle().Foreground(cGreen)
	styleFail = lipgloss.NewStyle().Foreground(cRed)
	styleMuted = lipgloss.NewStyle().Foreground(cOverlay)
	styleKey  = lipgloss.NewStyle().Foreground(cText).Width(24)
	styleMono = lipgloss.NewStyle().Foreground(cBlue)

	styleStat = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(cSurface).
			Padding(0, 2).
			Width(16)

	styleHelp = lipgloss.NewStyle().Foreground(cOverlay).MarginTop(1)

	styleError = lipgloss.NewStyle().Foreground(cRed)
)

// ── Data models ───────────────────────────────────────────────────────────────

type statusJSON struct {
	Installed bool           `json:"installed"`
	Version   string         `json:"version"`
	Commands  int            `json:"commands"`
	Agents    int            `json:"agents"`
	Skills    int            `json:"skills"`
	Modules   map[string]bool `json:"modules"`
}

type doctorIssue struct {
	Label    string `json:"label"`
	Hint     string `json:"hint"`
	WasFixed bool   `json:"was_fixed"`
}

type doctorJSON struct {
	Pass   int           `json:"pass"`
	Fail   int           `json:"fail"`
	Fixed  int           `json:"fixed"`
	Issues []doctorIssue `json:"issues"`
}

type cliEntry struct {
	Name     string
	Priority string // required / recommended / optional
	Cmd      string
	Installed bool
	Version  string
}

type mcpEntry struct {
	Name      string
	Transport string
}

type Snapshot struct {
	Status  statusJSON
	Doctor  *doctorJSON
	CLIs    []cliEntry
	MCPs    []mcpEntry
	LoadedAt time.Time
}

// ── Tabs ──────────────────────────────────────────────────────────────────────

type tabID int

const (
	tabOverview tabID = iota
	tabModules
	tabCLIs
	tabMCPs
	tabSkills
	tabCount
)

var tabNames = []string{"Overview", "Modules", "CLIs", "MCPs", "Skills"}

// ── Messages ──────────────────────────────────────────────────────────────────

type snapshotMsg struct{ snap Snapshot }
type errMsg struct{ err error }
type doctorMsg struct{ report doctorJSON }

// ── Model ─────────────────────────────────────────────────────────────────────

type Model struct {
	tab      tabID
	snap     *Snapshot
	loading  bool
	err      string
	width    int
	height   int
	scroll   int // row offset within current tab
	claudeDir string
}

func New() Model {
	claudeDir := claudeDirPath()
	return Model{
		tab:      tabOverview,
		loading:  true,
		claudeDir: claudeDir,
	}
}

func (m Model) Init() tea.Cmd {
	return loadSnapshot(m.claudeDir)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab", "right", "l":
			m.tab = (m.tab + 1) % tabCount
			m.scroll = 0
		case "shift+tab", "left", "h":
			m.tab = (m.tab + tabCount - 1) % tabCount
			m.scroll = 0
		case "1":
			m.tab, m.scroll = tabOverview, 0
		case "2":
			m.tab, m.scroll = tabModules, 0
		case "3":
			m.tab, m.scroll = tabCLIs, 0
		case "4":
			m.tab, m.scroll = tabMCPs, 0
		case "5":
			m.tab, m.scroll = tabSkills, 0
		case "r":
			m.loading = true
			m.err = ""
			return m, loadSnapshot(m.claudeDir)
		case "up", "k":
			if m.scroll > 0 {
				m.scroll--
			}
		case "down", "j":
			m.scroll++
		}

	case snapshotMsg:
		m.loading = false
		m.snap = &msg.snap

	case errMsg:
		m.loading = false
		m.err = msg.err.Error()
	}
	return m, nil
}

func (m Model) View() string {
	if m.loading {
		return styleMuted.Render("\n  Loading ulk status…")
	}
	if m.err != "" {
		return styleError.Render(fmt.Sprintf("\n  Error: %s\n\n  Is ulk installed? Run ./install.sh first.", m.err))
	}

	var b strings.Builder
	b.WriteString(m.renderTabs())
	b.WriteString("\n")
	b.WriteString(m.renderContent())
	b.WriteString(m.renderHelp())
	return b.String()
}

func (m Model) renderTabs() string {
	var tabs []string
	for i, name := range tabNames {
		t := tabID(i)
		label := fmt.Sprintf("%d:%s", i+1, name)
		if t == m.tab {
			tabs = append(tabs, styleTabActive.Render(label))
		} else {
			tabs = append(tabs, styleTab.Render(label))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func (m Model) renderContent() string {
	if m.snap == nil {
		return ""
	}
	switch m.tab {
	case tabOverview:
		return renderOverview(m.snap)
	case tabModules:
		return renderModules(m.snap, m.scroll)
	case tabCLIs:
		return renderCLIs(m.snap, m.scroll)
	case tabMCPs:
		return renderMCPs(m.snap, m.scroll)
	case tabSkills:
		return renderSkills(m.snap, m.claudeDir, m.scroll)
	}
	return ""
}

func (m Model) renderHelp() string {
	return styleHelp.Render("  tab/←→ navigate · ↑↓/jk scroll · r refresh · q quit")
}

// ── Tab renderers ─────────────────────────────────────────────────────────────

func renderOverview(snap *Snapshot) string {
	var b strings.Builder

	// Stat cards
	cards := []struct {
		label string
		value string
		color lipgloss.Color
	}{
		{"Agents", fmt.Sprintf("%d", snap.Status.Agents), cBlue},
		{"Skills", fmt.Sprintf("%d", snap.Status.Skills), cMauve},
		{"Commands", fmt.Sprintf("%d", snap.Status.Commands), cTeal},
		{"Version", snap.Status.Version, cGreen},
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

	// Health from doctor
	if snap.Doctor != nil {
		b.WriteString(styleTitle.Render("  System Health"))
		d := snap.Doctor
		b.WriteString(fmt.Sprintf("  %s %d pass  %s %d fail",
			styleOK.Render("✓"),
			d.Pass,
			styleFail.Render("✗"),
			d.Fail,
		))
		if d.Fixed > 0 {
			b.WriteString(fmt.Sprintf("  %s %d fixed", styleKey.Render("~"), d.Fixed))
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

	// Loaded at
	b.WriteString(styleMuted.Render(fmt.Sprintf("  Loaded %s", snap.LoadedAt.Format("15:04:05"))))
	return b.String()
}

func renderModules(snap *Snapshot, _ int) string {
	var b strings.Builder
	enabled, disabled := []string{}, []string{}
	for k, v := range snap.Status.Modules {
		if v {
			enabled = append(enabled, k)
		} else {
			disabled = append(disabled, k)
		}
	}

	b.WriteString(styleTitle.Render(fmt.Sprintf("  Modules — %d enabled / %d disabled", len(enabled), len(disabled))))
	b.WriteString("\n")

	for _, k := range sortedKeys(snap.Status.Modules, true) {
		b.WriteString(fmt.Sprintf("  %s  %s  %s\n",
			styleOK.Render("✓"),
			styleKey.Render(k),
			styleMono.Render("./install.sh --with-"+k),
		))
	}
	if len(enabled) > 0 && len(disabled) > 0 {
		b.WriteString(styleMuted.Render("  ─────────────────────────────────\n"))
	}
	for _, k := range sortedKeys(snap.Status.Modules, false) {
		b.WriteString(fmt.Sprintf("  %s  %s  %s\n",
			styleMuted.Render("○"),
			styleMuted.Render(fmt.Sprintf("%-24s", k)),
			styleMuted.Render("./install.sh --with-"+k),
		))
	}
	return b.String()
}

func renderCLIs(snap *Snapshot, _ int) string {
	var b strings.Builder
	b.WriteString(styleTitle.Render("  CLIs"))
	b.WriteString("\n")

	groups := map[string][]cliEntry{}
	for _, c := range snap.CLIs {
		groups[c.Priority] = append(groups[c.Priority], c)
	}
	for _, prio := range []string{"required", "recommended", "optional"} {
		items, ok := groups[prio]
		if !ok {
			continue
		}
		b.WriteString(styleMuted.Render(fmt.Sprintf("  — %s\n", prio)))
		for _, c := range items {
			icon := styleOK.Render("✓")
			ver := styleMuted.Render(c.Version)
			if !c.Installed {
				icon = styleFail.Render("✗")
				ver = styleMuted.Render("not found")
			}
			b.WriteString(fmt.Sprintf("  %s  %s  %s\n", icon, styleKey.Render(c.Cmd), ver))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func renderMCPs(snap *Snapshot, _ int) string {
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

func renderSkills(snap *Snapshot, claudeDir string, _ int) string {
	var b strings.Builder
	b.WriteString(styleTitle.Render(fmt.Sprintf("  Skills — %d installed", snap.Status.Skills)))
	b.WriteString("\n")

	skillsDir := filepath.Join(claudeDir, "skills")
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		b.WriteString(styleMuted.Render("  Skills directory not found.\n"))
		return b.String()
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b.WriteString(fmt.Sprintf("  %s  %s\n",
			styleOK.Render("✓"),
			styleKey.Render(e.Name()),
		))
	}
	return b.String()
}

// ── Data loading ──────────────────────────────────────────────────────────────

func loadSnapshot(claudeDir string) tea.Cmd {
	return func() tea.Msg {
		snap := Snapshot{LoadedAt: time.Now()}

		// ulk status --json
		out, err := exec.Command("ulk", "status", "--json").Output()
		if err != nil {
			// fallback: not installed
			snap.Status = statusJSON{Installed: false, Version: "unknown"}
		} else {
			_ = json.Unmarshal(out, &snap.Status)
		}

		// ulk doctor --json (best-effort)
		if dout, derr := exec.Command("ulk", "doctor", "--json").Output(); derr == nil {
			var dr doctorJSON
			if json.Unmarshal(dout, &dr) == nil {
				snap.Doctor = &dr
			}
		}

		// MCPs from claude mcp list (best-effort)
		snap.MCPs = loadMCPs(claudeDir)

		// CLIs from PATH probe of known tools
		snap.CLIs = probeCLIs()

		return snapshotMsg{snap: snap}
	}
}

func loadMCPs(claudeDir string) []mcpEntry {
	// Try reading ~/.claude/mcp.json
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

// probeCLIs checks a hardcoded list of ulk-relevant CLIs.
func probeCLIs() []cliEntry {
	tools := []struct {
		cmd, name, prio string
	}{
		{"gh", "GitHub CLI", "required"},
		{"rtk", "Rust Token Killer", "required"},
		{"curl.md", "curl.md", "required"},
		{"notesmd-cli", "NotesMD CLI", "required"},
		{"pandoc", "Pandoc", "required"},
		{"shot-scraper", "Shot Scraper", "required"},
		{"mb", "mini-browser", "required"},
		{"vercel", "Vercel CLI", "recommended"},
		{"neonctl", "Neon CLI", "recommended"},
		{"defuddle", "Defuddle", "recommended"},
		{"obscura", "Obscura", "recommended"},
		{"ollama", "Ollama", "optional"},
		{"apfel", "Apfel", "optional"},
		{"faru", "Faru", "optional"},
	}
	var result []cliEntry
	for _, t := range tools {
		path, err := exec.LookPath(t.cmd)
		e := cliEntry{
			Name:      t.name,
			Cmd:       t.cmd,
			Priority:  t.prio,
			Installed: err == nil,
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

// ── Helpers ───────────────────────────────────────────────────────────────────

func claudeDirPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude")
}

func sortedKeys(m map[string]bool, enabled bool) []string {
	var keys []string
	for k, v := range m {
		if v == enabled {
			keys = append(keys, k)
		}
	}
	// simple sort
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] > keys[j] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}
