package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunInstallSourceMissing exercises the early "cannot locate source"
// branch of runInstall via the existing installCmd (which already has all
// flags registered, no need to re-mirror them).
func TestRunInstallSourceMissing(t *testing.T) {
	t.Setenv("ULK_SOURCE", "/definitely-nowhere")
	t.Setenv("HOME", t.TempDir())

	// Force resolveSourceDir to fail by overriding --source AND moving cwd
	// somewhere with no framework/commands.
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	_ = os.Chdir(t.TempDir())

	_ = installCmd.Flags().Set("source", "/nonexistent/path")
	defer func() { _ = installCmd.Flags().Set("source", "") }()

	err := runInstall(installCmd, nil)
	if err == nil {
		t.Fatal("expected error when source dir cannot be located")
	}
	if !strings.Contains(err.Error(), "cannot locate ulk source") {
		t.Errorf("error must mention source dir, got: %v", err)
	}
}

// TestRunInstallDryRunInProcess covers ~50 lines of runInstall by exercising
// the parseFlags → resolveSourceDir → loadOrNewState → applyFlags →
// applyProfile → printModules path. We make the cwd look like an ulk repo
// source by creating framework/commands, and force --dry-run + --no-tui to
// avoid the wizard and any actual writes.
func TestRunInstallDryRunInProcess(t *testing.T) {
	tmp := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmp, "framework", "commands"), 0755)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_SOURCE", tmp)
	t.Setenv("ULK_HOME", filepath.Join(tmp, ".ulk-fake"))

	// All install flags are pre-registered on installCmd via init().
	_ = installCmd.Flags().Set("dry-run", "true")
	_ = installCmd.Flags().Set("no-tui", "true")
	defer func() {
		_ = installCmd.Flags().Set("dry-run", "false")
		_ = installCmd.Flags().Set("no-tui", "false")
	}()

	out := captureStdout(func() {
		err := runInstall(installCmd, nil)
		if err != nil {
			t.Fatalf("dry-run install failed: %v", err)
		}
	})
	if !strings.Contains(out, "[dry-run]") {
		t.Errorf("expected dry-run banner, got: %s", out)
	}
	if !strings.Contains(out, "Modules:") {
		t.Errorf("expected printModules output, got: %s", out)
	}
}
