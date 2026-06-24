package installer

import (
	"os"
	"path/filepath"
)

// RulesModule copies path-scoped rule files from the ulk source repo's
// .claude/rules/<subdir>/ into ~/.claude/rules/<subdir>/.
// Rules are loaded by Claude Code per-project when the active file matches
// the paths: glob declared in each rule file's frontmatter.
type RulesModule struct {
	base
	srcSubdir string // relative to SourceDir/.claude/rules/
	dstSubdir string // relative to ClaudeDir/rules/
}

func (m *RulesModule) Install(ctx *Context) error {
	src := filepath.Join(ctx.SourceDir, ".claude", "rules", m.srcSubdir)
	if _, err := os.Stat(src); os.IsNotExist(err) {
		ctx.progress(m.label, "source introuvable — ignoré")
		return nil
	}
	dst := filepath.Join(ctx.ClaudeDir, "rules", m.dstSubdir)
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	if err := fsCopyDir(src, dst, ctx.DryRun); err != nil {
		return err
	}
	ctx.progress(m.label, "rules installées dans ~/.claude/rules/"+m.dstSubdir)
	return nil
}

func (m *RulesModule) Uninstall(ctx *Context) error {
	for _, g := range m.removeGlobs {
		matches, _ := filepath.Glob(filepath.Join(ctx.ClaudeDir, g))
		for _, match := range matches {
			_ = fsRemoveAll(match, ctx.DryRun) // best-effort during uninstall
		}
	}
	return nil
}
