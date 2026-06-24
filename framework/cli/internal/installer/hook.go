package installer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/izo/ulk/internal/config"
)

// HookModule merges a hook JSON fixture into ~/.claude/settings.json
// and optionally copies a shell script to ~/.claude/hooks/.
type HookModule struct {
	base
	scriptSrc string // filename inside framework/tools/hooks/ (empty = inline hook, no .sh needed)
	configSrc string // filename inside .claude/hooks-examples/
}

func (m *HookModule) Install(ctx *Context) error {
	if m.scriptSrc != "" {
		if err := m.installScript(ctx); err != nil {
			return err
		}
	}

	cfgSrc := filepath.Join(ctx.SourceDir, ".claude", "hooks-examples", m.configSrc)
	if !fileExists(cfgSrc) {
		ctx.progress(m.label, "fixture introuvable — ignoré")
		return nil
	}
	if ctx.DryRun {
		ctx.progress(m.label, "[dry-run] merge hooks")
		return nil
	}

	settings := filepath.Join(ctx.ClaudeDir, "settings.json")
	if err := config.MergeHooks(cfgSrc, settings); err != nil {
		return fmt.Errorf("merge %s: %w", m.configSrc, err)
	}
	ctx.progress(m.label, "hooks fusionnés dans settings.json")
	return nil
}

func (m *HookModule) installScript(ctx *Context) error {
	src := filepath.Join(ctx.SourceDir, "framework", "tools", "hooks", m.scriptSrc)
	if !fileExists(src) {
		ctx.progress(m.label, fmt.Sprintf("script %s introuvable — ignoré", m.scriptSrc))
		return nil
	}
	if ctx.DryRun {
		return nil
	}
	dst := filepath.Join(ctx.HooksDir, m.scriptSrc)
	if err := fsCopyFile(src, dst); err != nil {
		return fmt.Errorf("copy %s: %w", m.scriptSrc, err)
	}
	return os.Chmod(dst, 0755)
}

func (m *HookModule) Uninstall(ctx *Context) error {
	if m.scriptSrc != "" {
		_ = fsRemoveAll(filepath.Join(ctx.HooksDir, m.scriptSrc), ctx.DryRun) // best-effort during uninstall
	}
	return nil
}
