package cmd

import (
	"runtime"
	"testing"

	"github.com/izo/ulk/internal/registry"
)

func sampleRegistry() *registry.CLIRegistry {
	return &registry.CLIRegistry{
		Version: "test",
		Tools: []registry.CLITool{
			{Name: "rtk", Command: "rtk", Priority: "required",
				Install: registry.CLIInstall{MacOS: "brew install rtk", Linux: "curl ... | sh"}},
			{Name: "pandoc", Command: "pandoc", Priority: "required",
				Install: registry.CLIInstall{MacOS: "brew install pandoc", Linux: "apt install pandoc"}},
			{Name: "gh", Command: "gh", Priority: "recommended",
				Install: registry.CLIInstall{MacOS: "brew install gh", Linux: "apt install gh"}},
			{Name: "neonctl", Command: "neonctl", Priority: "optional",
				Install: registry.CLIInstall{MacOS: "npm install -g neonctl", Linux: "npm install -g neonctl"}},
		},
	}
}

// ── filterByPriority ────────────────────────────────────────────────────────

func TestFilterByPriorityAll(t *testing.T) {
	got := filterByPriority(sampleRegistry(), false, false, true)
	if len(got) != 4 {
		t.Errorf("--all must return every tool, got %d", len(got))
	}
}

func TestFilterByPriorityOnlyRequired(t *testing.T) {
	got := filterByPriority(sampleRegistry(), true, false, false)
	if len(got) != 2 {
		t.Fatalf("only-required must return required tools, got %d", len(got))
	}
	for _, t2 := range got {
		if t2.Priority != "required" {
			t.Errorf("only-required leaked %s (priority=%s)", t2.Name, t2.Priority)
		}
	}
}

func TestFilterByPriorityWithRecommended(t *testing.T) {
	got := filterByPriority(sampleRegistry(), false, true, false)
	if len(got) != 3 {
		t.Errorf("with-recommended must include required + recommended (3), got %d", len(got))
	}
}

func TestFilterByPriorityDefault(t *testing.T) {
	// No flags → required + recommended (same as withRecommended).
	got := filterByPriority(sampleRegistry(), false, false, false)
	if len(got) != 3 {
		t.Errorf("default must return required+recommended (3), got %d", len(got))
	}
	for _, t2 := range got {
		if t2.Priority == "optional" {
			t.Errorf("default must not include optional, got %s", t2.Name)
		}
	}
}

// ── installCmdFor ───────────────────────────────────────────────────────────

func TestInstallCmdForCurrentPlatform(t *testing.T) {
	tool := registry.CLITool{
		Install: registry.CLIInstall{
			MacOS: "brew install foo",
			Linux: "apt install foo",
		},
	}
	got := installCmdFor(tool)
	switch runtime.GOOS {
	case "darwin":
		if got != "brew install foo" {
			t.Errorf("on darwin expected MacOS install, got %q", got)
		}
	case "linux":
		if got != "apt install foo" {
			t.Errorf("on linux expected Linux install, got %q", got)
		}
	default:
		// Other GOOS (windows etc.) returns Linux as fallback per implementation.
		if got != "apt install foo" {
			t.Errorf("on %s expected linux fallback, got %q", runtime.GOOS, got)
		}
	}
}

func TestInstallCmdForEmpty(t *testing.T) {
	tool := registry.CLITool{}
	if got := installCmdFor(tool); got != "" {
		t.Errorf("expected empty install command for empty tool, got %q", got)
	}
}
