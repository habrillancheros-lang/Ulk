// Package backlog reads faru cards (docs/backlog/*/CARD.md) and detects the
// project documentation mode (faru | coexist | obsidian) declared in CLAUDE.md.
// The frontmatter parser is deliberately minimal — line-by-line scalar keys,
// no YAML dependency — matching the detection logic of _shared/faru-protocol.md.
package backlog

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Doc modes (frontmatter `doc-mode:` in CLAUDE.md).
const (
	ModeFaru     = "faru"
	ModeCoexist  = "coexist"
	ModeObsidian = "obsidian"
)

// Card is one faru spec: a docs/backlog/<slug>/CARD.md frontmatter summary.
type Card struct {
	Dir      string `json:"dir"` // folder name (slug)
	Title    string `json:"title"`
	Type     string `json:"type"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
	Created  string `json:"created"`
	Edited   string `json:"edited"`
}

// Open reports whether the card is still actionable (not done/cancelled).
func (c Card) Open() bool {
	return c.Status != "done" && c.Status != "cancelled"
}

// LoadCards walks <backlogDir>/*/CARD.md (ignoring _archived/) and returns one
// Card per parsed frontmatter. A missing backlog dir is not an error: it
// returns (nil, nil) so callers can degrade to the obsidian message.
func LoadCards(backlogDir string) ([]Card, error) {
	entries, err := os.ReadDir(backlogDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var cards []Card
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		path := filepath.Join(backlogDir, e.Name(), "CARD.md")
		fm, err := parseFrontmatter(path)
		if err != nil {
			continue // folder without CARD.md or unreadable — skip silently
		}
		cards = append(cards, Card{
			Dir:      e.Name(),
			Title:    fm["title"],
			Type:     fm["type"],
			Status:   strings.ToLower(fm["status"]),
			Priority: strings.ToLower(fm["priority"]),
			Created:  fm["created"],
			Edited:   fm["edited"],
		})
	}
	return cards, nil
}

// parseFrontmatter extracts top-level scalar keys from a `---`-delimited YAML
// frontmatter, line by line. Nested values and lists are ignored.
func parseFrontmatter(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	fm := map[string]string{}
	sc := bufio.NewScanner(f)
	inFM := false
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "---" {
			if inFM {
				break // closing delimiter
			}
			inFM = true
			continue
		}
		if !inFM {
			break // no frontmatter at top of file
		}
		// Top-level scalars only: no indentation, no list items.
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "-") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fm[strings.TrimSpace(key)] = unquote(strings.TrimSpace(val))
	}
	return fm, sc.Err()
}

func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// DetectDocMode reads `doc-mode:` from the project CLAUDE.md (same grep as
// faru-protocol.md). Default when absent: faru if docs/backlog/ exists,
// obsidian otherwise.
func DetectDocMode(projectRoot string) string {
	if f, err := os.Open(filepath.Join(projectRoot, "CLAUDE.md")); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := sc.Text()
			if rest, ok := strings.CutPrefix(line, "doc-mode:"); ok {
				switch mode := unquote(strings.TrimSpace(rest)); mode {
				case ModeFaru, ModeCoexist, ModeObsidian:
					return mode
				}
			}
		}
	}
	if st, err := os.Stat(filepath.Join(projectRoot, "docs", "backlog")); err == nil && st.IsDir() {
		return ModeFaru
	}
	return ModeObsidian
}

// FindProjectRoot walks up from start looking for a project marker
// (CLAUDE.md, docs/backlog/ or .git). Returns "" when nothing is found.
func FindProjectRoot(start string) string {
	dir := start
	for i := 0; i < 12; i++ {
		for _, marker := range []string{"CLAUDE.md", filepath.Join("docs", "backlog"), ".git"} {
			if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
				return dir
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// priorityRank orders critical > high > medium > low; unknown values sink last.
func priorityRank(p string) int {
	switch p {
	case "critical":
		return 0
	case "high":
		return 1
	case "medium":
		return 2
	case "low":
		return 3
	}
	return 4
}

// OpenCards filters open cards and sorts them by priority then created date
// (oldest first); ties fall back to folder name for a stable order.
func OpenCards(cards []Card) []Card {
	var open []Card
	for _, c := range cards {
		if c.Open() {
			open = append(open, c)
		}
	}
	sort.SliceStable(open, func(i, j int) bool {
		ri, rj := priorityRank(open[i].Priority), priorityRank(open[j].Priority)
		if ri != rj {
			return ri < rj
		}
		if open[i].Created != open[j].Created {
			return open[i].Created < open[j].Created
		}
		return open[i].Dir < open[j].Dir
	})
	return open
}

// CountByStatus tallies cards per status.
func CountByStatus(cards []Card) map[string]int {
	counts := map[string]int{}
	for _, c := range cards {
		counts[c.Status]++
	}
	return counts
}
