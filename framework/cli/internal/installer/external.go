package installer

import (
	"fmt"
	"os/exec"
	"strings"
)

// ExternalModule installs a tool via an external CLI (npm, npx, pip…).
// If msgOnly is true, it only prints installation instructions without running anything.
// If dep is set and the required CLI is missing, it prints a hint and skips.
// If skipIfInstalled is set and that command is found in PATH, the install is skipped (idempotent).
type ExternalModule struct {
	base
	dep             string   // required CLI dependency (checked via exec.LookPath)
	runCmd          []string // command to execute when dep is found
	msgOnly         bool     // skip execution, print message instead
	message         string   // informational message (used when msgOnly or on dep-miss)
	skipIfInstalled string   // if non-empty, skip install when this command is already in PATH
}

func (m *ExternalModule) Install(ctx *Context) error {
	if m.msgOnly {
		ctx.progress(m.label, m.message)
		return nil
	}

	if m.skipIfInstalled != "" {
		if _, err := exec.LookPath(m.skipIfInstalled); err == nil {
			ctx.progress(m.label, "déjà installé")
			return nil
		}
	}

	if m.dep != "" {
		if _, err := exec.LookPath(m.dep); err != nil {
			hint := m.message
			if hint == "" {
				hint = fmt.Sprintf("%s requis (introuvable)", m.dep)
			}
			ctx.progress(m.label, hint)
			return nil
		}
	}

	if ctx.DryRun {
		ctx.progress(m.label, "[dry-run] "+strings.Join(m.runCmd, " "))
		return nil
	}

	cmd := exec.Command(m.runCmd[0], m.runCmd[1:]...)
	if out, err := cmd.CombinedOutput(); err != nil {
		detail := strings.TrimSpace(string(out))
		ctx.Result.Tools = append(ctx.Result.Tools, ToolOutcome{
			Bundle: "external",
			Tool:   m.label,
			Status: "failed",
			Detail: detail,
		})
		ctx.progress(m.label, "⚠ installation échouée (non bloquant)")
		return nil
	}
	ctx.progress(m.label, "installé")
	return nil
}

func (m *ExternalModule) Uninstall(_ *Context) error { return nil }
