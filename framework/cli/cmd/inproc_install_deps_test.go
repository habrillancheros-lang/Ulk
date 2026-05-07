package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestRunInstallDepsSourceMissing(t *testing.T) {
	t.Setenv("ULK_SOURCE", "/definitely-nowhere-xyz")
	c := &cobra.Command{Use: "install-deps"}
	c.Flags().Bool("required", false, "")
	c.Flags().Bool("recommended", false, "")
	c.Flags().Bool("all", false, "")
	c.Flags().Bool("yes", false, "")
	c.Flags().String("source", "", "")
	_ = c.Flags().Set("source", "/nonexistent/dir")

	err := runInstallDeps(c, nil)
	if err == nil {
		t.Fatal("expected error for missing source dir")
	}
	if !strings.Contains(err.Error(), "cannot locate ulk source") {
		t.Errorf("error must point to source dir issue, got: %v", err)
	}
}

func TestRunInstallDepsRegistryMissing(t *testing.T) {
	tmp := t.TempDir()
	// Make it look like an ulk source dir (has framework/commands).
	_ = os.MkdirAll(filepath.Join(tmp, "framework", "commands"), 0755)

	c := &cobra.Command{Use: "install-deps"}
	c.Flags().Bool("required", false, "")
	c.Flags().Bool("recommended", false, "")
	c.Flags().Bool("all", false, "")
	c.Flags().Bool("yes", false, "")
	c.Flags().String("source", "", "")
	_ = c.Flags().Set("source", tmp)

	err := runInstallDeps(c, nil)
	if err == nil {
		t.Fatal("expected error for missing cli-registry.json")
	}
	if !strings.Contains(err.Error(), "cli-registry.json") {
		t.Errorf("error must mention cli-registry.json, got: %v", err)
	}
}

func TestRunInstallDepsEmptyFilter(t *testing.T) {
	tmp := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmp, "framework", "commands"), 0755)
	_ = os.MkdirAll(filepath.Join(tmp, "framework", "tools"), 0755)

	// Registry with only optional tools — neither --required nor default
	// selects them, so the priority filter returns empty.
	regJSON := `{"version":"1","tools":[
        {"name":"x","command":"x","priority":"optional",
         "install":{"macos":"true","linux":"true"}}]}`
	regPath := filepath.Join(tmp, "framework", "tools", "cli-registry.json")
	_ = os.WriteFile(regPath, []byte(regJSON), 0644)

	c := &cobra.Command{Use: "install-deps"}
	c.Flags().Bool("required", false, "")
	c.Flags().Bool("recommended", false, "")
	c.Flags().Bool("all", false, "")
	c.Flags().Bool("yes", false, "")
	c.Flags().String("source", "", "")
	_ = c.Flags().Set("source", tmp)
	_ = c.Flags().Set("required", "true")

	out := captureStdout(func() {
		_ = runInstallDeps(c, nil)
	})
	if !strings.Contains(out, "No tools match") {
		t.Errorf("expected 'No tools match' message, got: %s", out)
	}
}

func TestRunInstallDepsAllPresent(t *testing.T) {
	tmp := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmp, "framework", "commands"), 0755)
	_ = os.MkdirAll(filepath.Join(tmp, "framework", "tools"), 0755)

	// Tool whose `command` definitely exists on every supported platform: sh.
	regJSON := `{"version":"1","tools":[
        {"name":"sh","command":"sh","priority":"required",
         "install":{"macos":"echo present","linux":"echo present"}}]}`
	regPath := filepath.Join(tmp, "framework", "tools", "cli-registry.json")
	_ = os.WriteFile(regPath, []byte(regJSON), 0644)

	c := &cobra.Command{Use: "install-deps"}
	c.Flags().Bool("required", false, "")
	c.Flags().Bool("recommended", false, "")
	c.Flags().Bool("all", false, "")
	c.Flags().Bool("yes", false, "")
	c.Flags().String("source", "", "")
	_ = c.Flags().Set("source", tmp)
	_ = c.Flags().Set("required", "true")

	out := captureStdout(func() {
		_ = runInstallDeps(c, nil)
	})
	if !strings.Contains(out, "already installed") {
		t.Errorf("expected 'already installed' message when all tools present, got: %s", out)
	}
}
