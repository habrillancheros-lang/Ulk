package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// BucketDef describes one checksum unit (a directory to hash).
type BucketDef struct {
	Key    string // state.Checksums key, e.g. "commands"
	Module string // module key required to include ("" = always)
	Path   string // path relative to sourceDir
}

// Buckets defines the ordered list of checksum units.
var Buckets = []BucketDef{
	{Key: "commands", Path: "framework/commands"},
	{Key: "agents", Path: ".claude/agents"},
	{Key: "skills/ulk", Path: "framework/skills"},
	{Key: "skills/figma", Module: "figma-skills", Path: "framework/community-skills/figma"},
	{Key: "skills/swift", Module: "swift-skills", Path: "framework/community-skills/swift"},
	{Key: "skills/flutter", Module: "flutter-skills", Path: "framework/community-skills/flutter"},
	{Key: "skills/context-audit", Module: "context-audit", Path: "framework/community-skills/context-audit"},
	{Key: "skills/addy", Module: "addy-skills", Path: "framework/community-skills/addy"},
	{Key: "skills/a11y", Module: "a11y-skills", Path: "framework/community-skills/a11y"},
	{Key: "skills/kepano", Module: "obsidian-skills", Path: "framework/community-skills/kepano"},
	{Key: "skills/nothing", Module: "nothing-design", Path: "framework/community-skills/nothing"},
	{Key: "skills/cwb-app-icon", Module: "cwb-app-icon", Path: "framework/community-skills/cwb-app-icon"},
	{Key: "skills/hue", Module: "hue", Path: "framework/community-skills/hue"},
	{Key: "skills/caveman", Module: "caveman", Path: "framework/community-skills/caveman/caveman-compress"},
	{Key: "skills/caveman-output", Module: "caveman-output", Path: "framework/community-skills/caveman/caveman-output"},
	{Key: "skills/tech-debt-audit", Module: "tech-debt-audit", Path: "framework/community-skills/tech-debt-audit"},
	{Key: "skills/ai-adoption", Module: "ai-adoption", Path: "framework/community-skills/ai-adoption"},
	{Key: "skills/logo-generator", Module: "logo-generator", Path: "framework/community-skills/logo-generator"},
	{Key: "skills/symbols", Module: "symbols", Path: "framework/community-skills/symbols"},
	{Key: "skills/architecture-diagram", Module: "architecture-diagram", Path: "framework/community-skills/architecture-diagram"},
	{Key: "skills/web-design-guidelines", Module: "web-design-guidelines", Path: "framework/community-skills/web-design-guidelines"},
	{Key: "skills/session-defaults", Module: "session-defaults", Path: "framework/community-skills/session-defaults"},
	{Key: "skills/token-efficient", Module: "token-efficient", Path: "framework/community-skills/token-efficient"},
	{Key: "skills/best-practice", Module: "best-practice", Path: "framework/community-skills/best-practice"},
	{Key: "skills/claude-seo", Module: "claude-seo", Path: "framework/community-skills/claude-seo"},
	{Key: "skills/claude-health", Module: "claude-health", Path: "framework/community-skills/claude-health"},
	{Key: "skills/understand-anything", Module: "understand-anything", Path: "framework/community-skills/understand-anything"},
	{Key: "skills/jeffallan-skills", Module: "jeffallan-skills", Path: "framework/community-skills/jeffallan-skills"},
	{Key: "skills/oneshot", Module: "oneshot", Path: "framework/community-skills/oneshot"},
	{Key: "skills/prompt-creator", Module: "prompt-creator", Path: "framework/community-skills/prompt-creator"},
	{Key: "skills/merge", Module: "merge", Path: "framework/community-skills/merge"},
	{Key: "skills/skill-manager", Module: "skill-manager", Path: "framework/community-skills/skill-manager"},
	{Key: "skills/environments-manager", Module: "environments-manager", Path: "framework/community-skills/environments-manager"},
	{Key: "skills/agents-managers", Module: "agents-managers", Path: "framework/community-skills/agents-managers"},
	{Key: "skills/nextjs", Module: "nextjs-skills", Path: "framework/community-skills/nextjs"},
	{Key: "skills/playwright-qa", Module: "playwright-qa", Path: "framework/community-skills/playwright-qa"},
}

// ComputeChecksums hashes each active bucket in sourceDir.
// Only buckets whose module is enabled (or has no module requirement) are included.
func ComputeChecksums(sourceDir string, modules map[string]bool) (map[string]string, error) {
	result := make(map[string]string, len(Buckets))
	for _, b := range Buckets {
		if b.Module != "" && !modules[b.Module] {
			continue
		}
		dir := filepath.Join(sourceDir, b.Path)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		hash, err := hashDir(dir)
		if err != nil {
			return nil, err
		}
		result[b.Key] = "sha256:" + hash
	}
	return result, nil
}

// Diff compares fresh checksums against stored ones and returns
// the keys of buckets that have changed or are new.
func Diff(stored, fresh map[string]string) []string {
	var changed []string
	for key, freshHash := range fresh {
		if stored[key] != freshHash {
			changed = append(changed, key)
		}
	}
	sort.Strings(changed)
	return changed
}

// hashDir computes a single SHA256 over all regular files in dir,
// sorted by relative path for determinism.
func hashDir(dir string) (string, error) {
	var paths []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(paths)

	h := sha256.New()
	for _, p := range paths {
		rel, _ := filepath.Rel(dir, p)
		// Include the relative path in the hash so renames are detected
		h.Write([]byte(rel + "\x00"))
		f, err := os.Open(p)
		if err != nil {
			return "", err
		}
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
