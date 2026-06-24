package dashboard

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Catppuccin Mocha palette ──────────────────────────────────────────────────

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
	_        = cBase    // suppress unused
	_        = cSurface // suppress unused
	_        = cText    // suppress unused
	_        = cTeal    // suppress unused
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

	styleTitle  = lipgloss.NewStyle().Foreground(cMauve).Bold(true).MarginBottom(1)
	styleOK     = lipgloss.NewStyle().Foreground(cGreen)
	styleFail   = lipgloss.NewStyle().Foreground(cRed)
	styleMuted  = lipgloss.NewStyle().Foreground(cOverlay)
	styleKey    = lipgloss.NewStyle().Foreground(cText).Width(24)
	styleMono   = lipgloss.NewStyle().Foreground(cBlue)
	styleError  = lipgloss.NewStyle().Foreground(cRed)
	styleHelp   = lipgloss.NewStyle().Foreground(cOverlay).MarginTop(1)
	styleCursor = lipgloss.NewStyle().Background(cSurface).Foreground(cMauve).Bold(true)

	styleConfirm = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(cPeach).
			Padding(1, 3).
			Foreground(cText)

	styleStat = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(cSurface).
			Padding(0, 2).
			Width(16)
)

// ── Data models ───────────────────────────────────────────────────────────────

type statusJSON struct {
	Installed bool            `json:"installed"`
	Version   string          `json:"version"`
	Commands  int             `json:"commands"`
	Agents    int             `json:"agents"`
	Skills    int             `json:"skills"`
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
	Name       string
	Priority   string
	Cmd        string
	Installed  bool
	Version    string
	InstallCmd string // e.g. "brew install gh"
}

type mcpEntry struct {
	Name      string
	Transport string
}

type agentEntry struct {
	Number      string
	Name        string
	Category    string
	Model       string
	Description string
	Invocation  string
}

type Snapshot struct {
	Status   statusJSON
	StatusOK bool // false when `ulk status --json` failed or did not parse
	Doctor   *doctorJSON
	CLIs     []cliEntry
	MCPs     []mcpEntry
	Skills   []string
	Agents   []agentEntry
	Cache    *updateCache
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
	tabAgents
	tabCount
)

var tabNames = []string{"Overview", "Modules", "CLIs", "MCPs", "Skills", "Agents"}

// ── Filter state ─────────────────────────────────────────────────────────────

type filterState struct {
	active bool
	query  string
}

// ── Confirm dialog ────────────────────────────────────────────────────────────

type confirmKind int

const (
	confirmInstallCLI confirmKind = iota
	confirmDeleteSkill
	confirmToggleOn
	confirmToggleOff
)

type confirmState struct {
	kind    confirmKind
	message string   // displayed to user
	cmd     []string // command to run on confirm
	target  string   // skill name to delete, or CLI cmd
}

// ── Messages ──────────────────────────────────────────────────────────────────

type snapshotMsg struct{ snap Snapshot }
type errMsg struct{ err error }
type actionDoneMsg struct{ err error }
type autoRefreshMsg struct{}

// ── Model ─────────────────────────────────────────────────────────────────────

type Model struct {
	tab       tabID
	snap      *Snapshot
	cache     updateCache
	loading   bool
	err       string
	width     int
	height    int
	cursor    int // selected row within current tab (filtered list when filter active)
	confirm   *confirmState
	filter    filterState
	noCheck   bool // --no-update-check flag
	claudeDir string
}

func New() Model {
	return Model{
		tab:       tabOverview,
		loading:   true,
		claudeDir: claudeDirPath(),
		cache:     loadCache(),
	}
}

