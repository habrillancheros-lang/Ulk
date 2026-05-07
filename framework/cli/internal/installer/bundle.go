package installer

import (
	"bytes"
	"context"
	"fmt"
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
		if _, err := exec.LookPath(t.Command); err == nil {
			skipped++
			continue
		}
		installCmd := m.installCmd(t)
		if installCmd == "" {
			skipped++
			continue
		}
		if ctx.DryRun {
			ctx.progress(m.label, fmt.Sprintf("[dry-run] %s", installCmd))
			skipped++
			continue
		}
		if err := runInstallCmd(installCmd); err != nil {
			failed++
			failures = append(failures, fmt.Sprintf("%s: %s", t.Command, err))
		} else {
			installed++
		}
	}

	summary := fmt.Sprintf("%d installed · %d skipped · %d failed", installed, skipped, failed)
	if len(failures) > 0 {
		summary += " — " + strings.Join(failures, "; ")
	}
	ctx.progress(m.label, summary)
	return nil
}

// runInstallCmd executes one install command with a hard timeout and captures
// stderr so failures surface in the bundle summary instead of dying silently.
func runInstallCmd(installCmd string) error {
	execCtx, cancel := context.WithTimeout(context.Background(), installTimeout)
	defer cancel()

	var stderr bytes.Buffer
	cmd := exec.CommandContext(execCtx, "sh", "-c", installCmd)
	cmd.Stderr = &stderr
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
	// Keep the summary line readable: collapse newlines, cap length.
	msg = strings.Join(strings.Fields(msg), " ")
	if len(msg) > 120 {
		msg = msg[:117] + "…"
	}
	return fmt.Errorf("%s", msg)
}

func (m *BundleModule) installCmd(t registry.CLITool) string {
	if runtime.GOOS == "darwin" {
		return t.Install.MacOS
	}
	return t.Install.Linux
}

func (m *BundleModule) Uninstall(_ *Context) error { return nil }
