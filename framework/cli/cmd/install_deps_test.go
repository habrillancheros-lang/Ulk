package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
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

// ── parseCurlPipe ───────────────────────────────────────────────────────────

func TestParseCurlPipe(t *testing.T) {
	cases := []struct {
		name       string
		recipe     string
		wantURL    string
		wantInterp string
		wantOK     bool
	}{
		{"simple sh", "curl -fsSL https://example.com/install.sh | sh", "https://example.com/install.sh", "sh", true},
		{"simple bash", "curl https://x.io/get | bash", "https://x.io/get", "bash", true}, // nocheck
		{"trailing args not verifiable", "curl -sSfL https://x/install.sh | sh -s -- -b /usr/local/bin", "", "", false},
		{"chained command not verifiable", "curl https://x/i.sh | sh && echo done", "", "", false},
		{"sudo pipe not verifiable", "curl https://x/i.sh | sudo bash", "", "", false},
		{"no pipe", "brew install foo", "", "", false},
		{"non-curl fetcher", "wget -O- https://x/i.sh | sh", "", "", false},
		{"no url", "curl --help | sh", "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			url, interp, ok := parseCurlPipe(c.recipe)
			if ok != c.wantOK || url != c.wantURL || interp != c.wantInterp {
				t.Errorf("parseCurlPipe(%q) = (%q, %q, %v), want (%q, %q, %v)",
					c.recipe, url, interp, ok, c.wantURL, c.wantInterp, c.wantOK)
			}
		})
	}
}

// ── verifiedInstall ─────────────────────────────────────────────────────────

func TestVerifiedInstallRejectsMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// A script that, if it ever ran, would touch a sentinel file. The hash
		// below is deliberately wrong so the run must be refused.
		_, _ = w.Write([]byte("#!/bin/sh\necho SHOULD-NOT-RUN\n"))
	}))
	defer srv.Close()

	recipe := "curl -fsSL " + srv.URL + " | sh"
	err := verifiedInstall(recipe, "0000000000000000000000000000000000000000000000000000000000000000")
	if err == nil {
		t.Fatal("verifiedInstall must reject a checksum mismatch, got nil error")
	}
	if !strings.Contains(err.Error(), "SHA256 mismatch") {
		t.Errorf("expected SHA256 mismatch error, got: %v", err)
	}
}

func TestVerifiedInstallRejectsUnverifiableRecipe(t *testing.T) {
	// A declared hash on a recipe with trailing `sh -s -- …` args cannot be
	// honoured by re-fetching a single URL — it must be refused, not blind-run.
	err := verifiedInstall("curl -sSfL https://x/install.sh | sh -s -- -b /usr/local/bin", "abc123")
	if err == nil || !strings.Contains(err.Error(), "not a verifiable") {
		t.Errorf("expected unverifiable-recipe rejection, got: %v", err)
	}
}

func TestVerifiedInstallAcceptsMatchingHash(t *testing.T) {
	// Serve a no-op script and feed its real hash: the run must succeed,
	// proving the happy path wires fetch → verify → exec correctly.
	script := []byte("#!/bin/sh\nexit 0\n")
	sum := sha256.Sum256(script)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(script)
	}))
	defer srv.Close()

	recipe := "curl -fsSL " + srv.URL + " | sh"
	if err := verifiedInstall(recipe, hex.EncodeToString(sum[:])); err != nil {
		t.Errorf("verifiedInstall must accept a matching hash, got: %v", err)
	}
}
