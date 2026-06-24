package installer

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/izo/ulk/internal/registry"
)

// installTimeout caps each individual tool install (brew/npm/pip…). Past this
// the subprocess is killed and reported as failed. Prevents indefinite hangs
// on slow mirrors, sudo prompts, or cache rebuilds.
const installTimeout = 5 * time.Minute

// BundleModule installs a set of CLI tools from cli-registry.json
// that share one or more category tags. Tools already present are skipped.
type BundleModule struct {
	base
	categories []string // registry categories to include (e.g. ["container"])
}

const registryRelPath = "framework/tools/cli-registry.json"

func (m *BundleModule) Install(ctx *Context) error {
	regPath := filepath.Join(ctx.SourceDir, registryRelPath)
	reg, err := registry.LoadCLIRegistry(regPath)
	if err != nil {
		ctx.progress(m.label, fmt.Sprintf("registre introuvable: %v", err))
		return nil
	}

	tools := reg.ByCategories(m.categories...)
	if len(tools) == 0 {
		ctx.progress(m.label, "aucun outil trouvé pour cette catégorie")
		return nil
	}

	installed, skipped, failed := 0, 0, 0
	var failures []string
	for _, t := range tools {
		toolName := t.Command

		if _, err := exec.LookPath(t.Command); err == nil {
			skipped++
			ctx.progressTool(toolName, subStatusSkipped, "already present")
			m.record(ctx, toolName, subStatusSkipped, "already present", "")
			continue
		}
		if altFound(t.AltCheckPaths) {
			skipped++
			ctx.progressTool(toolName, subStatusSkipped, "already present")
			m.record(ctx, toolName, subStatusSkipped, "already present", "")
			continue
		}
		installCmd := m.installCmd(t)
		if installCmd == "" {
			skipped++
			ctx.progressTool(toolName, subStatusSkipped, "no install recipe for this OS")
			m.record(ctx, toolName, subStatusSkipped, "no install recipe for this OS", "")
			continue
		}
		if ctx.DryRun {
			ctx.progressTool(toolName, subStatusSkipped, "[dry-run] "+installCmd)
			skipped++
			m.record(ctx, toolName, subStatusSkipped, "[dry-run] "+installCmd, "")
			continue
		}
		if !InstallCmdAllowed(installCmd) {
			lead := "?"
			if fields := strings.Fields(installCmd); len(fields) > 0 {
				lead = fields[0]
			}
			failed++
			msg := fmt.Sprintf("refused: %q is not an allowed installer", lead)
			failures = append(failures, fmt.Sprintf("%s: %s", t.Command, msg))
			ctx.progressTool(toolName, subStatusFailed, msg)
			m.record(ctx, toolName, subStatusFailed, msg, installCmd)
			continue
		}
		// Announce the in-flight install so the TUI can show a live arrow
		// next to the tool while brew/npm/pip churn. The same toolName key
		// is reused on the final event, replacing this entry in place.
		ctx.progressTool(toolName, subStatusInstalling, "")
		if err := runInstallCmd(installCmd); err != nil {
			failed++
			failures = append(failures, fmt.Sprintf("%s: %s", t.Command, err))
			ctx.progressTool(toolName, subStatusFailed, err.Error())
			m.record(ctx, toolName, subStatusFailed, err.Error(), installCmd)
		} else {
			installed++
			ctx.progressTool(toolName, subStatusInstalled, "")
			m.record(ctx, toolName, subStatusInstalled, "", "")
		}
	}

	summary := fmt.Sprintf("%d installed · %d skipped · %d failed", installed, skipped, failed)
	if len(failures) > 0 {
		summary += " — " + strings.Join(failures, "; ")
	}
	ctx.progress(m.label, summary)
	return nil
}

// Sub-step status strings — kept here (string literals, not imports) so the
// installer package stays free of TUI dependencies. The TUI exports the same
// constants for consumers of SubStepMsg; both sides must agree on the values.
const (
	subStatusInstalling = "installing"
	subStatusInstalled  = "installed"
	subStatusSkipped    = "skipped"
	subStatusFailed     = "failed"
)

