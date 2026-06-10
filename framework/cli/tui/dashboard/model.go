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
	Doctor   *doctorJSON
	CLIs     []cliEntry
	MCPs     []mcpEntry
	Skills   []string
	Agents   []agentEntry
	Backlog  *backlogInfo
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
	tabBacklog
	tabCount
)

var tabNames = []string{"Overview", "Modules", "CLIs", "MCPs", "Skills", "Agents", "Backlog"}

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
	case "7":
		m.tab, m.cursor, m.filter = tabBacklog, 0, filterState{}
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
	case tabBacklog:
		return renderBacklog(m.snap)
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
		snap.Backlog = loadBacklog()

		return snapshotMsg{snap: snap}
	}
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