func NewWithOptions(noCheck bool) Model {
	m := New()
	m.noCheck = noCheck
	return m
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		loadSnapshot(m.claudeDir),
		checkUpdatesCmd("", m.noCheck),
	}
	if interval := refreshInterval(); interval > 0 {
		cmds = append(cmds, scheduleRefresh(interval))
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tea.KeyMsg:
		if m.confirm != nil {
			return m.updateConfirm(msg)
		}
		if m.filter.active {
			return m.updateFilter(msg)
		}
		return m.updateNormal(msg)

	case snapshotMsg:
		m.loading = false
		m.snap = &msg.snap
		m.cursor = 0
		// re-run update check now that we know the current version
		return m, checkUpdatesCmd(m.snap.Status.Version, m.noCheck)

	case updatesCheckedMsg:
		m.cache = msg.cache

	case actionDoneMsg:
		m.loading = true
		m.confirm = nil
		if msg.err != nil {
			m.err = msg.err.Error()
			m.loading = false
		}
		return m, loadSnapshot(m.claudeDir)

	case autoRefreshMsg:
		interval := refreshInterval()
		return m, tea.Batch(loadSnapshot(m.claudeDir), scheduleRefresh(interval))

	case errMsg:
		m.loading = false
		m.err = msg.err.Error()
	}
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "tab", "right", "l":
		m.tab = (m.tab + 1) % tabCount
		m.cursor, m.filter = 0, filterState{}
	case "shift+tab", "left", "h":
		m.tab = (m.tab + tabCount - 1) % tabCount
		m.cursor, m.filter = 0, filterState{}
	case "1":
		m.tab, m.cursor, m.filter = tabOverview, 0, filterState{}
	case "2":
		m.tab, m.cursor, m.filter = tabModules, 0, filterState{}
	case "3":
		m.tab, m.cursor, m.filter = tabCLIs, 0, filterState{}
	case "4":
		m.tab, m.cursor, m.filter = tabMCPs, 0, filterState{}
	case "5":
		m.tab, m.cursor, m.filter = tabSkills, 0, filterState{}
	case "6":
		m.tab, m.cursor, m.filter = tabAgents, 0, filterState{}
	case "/":
		if m.tab == tabCLIs || m.tab == tabSkills || m.tab == tabAgents {
			m.filter.active = true
			m.cursor = 0
		}
	case "esc":
		m.filter = filterState{}
		m.cursor = 0
	case "r":
		m.loading, m.err = true, ""
		return m, loadSnapshot(m.claudeDir)
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if max := m.maxCursor(); max < 0 || m.cursor < max {
			m.cursor++
		}
	case "i":
		return m.handleInstall()
	case "d":
		return m.handleDelete()
	case "c":
		return m.handleCopy()
	case "t":
		return m.handleToggle()
	}
	return m, nil
}

func (m Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y", "enter":
		c := m.confirm
		m.confirm = nil
		if c.kind == confirmDeleteSkill {
			return m, deleteSkill(m.claudeDir, c.target)
		}
		if c.kind == confirmToggleOn || c.kind == confirmToggleOff {
			return m, tea.ExecProcess(
				execLookup(c.cmd[0], c.cmd[1:]),
				func(err error) tea.Msg { return actionDoneMsg{err: err} },
			)
		}
		// install CLI via ExecProcess — hands terminal to the child
		return m, tea.ExecProcess(
			exec.Command("sh", "-c", strings.Join(c.cmd, " ")),
			func(err error) tea.Msg { return actionDoneMsg{err: err} },
		)
	case "n", "N", "esc", "q":
		m.confirm = nil
	}
	return m, nil
}

func (m Model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.filter = filterState{}
		m.cursor = 0
	case tea.KeyEnter:
		m.filter.active = false
	case tea.KeyBackspace, tea.KeyDelete:
		runes := []rune(m.filter.query)
		if len(runes) > 0 {
			m.filter.query = string(runes[:len(runes)-1])
			m.cursor = 0
		}
	case tea.KeyUp:
		if m.cursor > 0 {
			m.cursor--
		}
	case tea.KeyDown:
		if max := m.maxCursor(); max < 0 || m.cursor < max {
			m.cursor++
		}
	case tea.KeyTab, tea.KeyShiftTab:
		m.filter = filterState{}
		return m.updateNormal(msg)
	case tea.KeyRunes:
		m.filter.query += string(msg.Runes)
		m.cursor = 0
	}
	return m, nil
}

