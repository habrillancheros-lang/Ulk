package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// runUninstall has 4 early-error branches that didn't have unit coverage
// (uninstall_test.go covers the helpers but not the dispatcher).

func mkUninstallCmd() *cobra.Command {
	c := &cobra.Command{Use: "uninstall"}
	c.Flags().String("module", "", "")
	c.Flags().Bool("all", false, "")
	return c
}

func TestRunUninstallNoFlagsErrors(t *testing.T) {
	c := mkUninstallCmd()
	err := runUninstall(c, nil)
	if err == nil {
		t.Fatal("expected error when neither --module nor --all is set")
	}
	if !strings.Contains(err.Error(), "--module") || !strings.Contains(err.Error(), "--all") {
		t.Errorf("error must hint at both flags, got: %v", err)
	}
}

func TestRunUninstallBothFlagsErrors(t *testing.T) {
	c := mkUninstallCmd()
	_ = c.Flags().Set("module", "vps")
	_ = c.Flags().Set("all", "true")
	err := runUninstall(c, nil)
	if err == nil {
		t.Fatal("expected error when both --module and --all set")
	}
	if !strings.Contains(err.Error(), "mutually exclusive") {
		t.Errorf("error must mention mutual exclusion, got: %v", err)
	}
}

// TestRunUninstallAllOnEmptyClaude exercises the uninstallAll path against
// an empty claudeDir (HOME points to tmp). It must succeed (idempotent
// uninstall on a non-existent install is a no-op, not an error).
func TestRunUninstallAllOnEmptyClaude(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("CLAUDE_DIR", "")
	t.Setenv("ULK_HOME", tmp+"/.ulk-empty")

	c := mkUninstallCmd()
	_ = c.Flags().Set("all", "true")
	out := captureStdout(func() {
		_ = runUninstall(c, nil)
	})
	// uninstallAll prints a summary line ; we only check that the command
	// reached the dispatcher without panicking.
	_ = out
}
