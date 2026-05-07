package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// These tests exercise the early "no installation" branches of the short
// command runners (runMigrate / runRollback / runUpdate). They are valuable
// not for production correctness — that's covered by integration tests —
// but for unit-level coverage of the error-path code that survives the
// `go test -coverprofile` instrumentation.

func mkCobraCmd(boolFlags []string) *cobra.Command {
	c := &cobra.Command{Use: "x"}
	for _, name := range boolFlags {
		c.Flags().Bool(name, false, "")
	}
	c.Flags().String("source", "", "")
	return c
}

func TestRunMigrateNoInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_HOME", "/nonexistent")
	c := mkCobraCmd([]string{"dry-run"})
	err := runMigrate(c, nil)
	if err == nil {
		t.Fatal("expected error when state.json missing")
	}
	if !strings.Contains(err.Error(), "state.json not found") {
		t.Errorf("error must mention missing state.json, got %v", err)
	}
}

func TestRunRollbackNoInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_HOME", "/nonexistent")
	c := mkCobraCmd([]string{"dry-run"})
	err := runRollback(c, nil)
	if err == nil {
		t.Fatal("expected error when state.json missing")
	}
	if !strings.Contains(err.Error(), "state.json not found") {
		t.Errorf("error must mention missing state.json, got %v", err)
	}
}

func TestRunUpdateNoInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_HOME", "/nonexistent")
	c := mkCobraCmd([]string{"check", "force"})
	err := runUpdate(c, nil)
	if err == nil {
		t.Fatal("expected error when state.json missing")
	}
	if !strings.Contains(err.Error(), "no installation found") {
		t.Errorf("error must mention missing installation, got %v", err)
	}
}

// allKeys helper from update.go — pure func, easy to verify.
func TestAllKeys(t *testing.T) {
	got := allKeys(map[string]string{"a": "1", "b": "2", "c": "3"})
	if len(got) != 3 {
		t.Errorf("expected 3 keys, got %d (%v)", len(got), got)
	}
	got = allKeys(nil)
	if len(got) != 0 {
		t.Errorf("nil map must yield empty slice, got %v", got)
	}
}
