package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/izo/ulk/internal/registry"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(agentsCmd)
	agentsCmd.AddCommand(agentsStatsCmd)
	agentsStatsCmd.Flags().Bool("json", false, "Output as JSON")
	agentsStatsCmd.Flags().Bool("usage", false, "Overlay best-effort runtime usage from .ulk-reports/accountability.jsonl")
	agentsStatsCmd.Flags().Bool("dead", false, "List agents not seen in the activity window (archiving candidates)")
	agentsStatsCmd.Flags().String("since", "30d", "Activity window for --dead (e.g. 7d, 30d, 90d)")
	agentsStatsCmd.Flags().String("source", "", "Path to the ulk source dir (default: auto-detect)")
}

var agentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "Inspect the agent registry (composition, count reconciliation, usage)",
}

var agentsStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show agent registry composition and reconcile declared counts",
	Long: `Reads framework/agents/registry.json (the source of truth) and reports the
agent composition by category, model and phase. Reconciles the count declared
in CLAUDE.md / AGENTS.md against the registry to surface drift.

With --usage, overlays best-effort runtime usage from
.ulk-reports/accountability.jsonl. Attribution is incomplete by design until
the accountability protocol auto-propagates the active agent, so the overlay
reports its attribution coverage and is NEVER proof that an agent is unused.

Examples:
  ulk agents stats
  ulk agents stats --json
  ulk agents stats --usage`,
	RunE: runAgentsStats,
}

// reconcileTargets are docs that declare an agent count and tend to drift.
// Paths are relative to the ulk source dir.
var reconcileTargets = []string{
	"framework/agents/registry.md",
	"CLAUDE.md",
	"AGENTS.md",
	"GEMINI.md",
	"README.md",
	"framework/agents/CLAUDE.md",
}

// declaredCountRe captures a 2-3 digit count immediately preceding "agent(s)",
// optionally via "specialized [AI] agent". Matches "95 specialized AI agents",
// "94 agents IA", "98 agents", "94 specialized AI agent definitions".
var declaredCountRe = regexp.MustCompile(`(?i)(\d{2,3})\s+(?:specialized\s+(?:ai\s+)?agents?|agents?)`)

// rosterMarkerRe capture le compteur porté par le marqueur canonique
// `<!-- ulk:count:roster -->N<!-- /ulk:count -->`. Ce marqueur est la source de
// vérité (check-doc-counts.cjs) : quand il est présent, il prime sur la prose,
// laquelle peut légitimement citer d'autres nombres ("17 agents VPS", "21 agents
// archivés") que declaredCountRe attraperait à tort.
var rosterMarkerRe = regexp.MustCompile(`<!--\s*ulk:count:roster\s*-->(\d+)<!--\s*/ulk:count\s*-->`)

