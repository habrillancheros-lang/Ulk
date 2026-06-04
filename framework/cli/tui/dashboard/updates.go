package dashboard

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// ── Update status ─────────────────────────────────────────────────────────────

type updateStatus struct {
	HasUpdate bool      `json:"has_update"`
	Current   string    `json:"current"`
	Latest    string    `json:"latest"`
	CheckedAt time.Time `json:"checked_at"`
	Err       string    `json:"err,omitempty"`
}

func (u *updateStatus) stale() bool {
	return time.Since(u.CheckedAt) > time.Hour
}

// ── Cache file ────────────────────────────────────────────────────────────────

type updateCache struct {
	Ulk  *updateStatus            `json:"ulk,omitempty"`
	CLIs map[string]*updateStatus `json:"clis,omitempty"`
}

// cachePath is a var so tests can override it.
var cachePath = defaultCachePath()

func defaultCachePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ulk-reports", "update-cache.json")
}

func loadCache() updateCache {
	data, err := os.ReadFile(cachePath)
	if err != nil {
		return updateCache{CLIs: map[string]*updateStatus{}}
	}
	var c updateCache
	if json.Unmarshal(data, &c) != nil {
		return updateCache{CLIs: map[string]*updateStatus{}}
	}
	if c.CLIs == nil {
		c.CLIs = map[string]*updateStatus{}
	}
	return c
}

func saveCache(c updateCache) {
	_ = os.MkdirAll(filepath.Dir(cachePath), 0o755)
	data, _ := json.MarshalIndent(c, "", "  ")
	_ = os.WriteFile(cachePath, data, 0o644)
}

// ── BubbleTea message + command ───────────────────────────────────────────────

type updatesCheckedMsg struct {
	cache updateCache
}

// checkUpdatesCmd fetches update info async. currentVersion is the running ulk version.
// knownCLIs is the list of CLIs to check (only those with a github repo mapping).
func checkUpdatesCmd(currentVersion string, noCheck bool) tea.Cmd {
	if noCheck {
		return nil
	}
	return func() tea.Msg {
		return updatesCheckedMsg{cache: RunUpdateCheck(currentVersion, false)}
	}
}

// RunUpdateCheck performs a synchronous update check, writing the result to cache.
// If force is true, the cache TTL is ignored and all checks are re-run.
func RunUpdateCheck(currentVersion string, force bool) updateCache {
	cache := loadCache()

	if force || cache.Ulk == nil || cache.Ulk.stale() {
		cache.Ulk = checkUlkVersion(currentVersion)
	}

	for _, entry := range cliGithubRepos() {
		existing := cache.CLIs[entry.cmd]
		if !force && existing != nil && !existing.stale() {
			continue
		}
		cache.CLIs[entry.cmd] = checkCLIVersion(entry.cmd, entry.repo)
	}

	saveCache(cache)
	return cache
}

// ── GitHub release check ──────────────────────────────────────────────────────

type cliRepoEntry struct {
	cmd  string
	repo string // e.g. "rtk-ai/rtk"
}

func cliGithubRepos() []cliRepoEntry {
	return []cliRepoEntry{
		{"gh", "cli/cli"},
		{"rtk", "rtk-ai/rtk"},
		{"pandoc", "jgm/pandoc"},
		{"shot-scraper", "simonw/shot-scraper"},
		{"faru", "fluado/faru"},
	}
}

type ghLatest struct {
	TagName string `json:"tag_name"`
}

func fetchLatestTag(repo string) (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo) // nocheck
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ulk-dashboard")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("GitHub API %d for %s", resp.StatusCode, repo)
	}
	body, _ := io.ReadAll(resp.Body)
	var rel ghLatest
	if err := json.Unmarshal(body, &rel); err != nil {
		return "", err
	}
	return strings.TrimPrefix(rel.TagName, "v"), nil
}

func checkUlkVersion(current string) *updateStatus {
	latest, err := fetchLatestTag("izo/ulk")
	s := &updateStatus{
		Current:   strings.TrimPrefix(current, "v"),
		Latest:    latest,
		CheckedAt: time.Now(),
	}
	if err != nil {
		s.Err = err.Error()
		return s
	}
	// normalise both before comparing
	s.HasUpdate = s.Latest != "" && s.Latest != s.Current &&
		strings.TrimPrefix(latest, "v") != strings.TrimPrefix(current, "v")
	return s
}

func checkCLIVersion(cmd, repo string) *updateStatus {
	// detect installed version
	current := ""
	if out, err := runCmd(cmd, "--version"); err == nil {
		line := strings.SplitN(strings.TrimSpace(out), "\n", 2)[0]
		// extract semver-ish token
		for _, tok := range strings.Fields(line) {
			tok = strings.TrimPrefix(tok, "v")
			if len(tok) > 0 && tok[0] >= '0' && tok[0] <= '9' {
				current = tok
				break
			}
		}
	}

	latest, err := fetchLatestTag(repo)
	s := &updateStatus{
		Current:   current,
		Latest:    latest,
		CheckedAt: time.Now(),
	}
	if err != nil {
		s.Err = err.Error()
		return s
	}
	s.HasUpdate = current != "" && latest != "" &&
		strings.TrimPrefix(latest, "v") != strings.TrimPrefix(current, "v")
	return s
}

func runCmd(name string, args ...string) (string, error) {
	out, err := runCmdBytes(name, args...)
	return string(out), err
}

func runCmdBytes(name string, args ...string) ([]byte, error) {
	// thin wrapper so tests can override — kept simple on purpose
	cmd := execLookup(name, args)
	return cmd.Output()
}
