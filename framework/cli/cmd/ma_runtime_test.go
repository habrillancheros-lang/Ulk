package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// ── runMA error paths ───────────────────────────────────────────────────────

func TestRunMANoAPIKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	c := &cobra.Command{Use: "ma"}
	err := runMA(c, []string{"agent-name", "hello"})
	if err == nil {
		t.Fatal("expected error when ANTHROPIC_API_KEY missing")
	}
	if !strings.Contains(err.Error(), "ANTHROPIC_API_KEY") {
		t.Errorf("wrong error message: %v", err)
	}
}

func TestRunMAListNoAPIKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	err := runMAList(nil)
	if err == nil {
		t.Fatal("expected error when ANTHROPIC_API_KEY missing")
	}
	if !strings.Contains(err.Error(), "ANTHROPIC_API_KEY") {
		t.Errorf("wrong error message: %v", err)
	}
}

func TestRunMAProvisionNoAPIKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	c := &cobra.Command{Use: "ma-provision"}
	c.Flags().Bool("dry-run", false, "")
	c.Flags().String("source", "", "")
	err := runMAProvision(c, nil)
	// Non-dry-run + no key => error.
	if err == nil {
		t.Fatal("expected error when ANTHROPIC_API_KEY missing and not --dry-run")
	}
}

// ── loadAgentIDFromFile ─────────────────────────────────────────────────────

func TestLoadAgentIDFromFileMissing(t *testing.T) {
	// Run from a tmpdir so .ulk/managed-agents/ids.json certainly doesn't exist.
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	_ = os.Chdir(t.TempDir())

	_, err := loadAgentIDFromFile("anything")
	if err == nil {
		t.Fatal("expected error when ids.json missing")
	}
	if !strings.Contains(err.Error(), "ids.json not found") {
		t.Errorf("wrong error: %v", err)
	}
}

func TestLoadAgentIDFromFileMalformed(t *testing.T) {
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	_ = os.MkdirAll(filepath.Join(tmp, ".ulk", "managed-agents"), 0755)
	_ = os.WriteFile(filepath.Join(tmp, ".ulk", "managed-agents", "ids.json"),
		[]byte(`{not valid json`), 0644)
	_, err := loadAgentIDFromFile("anything")
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}
}

func TestLoadAgentIDFromFileKnownAgent(t *testing.T) {
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	_ = os.MkdirAll(filepath.Join(tmp, ".ulk", "managed-agents"), 0755)
	_ = os.WriteFile(
		filepath.Join(tmp, ".ulk", "managed-agents", "ids.json"),
		[]byte(`{"agents":{"sargeras":"agent_xyz"}}`),
		0644,
	)
	id, err := loadAgentIDFromFile("sargeras")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "agent_xyz" {
		t.Errorf("expected agent_xyz, got %q", id)
	}
}

func TestLoadAgentIDFromFileUnknownAgent(t *testing.T) {
	prev, _ := os.Getwd()
	defer os.Chdir(prev) //nolint:errcheck
	tmp := t.TempDir()
	_ = os.Chdir(tmp)
	_ = os.MkdirAll(filepath.Join(tmp, ".ulk", "managed-agents"), 0755)
	_ = os.WriteFile(
		filepath.Join(tmp, ".ulk", "managed-agents", "ids.json"),
		[]byte(`{"agents":{"a":"id_a"}}`),
		0644,
	)
	_, err := loadAgentIDFromFile("nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown agent name")
	}
}

// ── parseSSEStream ──────────────────────────────────────────────────────────

func TestParseSSEStreamHandlesAllEventTypes(t *testing.T) {
	body := `data: {"type":"session.created","agent":{"session_id":"s1"}}
data: {"type":"text_delta","text":"hello "}
data: {"type":"text_delta","text":"world"}
data: comment-line-without-prefix
data:
data: [DONE]
data: {"type":"agent.stop","stop_reason":"end_turn"}
data: {malformed json line}
`
	out := captureStdout(func() {
		err := parseSSEStream(strings.NewReader(body))
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
	})
	// Combined "hello world" must be on stdout (text_delta events).
	if !strings.Contains(out, "hello world") {
		t.Errorf("expected 'hello world' on stdout, got %q", out)
	}
}

func TestParseSSEStreamEmptyInput(t *testing.T) {
	if err := parseSSEStream(strings.NewReader("")); err != nil {
		t.Errorf("empty stream must not error, got %v", err)
	}
}

// ── maAPIRequest (network failure path) ─────────────────────────────────────

func TestMAAPIRequestBadEndpoint(t *testing.T) {
	// Call with an unreachable endpoint & empty key — should fail at HTTP layer.
	_, err := maAPIRequest("GET", "/nonexistent-path-test", "", nil)
	if err == nil {
		t.Skip("API request unexpectedly succeeded — environment may have HTTP intercept")
	}
}