// runInstallCmd executes one install command with a hard timeout and captures
// stderr so failures surface in the bundle summary instead of dying silently.
//
// We detach from the controlling terminal (Setsid) so any subprocess that
// tries to read /dev/tty for a sudo password fails immediately with a clear
// stderr message, rather than silently hanging behind the TUI repaint where
// the user can't see the prompt. The package manager env vars below also
// suppress interactive confirmations when the recipe doesn't shell out to
// sudo.
func runInstallCmd(installCmd string) error {
	execCtx, cancel := context.WithTimeout(context.Background(), installTimeout)
	defer cancel()

	var stderr bytes.Buffer
	cmd := exec.CommandContext(execCtx, "sh", "-c", installCmd)
	cmd.Stderr = &stderr
	cmd.Env = noninteractiveEnv()
	detachFromTTY(cmd)
	// Stdin/Stdout default to os.DevNull when nil, so brew/pip/npm cannot
	// block on a missing TTY for sudo prompts or interactive confirmations.

	runErr := cmd.Run()
	if runErr == nil {
		return nil
	}
	if execCtx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("timeout after %s", installTimeout)
	}
	msg := strings.TrimSpace(stderr.String())
	if msg == "" {
		return runErr
	}
	// Rewrite the cryptic sudo-without-tty message into something a user
	// can act on. Anything matching the known patterns becomes a single
	// hint they can paste back into a real shell.
	if requiresSudo(msg) {
		return fmt.Errorf("requires sudo — run manually: %s", installCmd)
	}
	// Keep the summary line readable: collapse newlines, cap length.
	msg = strings.Join(strings.Fields(msg), " ")
	if len(msg) > 120 {
		msg = msg[:117] + "…"
	}
	return fmt.Errorf("%s", msg)
}

// noninteractiveEnv builds an env block that prevents package managers from
// blocking on confirmation prompts or auto-updates while we run from the TUI.
// We start from the inherited env so PATH/HOME stay correct.
func noninteractiveEnv() []string {
	env := os.Environ()
	env = append(env,
		"DEBIAN_FRONTEND=noninteractive",
		"NEEDRESTART_MODE=a",
		"NEEDRESTART_SUSPEND=1",
		"HOMEBREW_NO_AUTO_UPDATE=1",
		"HOMEBREW_NO_INSTALL_CLEANUP=1",
		"HOMEBREW_NO_ENV_HINTS=1",
		"PIP_DISABLE_PIP_VERSION_CHECK=1",
		"NPM_CONFIG_FUND=false",
		"CI=1",
	)
	return env
}

// requiresSudo recognises the few stderr patterns sudo emits when there is
// no controlling terminal. Anything matching means the user has to run the
// install command themselves, outside the TUI.
func requiresSudo(stderr string) bool {
	lower := strings.ToLower(stderr)
	signals := []string{
		"sudo: a terminal is required",
		"sudo: a password is required",
		"sudo: no tty present",
		"askpass",
	}
	for _, s := range signals {
		if strings.Contains(lower, s) {
			return true
		}
	}
	return false
}

// record appends the per-tool outcome to the run-wide Result so the final
// recap can group results across all bundles. recipe carries the install
// command for failed tools so the Done screen can propose a fix.
// allowedInstallers is the canonical allowlist of leading binaries for CLI
// install recipes. See InstallCmdAllowed for the rationale.
var allowedInstallers = map[string]bool{
	"brew": true, "tap": true, "npm": true, "npx": true, "pnpm": true,
	"yarn": true, "pip": true, "pip3": true, "pipx": true, "uv": true,
	"cargo": true, "go": true, "gem": true, "bundle": true, "dotnet": true,
	"curl": true, "wget": true, "sh": true, "bash": true, "sudo": true,
	"apt": true, "apt-get": true, "snap": true, "port": true, "mas": true,
	"gh": true, "ollama": true,
}

// InstallCmdAllowed reports whether the recipe's leading token is a known
// installer. Empty recipes are rejected. This is the shared guard for both
// the bundle install path (BundleModule.Install) and cmd/install_deps.go.
// It is defense-in-depth: a tampered registry entry like "rm -rf /" is
// rejected, while legitimate package-manager recipes pass through. It does
// not protect against injection within an allowed recipe (e.g. "brew install
// x; evil") — interactive confirmation remains the second barrier.
func InstallCmdAllowed(installCmd string) bool {
	fields := strings.Fields(installCmd)
	if len(fields) == 0 {
		return false
	}
	return allowedInstallers[fields[0]]
}

func (m *BundleModule) record(ctx *Context, tool, status, detail, recipe string) {
	if ctx.Result == nil {
		return
	}
	ctx.Result.Tools = append(ctx.Result.Tools, ToolOutcome{
		Bundle: m.Key(),
		Tool:   tool,
		Status: status,
		Detail: detail,
		Recipe: recipe,
	})
}

func (m *BundleModule) installCmd(t registry.CLITool) string {
	if runtime.GOOS == "darwin" {
		return t.Install.MacOS
	}
	return t.Install.Linux
}

func (m *BundleModule) Uninstall(_ *Context) error { return nil }

// altFound returns true if any of the given filesystem paths exists.
// Used to detect tools installed outside PATH (e.g. /Applications/Docker.app).
func altFound(paths []string) bool {
	for _, p := range paths {
		if _, err := os.Stat(os.ExpandEnv(p)); err == nil {
			return true
		}
	}
	return false
}
