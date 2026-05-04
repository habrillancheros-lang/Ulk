package installer

import (
	"fmt"
	"path/filepath"

	"github.com/izo/ulk/internal/config"
)

// HookModule merges a hook JSON fixture into ~/.claude/settings.json.
// Phase 2 will extend it to also copy a shell script to ~/.claude/hooks/.
type HookModule struct {
	base
	configSrc string // filename inside .claude/hooks-examples/
}

func (m *HookModule) Install(ctx *Context) error {
	src := filepath.Join(ctx.SourceDir, ".claude", "hooks-examples", m.configSrc)
	settings := filepath.Join(ctx.ClaudeDir, "settings.json")

	if !fileExists(src) {
		ctx.progress(m.label, "fixture introuvable — ignoré")
		return nil
	}
	if ctx.DryRun {
		ctx.progress(m.label, "[dry-run] merge hooks")
		return nil
	}
	if err := config.MergeHooks(src, settings); err != nil {
		return fmt.Errorf("merge %s: %w", m.configSrc, err)
	}
	ctx.progress(m.label, "hooks fusionnés dans settings.json")
	return nil
}

func (m *HookModule) Uninstall(_ *Context) error {
	// Hook removal requires JSON editing; handled separately.
	return nil
}
