package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestRunMAProvisionDryRun exercises the bulk of runMAProvision without
// touching the real Anthropic API. Setup:
//   1. cd into a tmp dir
//   2. seed framework/managed-agents/<name>.agent.yaml with priority agent
//   3. set --dry-run so we never POST
func TestRunMAProvisionDryRun(t *testing.T) {
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	t.Setenv("ANTHROPIC_API_KEY", "")

	maDir := filepath.Join(tmp, "framework", "managed-agents")
	_ = os.MkdirAll(maDir, 0755)
	// One priority agent + one non-priority agent (filtered out).
	_ = os.WriteFile(filepath.Join(maDir, "ed209.agent.yaml"), []byte(
		`name: ed209
description: 'Security audit'
model: claude-opus-4-7
tools:
  - bash
`), 0644)
	_ = os.WriteFile(filepath.Join(maDir, "noisy.agent.yaml"), []byte(
		`name: noisy
description: 'Should be filtered out'
`), 0644)

	c := &cobra.Command{Use: "ma-provision"}
	c.Flags().Bool("dry-run", false, "")
	c.Flags().String("agent", "", "")
	_ = c.Flags().Set("dry-run", "true")

	out := captureStdout(func() {
		err := runMAProvision(c, nil)
		if err != nil {
			t.Fatalf("dry-run provision must succeed, got %v", err)
		}
	})

	if !strings.Contains(out, "[dry-run]") {
		t.Errorf("expected dry-run banner, got: %s", out)
	}
	if !strings.Contains(out, "ed209") {
		t.Errorf("priority agent ed209 must appear, got: %s", out)
	}
	if strings.Contains(out, "noisy") {
		t.Errorf("non-priority agent should be filtered, got: %s", out)
	}
}

// TestRunMAProvisionAgentFilter forces the --agent path which bypasses the
// priority filter and considers any agent matching by name.
func TestRunMAProvisionAgentFilter(t *testing.T) {
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	t.Setenv("ANTHROPIC_API_KEY", "")

	maDir := filepath.Join(tmp, "framework", "managed-agents")
	_ = os.MkdirAll(maDir, 0755)
	_ = os.WriteFile(filepath.Join(maDir, "myagent.agent.yaml"), []byte(
		`name: myagent
description: 'Custom'
`), 0644)

	c := &cobra.Command{Use: "ma-provision"}
	c.Flags().Bool("dry-run", false, "")
	c.Flags().String("agent", "", "")
	_ = c.Flags().Set("dry-run", "true")
	_ = c.Flags().Set("agent", "myagent")

	out := captureStdout(func() {
		_ = runMAProvision(c, nil)
	})
	if !strings.Contains(out, "myagent") {
		t.Errorf("expected myagent in dry-run output, got: %s", out)
	}
}

// TestRunMAProvisionAlreadyProvisioned exercises the "already provisioned"
// branch by pre-seeding ids.json with the agent's id.
func TestRunMAProvisionAlreadyProvisioned(t *testing.T) {
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	t.Setenv("ANTHROPIC_API_KEY", "")

	maDir := filepath.Join(tmp, "framework", "managed-agents")
	_ = os.MkdirAll(maDir, 0755)
	_ = os.WriteFile(filepath.Join(maDir, "ed209.agent.yaml"), []byte(`name: ed209`), 0644)

	idsDir := filepath.Join(tmp, ".ulk", "managed-agents")
	_ = os.MkdirAll(idsDir, 0755)
	_ = os.WriteFile(filepath.Join(idsDir, "ids.json"),
		[]byte(`{"agents":{"ed209":"agent_existing_id_42"}}`), 0644)

	c := &cobra.Command{Use: "ma-provision"}
	c.Flags().Bool("dry-run", false, "")
	c.Flags().String("agent", "", "")
	_ = c.Flags().Set("dry-run", "true")

	out := captureStdout(func() {
		_ = runMAProvision(c, nil)
	})
	if !strings.Contains(out, "already provisioned") {
		t.Errorf("expected already-provisioned message, got: %s", out)
	}
	if !strings.Contains(out, "agent_existing_id_42") {
		t.Errorf("expected existing id in output, got: %s", out)
	}
}
