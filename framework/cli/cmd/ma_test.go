package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ── parseAgentYAMLFile ──────────────────────────────────────────────────────

func writeYAML(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "agent.agent.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

func TestParseAgentYAMLBasic(t *testing.T) {
	path := writeYAML(t, `name: ed209
description: 'Security audit'
model: claude-opus-4-7
environment: ulk-audit
system: |
  You are an auditor.
  Be thorough.
tools:
  - bash
  - web_search
`)
	ag, err := parseAgentYAMLFile(path)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if ag.name != "ed209" {
		t.Errorf("name: got %q", ag.name)
	}
	if ag.description != "Security audit" {
		t.Errorf("description must strip quotes, got %q", ag.description)
	}
	if ag.model != "claude-opus-4-7" {
		t.Errorf("model: got %q", ag.model)
	}
	if ag.environment != "ulk-audit" {
		t.Errorf("environment: got %q", ag.environment)
	}
	if !strings.Contains(ag.system, "You are an auditor") {
		t.Errorf("system body lost, got %q", ag.system)
	}
	if !strings.Contains(ag.system, "Be thorough") {
		t.Errorf("system body must include all lines, got %q", ag.system)
	}
	if len(ag.tools) != 2 || ag.tools[0] != "bash" || ag.tools[1] != "web_search" {
		t.Errorf("tools: got %v", ag.tools)
	}
}

func TestParseAgentYAMLIgnoresComments(t *testing.T) {
	path := writeYAML(t, `# top comment
name: minimal
# another comment
description: 'just a name'
`)
	ag, err := parseAgentYAMLFile(path)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if ag.name != "minimal" {
		t.Errorf("name: got %q", ag.name)
	}
}

func TestParseAgentYAMLDoubleQuotedDescription(t *testing.T) {
	path := writeYAML(t, `name: agent
description: "quoted with double"
`)
	ag, _ := parseAgentYAMLFile(path)
	if ag.description != "quoted with double" {
		t.Errorf("description must strip double quotes, got %q", ag.description)
	}
}

func TestParseAgentYAMLMissingFile(t *testing.T) {
	_, err := parseAgentYAMLFile("/nonexistent/agent.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

// ── collectAgentYAMLs ───────────────────────────────────────────────────────

func TestCollectAgentYAMLsRecurses(t *testing.T) {
	root := t.TempDir()
	mustWrite := func(rel, body string) {
		full := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(full), 0755)
		if err := os.WriteFile(full, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite("a.agent.yaml", "name: a")
	mustWrite("nested/b.agent.yaml", "name: b")
	mustWrite("nested/deep/c.agent.yaml", "name: c")
	mustWrite("nested/not-an-agent.txt", "")
	mustWrite(".hidden/d.agent.yaml", "name: d") // hidden dir must be skipped

	files := collectAgentYAMLs(root)
	if len(files) != 3 {
		t.Fatalf("expected 3 .agent.yaml files (skip hidden + non-yaml), got %d: %v", len(files), files)
	}
}

func TestCollectAgentYAMLsMissingDir(t *testing.T) {
	files := collectAgentYAMLs("/nonexistent/path")
	if len(files) != 0 {
		t.Errorf("missing dir must return empty, got %v", files)
	}
}

// ── buildMAPayload ──────────────────────────────────────────────────────────

func TestBuildMAPayloadDefaults(t *testing.T) {
	ag := &agentYAML{name: "a", description: "d"} // no model, no env, no tools
	p := buildMAPayload(ag)
	if p.Model != "claude-sonnet-4-6" {
		t.Errorf("default model expected claude-sonnet-4-6, got %q", p.Model)
	}
	if p.Environment != "ulk-audit" {
		t.Errorf("default environment expected ulk-audit, got %q", p.Environment)
	}
	if len(p.Tools) != 0 {
		t.Errorf("no tools means empty, got %v", p.Tools)
	}
}

func TestBuildMAPayloadKnownTools(t *testing.T) {
	ag := &agentYAML{
		name:  "a",
		tools: []string{"bash", "web_search", "computer", "unknown_tool"},
	}
	p := buildMAPayload(ag)
	// 3 known tools mapped, "unknown_tool" silently dropped.
	if len(p.Tools) != 3 {
		t.Fatalf("expected 3 mapped tools, got %d (%v)", len(p.Tools), p.Tools)
	}
	types := []string{p.Tools[0]["type"], p.Tools[1]["type"], p.Tools[2]["type"]}
	want := map[string]bool{"bash": true, "web_search": true, "computer": true}
	for _, ty := range types {
		if !want[ty] {
			t.Errorf("unexpected tool type %q", ty)
		}
	}
}

func TestBuildMAPayloadTrimsSystem(t *testing.T) {
	ag := &agentYAML{name: "a", system: "  \n  Hello  \n  "}
	p := buildMAPayload(ag)
	if p.SystemPrompt != "Hello" {
		t.Errorf("system prompt must be trimmed, got %q", p.SystemPrompt)
	}
}

func TestBuildMAPayloadCustomModelAndEnv(t *testing.T) {
	ag := &agentYAML{name: "a", model: "claude-opus-4-7", environment: "prod"}
	p := buildMAPayload(ag)
	if p.Model != "claude-opus-4-7" {
		t.Errorf("custom model lost, got %q", p.Model)
	}
	if p.Environment != "prod" {
		t.Errorf("custom env lost, got %q", p.Environment)
	}
}