func runAgentsStats(cmd *cobra.Command, _ []string) error {
	jsonOut, _ := cmd.Flags().GetBool("json")
	withUsage, _ := cmd.Flags().GetBool("usage")
	withDead, _ := cmd.Flags().GetBool("dead")
	since, _ := cmd.Flags().GetString("since")
	explicitSrc, _ := cmd.Flags().GetString("source")

	src, err := resolveSourceDir(explicitSrc)
	if err != nil {
		return fmt.Errorf("cannot locate ulk source: %w\nSet ULK_SOURCE or use --source", err)
	}

	reg, err := registry.LoadAgentRegistry(filepath.Join(src, "framework", "agents", "registry.json"))
	if err != nil {
		return fmt.Errorf("cannot load agent registry: %w", err)
	}
	stats := reg.Stats()

	type reconLine struct {
		Path     string `json:"path"`
		Declared int    `json:"declared"`
		Found    bool   `json:"found"`
		OK       bool   `json:"ok"`
	}
	recon := make([]reconLine, 0, len(reconcileTargets))
	for _, rel := range reconcileTargets {
		n, found := declaredAgentCount(filepath.Join(src, rel))
		recon = append(recon, reconLine{Path: rel, Declared: n, Found: found, OK: found && n == stats.Total})
	}

	var usage *registry.AgentUsage
	if withUsage {
		usage, err = registry.LoadAgentUsage(filepath.Join(src, ".ulk-reports", "accountability.jsonl"))
		if err != nil {
			return fmt.Errorf("cannot read accountability journal: %w", err)
		}
	}

	if jsonOut {
		out := map[string]any{
			"total":          stats.Total,
			"count_field_ok": stats.CountFieldOK,
			"by_category":    stats.ByCategory,
			"by_model":       stats.ByModel,
			"by_phase":       stats.ByPhase,
			"reconciliation": recon,
		}
		if usage != nil {
			out["usage"] = usage
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(out)
	}

	fmt.Printf("🤖 AGENT REGISTRY — stats\n\n")
	countMark := "✓"
	if !stats.CountFieldOK {
		countMark = fmt.Sprintf("✗ registry count field says %d", stats.DeclaredCount)
	}
	fmt.Printf("  Total agents : %d  (registry count field: %s)\n\n", stats.Total, countMark)

	printBucket("By category", stats.ByCategory)
	printBucket("By model", stats.ByModel)
	printBucket("By phase", stats.ByPhase)

	fmt.Printf("  Count reconciliation (source of truth = registry: %d)\n", stats.Total)
	for _, r := range recon {
		switch {
		case !r.Found:
			fmt.Printf("    %-32s  (no count declared)\n", r.Path)
		case r.OK:
			fmt.Printf("    %-32s  %d  ✓\n", r.Path, r.Declared)
		default:
			fmt.Printf("    %-32s  %d  ✗ (drift %+d)\n", r.Path, r.Declared, r.Declared-stats.Total)
		}
	}
	fmt.Println()

	printUsage(withUsage, usage)

	if withDead {
		dur, err := parseSinceDuration(since)
		if err != nil {
			return fmt.Errorf("--since: %w", err)
		}
		seen := buildSeenSet(src, dur, reg.NamesSet(), filepath.Join(src, ".ulk-reports", "accountability.jsonl"), usage)
		if jsonOut {
			return printDeadJSON(reg.Agents, seen, since)
		}
		printDeadAgents(reg.Agents, seen, since)
	}

	return nil
}

func printBucket(title string, m map[string]int) {
	fmt.Printf("  %s\n", title)
	for _, kv := range sortedByValueDesc(m) {
		fmt.Printf("    %-16s %d\n", kv.key, kv.val)
	}
	fmt.Println()
}

func printUsage(enabled bool, u *registry.AgentUsage) {
	if !enabled {
		fmt.Printf("  Usage overlay : disabled (pass --usage to derive from accountability.jsonl)\n")
		return
	}
	if u == nil || !u.Available {
		fmt.Printf("  Usage overlay : .ulk-reports/accountability.jsonl not found — run `ulk install --with-accountability`\n")
		return
	}
	fmt.Printf("  Usage overlay (best-effort — attribution %.0f%% complete; NOT proof of disuse)\n",
		u.AttributionRatio*100)
	fmt.Printf("    mutations %d · attributed %d · unknown %d\n", u.TotalMutations, u.Attributed, u.Unknown)
	top := sortedByValueDesc(u.ByAgent)
	if len(top) > 10 {
		top = top[:10]
	}
	for _, kv := range top {
		fmt.Printf("    %-16s %d\n", kv.key, kv.val)
	}
}

type kvPair struct {
	key string
	val int
}

// sortedByValueDesc returns map entries sorted by value desc, then key asc.
func sortedByValueDesc(m map[string]int) []kvPair {
	pairs := make([]kvPair, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, kvPair{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].val != pairs[j].val {
			return pairs[i].val > pairs[j].val
		}
		return pairs[i].key < pairs[j].key
	})
	return pairs
}

// ── Dead-agent detection ──────────────────────────────────────────────────────

// parseSinceDuration parses "30d", "7d", "2w" into a time.Duration.
func parseSinceDuration(s string) (time.Duration, error) {
	if len(s) < 2 {
		return 0, fmt.Errorf("invalid %q — use e.g. 30d, 7d, 2w", s)
	}
	var mult time.Duration
	switch s[len(s)-1] {
	case 'd':
		mult = 24 * time.Hour
	case 'w':
		mult = 7 * 24 * time.Hour
	default:
		return 0, fmt.Errorf("unsupported unit in %q — use d or w", s)
	}
	n := 0
	for _, c := range s[:len(s)-1] {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("invalid number in %q", s)
		}
		n = n*10 + int(c-'0')
	}
	if n <= 0 {
		return 0, fmt.Errorf("duration must be positive: %q", s)
	}
	return time.Duration(n) * mult, nil
}

