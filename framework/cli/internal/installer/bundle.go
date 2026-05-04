package installer

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/izo/ulk/internal/registry"
)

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
		if err := exec.Command("sh", "-c", installCmd).Run(); err != nil {
			failed++
		} else {
			installed++
		}
	}

	ctx.progress(m.label, fmt.Sprintf("%d installed · %d skipped · %d failed", installed, skipped, failed))
	return nil
}

func (m *BundleModule) installCmd(t registry.CLITool) string {
	if runtime.GOOS == "darwin" {
		return t.Install.MacOS
	}
	return t.Install.Linux
}

func (m *BundleModule) Uninstall(_ *Context) error { return nil }