// handleInstall — `i` key: install selected missing CLI
func (m Model) handleInstall() (tea.Model, tea.Cmd) {
	if m.snap == nil || m.tab != tabCLIs {
		return m, nil
	}
	missing := filteredMissingCLIs(m.snap.CLIs, m.filter.query)
	if m.cursor >= len(missing) {
		return m, nil
	}
	entry := missing[m.cursor]
	if entry.InstallCmd == "" {
		return m, nil
	}
	m.confirm = &confirmState{
		kind:    confirmInstallCLI,
		message: fmt.Sprintf("Install %s?\n\n  %s", entry.Name, entry.InstallCmd),
		cmd:     []string{entry.InstallCmd},
		target:  entry.Cmd,
	}
	return m, nil
}

// maxCursor returns the maximum valid cursor index for the current tab (-1 = no bound).
func (m Model) maxCursor() int {
	if m.snap == nil {
		return 0
	}
	q := m.filter.query
	switch m.tab {
	case tabAgents:
		return len(filteredAgents(m.snap.Agents, q)) - 1
	case tabSkills:
		return len(filteredSkills(m.snap.Skills, q)) - 1
	case tabCLIs:
		return len(filteredMissingCLIs(m.snap.CLIs, q)) - 1
	case tabModules:
		enabled := sortedKeys(m.snap.Status.Modules, true)
		disabled := sortedKeys(m.snap.Status.Modules, false)
		return len(enabled) + len(disabled) - 1
	}
	return -1
}

// handleDelete — `d` key: delete selected skill
func (m Model) handleDelete() (tea.Model, tea.Cmd) {
	if m.snap == nil || m.tab != tabSkills {
		return m, nil
	}
	skills := filteredSkills(m.snap.Skills, m.filter.query)
	if m.cursor >= len(skills) {
		return m, nil
	}
	name := skills[m.cursor]
	m.confirm = &confirmState{
		kind:    confirmDeleteSkill,
		message: fmt.Sprintf("Delete skill %q?\n\n  rm -rf ~/.claude/skills/%s", name, name),
		target:  name,
	}
	return m, nil
}

// handleToggle — `t` key: toggle selected module on or off
func (m Model) handleToggle() (tea.Model, tea.Cmd) {
	if m.snap == nil || m.tab != tabModules {
		return m, nil
	}
	enabled := sortedKeys(m.snap.Status.Modules, true)
	disabled := sortedKeys(m.snap.Status.Modules, false)
	all := append(enabled, disabled...)
	if m.cursor >= len(all) {
		return m, nil
	}
	key := all[m.cursor]
	if m.snap.Status.Modules[key] {
		m.confirm = &confirmState{
			kind:    confirmToggleOff,
			message: fmt.Sprintf("Disable module %q?\n\n  ulk module toggle %s off", key, key),
			cmd:     []string{"ulk", "module", "toggle", key, "off"},
			target:  key,
		}
	} else {
		m.confirm = &confirmState{
			kind:    confirmToggleOn,
			message: fmt.Sprintf("Enable module %q?\n\n  ulk module toggle %s on", key, key),
			cmd:     []string{"ulk", "module", "toggle", key, "on"},
			target:  key,
		}
	}
	return m, nil
}

// handleCopy — `c` key: copy invocation of selected agent to clipboard
func (m Model) handleCopy() (tea.Model, tea.Cmd) {
	if m.snap == nil || m.tab != tabAgents {
		return m, nil
	}
	agents := filteredAgents(m.snap.Agents, m.filter.query)
	if m.cursor >= len(agents) {
		return m, nil
	}
	return m, copyToClipboard(agents[m.cursor].Invocation)
}

// ── View ──────────────────────────────────────────────────────────────────────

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
	b.WriteString(m.renderFilterBar())

	if m.confirm != nil {
		b.WriteString(m.renderConfirm())
	} else {
		b.WriteString(m.renderHelp())
	}
	return b.String()
}

