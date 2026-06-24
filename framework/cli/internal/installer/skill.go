package installer

import (
	"os"
	"path/filepath"
)

// SkillModule installs a community skill bundle from framework/community-skills/
// into ~/.claude/skills/ with the given prefix.
type SkillModule struct {
	base
	communitySubdir string   // subdir inside framework/community-skills/
	skillPrefix     string   // prefix for ~/.claude/skills/<prefix>*
	extras          []string // additional subdirs to install beside the skill (e.g. a11y "references", "scripts")
}

func (m *SkillModule) Install(ctx *Context) error {
	cs := filepath.Join(ctx.SourceDir, "framework", "community-skills")
	src := filepath.Join(cs, m.communitySubdir)
	if _, err := os.Stat(src); os.IsNotExist(err) {
		ctx.progress(m.label, "source introuvable — ignoré")
		return nil
	}
	if err := fsSkillDir(ctx, src, m.skillPrefix, m.label); err != nil {
		return err
	}
	for _, extra := range m.extras {
		extraSrc := filepath.Join(src, extra)
		if _, err := os.Stat(extraSrc); err == nil {
			fsCopyDir(extraSrc, filepath.Join(ctx.SkillsDir, extra), ctx.DryRun)
		}
	}
	return nil
}

func (m *SkillModule) Uninstall(ctx *Context) error {
	for _, g := range m.removeGlobs {
		matches, _ := filepath.Glob(filepath.Join(ctx.ClaudeDir, g))
		for _, match := range matches {
			_ = fsRemoveAll(match, ctx.DryRun) // best-effort during uninstall
		}
	}
	return nil
}
