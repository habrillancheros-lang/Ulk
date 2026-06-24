package installer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/izo/ulk/internal/config"
)

// ConfigModule handles modules that write into settings.json or settings.local.json,
// optionally copying a script file to claudeDir first.
type ConfigModule struct {
	base
	// Script copy: framework/tools/<scriptSrc> → <claudeDir>/<scriptDst>
	scriptSrc string
	scriptDst string
	// If true, inject settings["statusLine"] pointing to scriptDst after copying.
	injectStatusLine bool
	// If envKey is set, inject envKey=envVal into settings.local.json["env"].
	envKey string
	envVal string
}

func (m *ConfigModule) Install(ctx *Context) error {
	if m.scriptSrc != "" {
		src := filepath.Join(ctx.SourceDir, "framework", "tools", m.scriptSrc)
		if !fileExists(src) {
			ctx.progress(m.label, fmt.Sprintf("script %s introuvable — ignoré", m.scriptSrc))
			return nil
		}
		if !ctx.DryRun {
			dst := filepath.Join(ctx.ClaudeDir, m.scriptDst)
			if err := fsCopyFile(src, dst); err != nil {
				return fmt.Errorf("copy %s: %w", m.scriptSrc, err)
			}
			if err := os.Chmod(dst, 0755); err != nil {
				return fmt.Errorf("chmod %s: %w", m.scriptDst, err)
			}
		}
	}

	if ctx.DryRun {
		ctx.progress(m.label, "[dry-run] config injectée")
		return nil
	}

	if m.injectStatusLine && m.scriptDst != "" {
		scriptPath := filepath.Join(ctx.ClaudeDir, m.scriptDst)
		settings := filepath.Join(ctx.ClaudeDir, "settings.json")
		if err := config.InjectStatusLine(settings, scriptPath); err != nil {
			return fmt.Errorf("inject statusLine: %w", err)
		}
	}

	if m.envKey != "" {
		settingsLocal := filepath.Join(ctx.ClaudeDir, "settings.local.json")
		if err := config.SetEnvVar(settingsLocal, m.envKey, m.envVal); err != nil {
			return fmt.Errorf("set env %s: %w", m.envKey, err)
		}
	}

	ctx.progress(m.label, "configuré")
	return nil
}

func (m *ConfigModule) Uninstall(ctx *Context) error {
	if m.scriptDst != "" {
		_ = fsRemoveAll(filepath.Join(ctx.ClaudeDir, m.scriptDst), ctx.DryRun) // best-effort during uninstall
	}
	return nil
}
