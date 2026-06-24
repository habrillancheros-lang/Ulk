package installer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// OrphanReport lists ulk-managed paths that are installed but no longer present in source.
type OrphanReport struct {
	Commands []string // relative to commands/ulk/ (e.g. "agents/00-godspeed.md")
	Agents   []string // filenames in agents/ (e.g. "ulk-bruce.md")
	Skills   []string // dir names in skills/ (e.g. "figma-use")
}

// Total returns the total number of orphaned items.
func (r *OrphanReport) Total() int {
	return len(r.Commands) + len(r.Agents) + len(r.Skills)
}

// FindOrphans scans claudeDir for ulk-managed files that no longer exist in sourceDir.
func FindOrphans(sourceDir, claudeDir string) (*OrphanReport, error) {
	r := &OrphanReport{}
	if err := commandOrphans(sourceDir, claudeDir, r); err != nil {
		return nil, err
	}
	if err := agentOrphans(sourceDir, claudeDir, r); err != nil {
		return nil, err
	}
	if err := skillOrphans(sourceDir, claudeDir, r); err != nil {
		return nil, err
	}
	return r, nil
}

// RemoveOrphans deletes all orphaned paths. If dryRun, it is a no-op (paths are
// only reported). It returns a joined error listing every removal that failed so
// `ulk clean` can surface a non-zero exit instead of falsely reporting success.
func RemoveOrphans(claudeDir string, r *OrphanReport, dryRun bool) error {
	var errs []error
	remove := func(path string) {
		if err := fsRemoveAll(path, dryRun); err != nil {
			errs = append(errs, fmt.Errorf("remove %s: %w", path, err))
		}
	}
	cmdBase := filepath.Join(claudeDir, "commands", "ulk")
	for _, rel := range r.Commands {
		remove(filepath.Join(cmdBase, rel))
	}
	agentsDir := filepath.Join(claudeDir, "agents")
	for _, name := range r.Agents {
		remove(filepath.Join(agentsDir, name))
	}
	skillsDir := filepath.Join(claudeDir, "skills")
	for _, name := range r.Skills {
		remove(filepath.Join(skillsDir, name))
	}
	return errors.Join(errs...)
}

// commandOrphans finds files in ~/.claude/commands/ulk/ with no matching file in framework/commands/.
func commandOrphans(sourceDir, claudeDir string, r *OrphanReport) error {
	srcBase := filepath.Join(sourceDir, "framework", "commands")
	dstBase := filepath.Join(claudeDir, "commands", "ulk")

	if _, err := os.Stat(dstBase); os.IsNotExist(err) {
		return nil
	}

	return filepath.Walk(dstBase, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dstBase, path)
		if !fileExists(filepath.Join(srcBase, rel)) {
			r.Commands = append(r.Commands, rel)
		}
		return nil
	})
}

// agentOrphans finds ulk-*.md files in ~/.claude/agents/ whose source is gone from .claude/agents/.
func agentOrphans(sourceDir, claudeDir string, r *OrphanReport) error {
	srcBase := filepath.Join(sourceDir, ".claude", "agents")
	dstBase := filepath.Join(claudeDir, "agents")

	entries, err := os.ReadDir(dstBase)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "ulk-") {
			continue
		}
		srcName := strings.TrimPrefix(e.Name(), "ulk-")
		if !fileExists(filepath.Join(srcBase, srcName)) {
			r.Agents = append(r.Agents, e.Name())
		}
	}
	return nil
}

// skillOrphans finds ulk-owned skill dirs in ~/.claude/skills/ with no matching source.
func skillOrphans(sourceDir, claudeDir string, r *OrphanReport) error {
	expected := expectedSkillNames(sourceDir)
	dstBase := filepath.Join(claudeDir, "skills")

	entries, err := os.ReadDir(dstBase)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	for _, e := range entries {
		if !e.IsDir() || !isUlkSkill(e.Name()) {
			continue
		}
		if !expected[e.Name()] {
			r.Skills = append(r.Skills, e.Name())
		}
	}
	return nil
}

// expectedSkillNames returns the full set of skill directory names that a fresh
// install from sourceDir would produce in ~/.claude/skills/.
func expectedSkillNames(sourceDir string) map[string]bool {
	out := make(map[string]bool)

	for _, m := range All {
		sm, ok := m.(*SkillModule)
		if !ok {
			continue
		}
		src := filepath.Join(sourceDir, "framework", "community-skills", sm.communitySubdir)

		// Single-skill: the communitySubdir itself contains SKILL.md
		if fileExists(filepath.Join(src, "SKILL.md")) {
			name := filepath.Base(src)
			full := sm.skillPrefix + name
			if sm.skillPrefix == name { // avoid doubling (e.g. "context-audit" + "context-audit")
				full = sm.skillPrefix
			}
			out[full] = true
			continue
		}

		// Multi-skill: each subdir with SKILL.md becomes one entry
		entries, _ := os.ReadDir(src)
		for _, e := range entries {
			if e.IsDir() && fileExists(filepath.Join(src, e.Name(), "SKILL.md")) {
				out[sm.skillPrefix+e.Name()] = true
			}
		}
	}

	// framework/skills/* → ulk-<name>
	ulkSkillsSrc := filepath.Join(sourceDir, "framework", "skills")
	entries, _ := os.ReadDir(ulkSkillsSrc)
	for _, e := range entries {
		if e.IsDir() && fileExists(filepath.Join(ulkSkillsSrc, e.Name(), "SKILL.md")) {
			out["ulk-"+e.Name()] = true
		}
	}

	return out
}
