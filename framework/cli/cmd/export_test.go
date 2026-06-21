package cmd

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// truncateRune reproduces the rune-safe truncation logic from buildAgentsMD.
func truncateRune(s string, max, keep int) string {
	r := []rune(s)
	if len(r) > max {
		return string(r[:keep]) + "..."
	}
	return s
}

func TestTruncateRuneSafe_AccentedString(t *testing.T) {
	// "audit générationnel" — the 'é' in "générationnel" is 2 bytes (0xC3 0xA9).
	// A byte-slice at position 37 would land mid-rune and produce U+FFFD.
	long := "audit générationnel — matrice 5 cohortes × 5 dimensions, code + rendu visuel"

	got := truncateRune(long, 40, 37)

	if !utf8.ValidString(got) {
		t.Errorf("truncated string is not valid UTF-8: %q", got)
	}
	if !strings.HasSuffix(got, "...") {
		t.Errorf("expected trailing '...', got %q", got)
	}
	if len([]rune(got)) > 40 {
		t.Errorf("truncated string exceeds 40 runes: %d", len([]rune(got)))
	}
}

func TestTruncateRuneSafe_NoTruncationNeeded(t *testing.T) {
	short := "audit sécurité"
	got := truncateRune(short, 40, 37)
	if got != short {
		t.Errorf("short string should not be modified: got %q", got)
	}
	if !utf8.ValidString(got) {
		t.Errorf("result is not valid UTF-8: %q", got)
	}
}

func TestTruncateRuneSafe_PureASCII(t *testing.T) {
	long := strings.Repeat("a", 100)
	got := truncateRune(long, 90, 87)
	if !utf8.ValidString(got) {
		t.Errorf("ASCII truncation produced invalid UTF-8: %q", got)
	}
	if len([]rune(got)) != 90 { // 87 chars + "..."
		t.Errorf("expected 90 runes, got %d", len([]rune(got)))
	}
}

func TestBuildVertexMD_ContainsADCInstructions(t *testing.T) {
	md := buildVertexMD(agentRegistry{})

	checks := []string{
		"gcloud auth application-default login",
		"VERTEX.md",
		"gemini-2.5-pro",
		"gemini-2.5-flash",
		"gemini-2.0-flash",
		"Vertex AI",
	}
	for _, want := range checks {
		if !strings.Contains(md, want) {
			t.Errorf("buildVertexMD: missing %q", want)
		}
	}
}

func TestBuildVertexMD_AgentCountReflectsRegistry(t *testing.T) {
	reg := agentRegistry{Agents: []agentEntry{
		{Name: "bruce", Model: "opus"},
		{Name: "godspeed", Model: "haiku"},
	}}
	md := buildVertexMD(reg)
	if !strings.Contains(md, "Total agents : 2") {
		t.Errorf("buildVertexMD: agent count not reflected in output")
	}
}