// buildSeenSet collects agent names seen via three signals:
//  1. accountability.jsonl (when attribution > 5%)
//  2. git log commit messages in srcDir over dur
//  3. ~/.claude/agent-memory-local/ directories
//
// Returns a map[name]→source label for names seen in at least one signal.
func buildSeenSet(srcDir string, dur time.Duration, nameSet map[string]bool, accountabilityPath string, usage *registry.AgentUsage) map[string]string {
	seen := make(map[string]string)

	// Signal 1 — accountability.jsonl (only useful when attribution > 5%)
	if usage != nil && usage.Available && usage.AttributionRatio > 0.05 {
		for name := range usage.ByAgent {
			if nameSet[strings.ToLower(name)] {
				seen[strings.ToLower(name)] = "accountability"
			}
		}
	}

	// Signal 2 — git log
	days := int(dur.Hours() / 24)
	gitCmd := exec.Command("git", "log", fmt.Sprintf("--since=%d days ago", days), "--oneline")
	gitCmd.Dir = srcDir
	if out, err := gitCmd.Output(); err == nil {
		text := strings.ToLower(string(out))
		for name := range nameSet {
			if _, already := seen[name]; !already && strings.Contains(text, name) {
				seen[name] = "git"
			}
		}
	}

	// Signal 3 — ~/.claude/agent-memory-local/
	if homeDir, err := os.UserHomeDir(); err == nil {
		memBase := filepath.Join(homeDir, ".claude", "agent-memory-local")
		if entries, err := os.ReadDir(memBase); err == nil {
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				lower := strings.ToLower(e.Name())
				if nameSet[lower] {
					if _, already := seen[lower]; !already {
						seen[lower] = "memory"
					}
				}
			}
		}
	}

	return seen
}

func printDeadAgents(agents []registry.Agent, seen map[string]string, since string) {
	type deadAgent struct {
		name     string
		category string
	}
	var dead []deadAgent
	for _, a := range agents {
		if _, ok := seen[strings.ToLower(a.Name)]; !ok {
			dead = append(dead, deadAgent{a.Name, a.Category})
		}
	}

	fmt.Printf("\n  Dead agents — no signal in last %s (%d/%d)\n", since, len(dead), len(agents))
	if len(dead) == 0 {
		fmt.Printf("  All agents have activity signals.\n")
		return
	}

	byCategory := make(map[string][]string)
	for _, d := range dead {
		byCategory[d.category] = append(byCategory[d.category], d.name)
	}
	for _, kv := range sortedByValueDesc(func() map[string]int {
		m := map[string]int{}
		for cat, names := range byCategory {
			m[cat] = len(names)
		}
		return m
	}()) {
		fmt.Printf("    [%s] %d\n", kv.key, kv.val)
		for _, n := range byCategory[kv.key] {
			fmt.Printf("      %s\n", n)
		}
	}

	fmt.Printf("\n  Signals: git log + memory dirs")
	if _, hasAccountability := seen["_accountability_used"]; hasAccountability {
		fmt.Printf(" + accountability.jsonl")
	}
	fmt.Printf("\n  ⚠️  No signal ≠ unused — cross-check transcripts before archiving.\n")
}

func printDeadJSON(agents []registry.Agent, seen map[string]string, since string) error {
	type entry struct {
		Name     string `json:"name"`
		Category string `json:"category"`
	}
	var dead []entry
	for _, a := range agents {
		if _, ok := seen[strings.ToLower(a.Name)]; !ok {
			dead = append(dead, entry{a.Name, a.Category})
		}
	}
	out := map[string]any{
		"since":       since,
		"dead_count":  len(dead),
		"total_count": len(agents),
		"dead":        dead,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// ── Count reconciliation ──────────────────────────────────────────────────────

// declaredAgentCount extracts the first declared agent count from a file.
// Returns (0, false) if the file is unreadable or declares no count.
func declaredAgentCount(path string) (int, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	// Le marqueur canonique prime sur la prose quand il est présent.
	if m := rosterMarkerRe.FindSubmatch(data); m != nil {
		return atoiBytes(m[1]), true
	}
	m := declaredCountRe.FindSubmatch(data)
	if m == nil {
		return 0, false
	}
	return atoiBytes(m[1]), true
}

// atoiBytes convertit une suite de chiffres ASCII en entier (sans allocation).
func atoiBytes(b []byte) int {
	n := 0
	for _, c := range b {
		n = n*10 + int(c-'0')
	}
	return n
}