func (m Model) renderTabs() string {
	var tabs []string
	for i, name := range tabNames {
		label := fmt.Sprintf("%d:%s", i+1, name)
		if tabID(i) == m.tab {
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
		return renderOverview(m.snap, m.cache)
	case tabModules:
		return renderModules(m.snap, m.cursor)
	case tabCLIs:
		return renderCLIs(m.snap, m.cursor, m.cache, m.filter.query)
	case tabMCPs:
		return renderMCPs(m.snap)
	case tabSkills:
		return renderSkills(m.snap, m.cursor, m.filter.query)
	case tabAgents:
		return renderAgents(m.snap, m.cursor, m.height, m.filter.query)
	}
	return ""
}

func (m Model) renderConfirm() string {
	body := fmt.Sprintf("%s\n\n  [y] confirm  [n/esc] cancel", m.confirm.message)
	return "\n" + styleConfirm.Render(body)
}

func (m Model) renderFilterBar() string {
	if !m.filter.active && m.filter.query == "" {
		return ""
	}
	count := m.filteredCount()
	blink := ""
	if m.filter.active {
		blink = lipgloss.NewStyle().Foreground(cBlue).Render("▋")
	}
	return "\n" +
		lipgloss.NewStyle().Foreground(cBlue).Bold(true).Render("  / ") +
		lipgloss.NewStyle().Foreground(cText).Render(m.filter.query) +
		blink +
		styleMuted.Render(fmt.Sprintf("  [%d]", count))
}

func (m Model) filteredCount() int {
	if m.snap == nil {
		return 0
	}
	q := m.filter.query
	switch m.tab {
	case tabCLIs:
		return len(filteredCLIs(m.snap.CLIs, q))
	case tabSkills:
		return len(filteredSkills(m.snap.Skills, q))
	case tabAgents:
		return len(filteredAgents(m.snap.Agents, q))
	}
	return 0
}

func (m Model) renderHelp() string {
	base := "  tab/←→ navigate · ↑↓/jk scroll · r refresh · q quit"
	extras := ""
	switch m.tab {
	case tabModules:
		extras = " · ↑↓ select · t toggle on/off"
	case tabCLIs:
		extras = " · / filter · i install missing"
	case tabSkills:
		extras = " · / filter · d delete skill"
	case tabAgents:
		extras = " · / filter · c copy invocation"
	}
	return styleHelp.Render(base + extras)
}

// ── Tab renderers ─────────────────────────────────────────────────────────────

var styleUpdateBadge = lipgloss.NewStyle().Foreground(cPeach).Bold(true)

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

// ── Actions ───────────────────────────────────────────────────────────────────

func deleteSkill(claudeDir, name string) tea.Cmd {
	return func() tea.Msg {
		path := filepath.Join(claudeDir, "skills", name)
		err := os.RemoveAll(path)
		return actionDoneMsg{err: err}
	}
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

// ── Data loading ──────────────────────────────────────────────────────────────

func loadSnapshot(claudeDir string) tea.Cmd {
	return func() tea.Msg {
		snap := Snapshot{LoadedAt: time.Now()}

		out, _ := exec.Command("ulk", "status", "--json").Output()
		_ = json.Unmarshal(out, &snap.Status)

		if dout, err := exec.Command("ulk", "doctor", "--json").Output(); err == nil {
			var dr doctorJSON
			if json.Unmarshal(dout, &dr) == nil {
				snap.Doctor = &dr
			}
		}

		snap.MCPs = loadMCPs(claudeDir)
		snap.CLIs = probeCLIs()
		snap.Skills = listSkills(claudeDir)
		snap.Agents = loadAgents()

		return snapshotMsg{snap: snap}
	}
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

func filteredMissingCLIs(clis []cliEntry, query string) []cliEntry {
	return missingCLIs(filteredCLIs(clis, query))
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func claudeDirPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude")
}

// refreshInterval reads ULK_DASHBOARD_REFRESH (e.g. "30s", "1m"). Returns 0 to disable.
func refreshInterval() time.Duration {
	raw := os.Getenv("ULK_DASHBOARD_REFRESH")
	if raw == "" {
		return 30 * time.Second
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return 0
	}
	return d
}

func scheduleRefresh(interval time.Duration) tea.Cmd {
	return tea.Every(interval, func(time.Time) tea.Msg { return autoRefreshMsg{} })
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
