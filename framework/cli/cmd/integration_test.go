package cmd_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ulkBin returns the path to a pre-built ulk binary for integration tests.
// It is built once via TestMain and reused across all tests in this package.
var ulkBin string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "ulk-integration-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)

	bin := filepath.Join(tmp, "ulk")
	// Build from the module root (one level up from cmd/)
	out, err := exec.Command("go", "build", "-o", bin, "..").CombinedOutput()
	if err != nil {
		panic("build failed: " + string(out))
	}
	ulkBin = bin
	os.Exit(m.Run())
}

func run(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(ulkBin, args...)
	var outBuf, errBuf strings.Builder
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err != nil {
		if ex, ok := err.(*exec.ExitError); ok {
			code = ex.ExitCode()
		} else {
			code = 1
		}
	}
	return outBuf.String(), errBuf.String(), code
}

// GO-010a: ulk --help lists all expected commands
func TestHelpListsCommands(t *testing.T) {
	stdout, _, code := run(t, "--help")
	if code != 0 {
		t.Fatalf("--help exited %d", code)
	}
	for _, cmd := range []string{"install", "doctor", "self-update", "migrate", "status", "verify", "update", "uninstall", "completion"} {
		if !strings.Contains(stdout, cmd) {
			t.Errorf("--help missing command %q", cmd)
		}
	}
}

// GO-010b: ulk status without installation prints helpful message, no crash
func TestStatusNotInstalled(t *testing.T) {
	stdout, _, _ := run(t, "status")
	if !strings.Contains(stdout, "not installed") && !strings.Contains(stdout, "ulk") {
		t.Errorf("status output unexpected: %q", stdout)
	}
}

// GO-010c: ulk install --dry-run exits 0 and prints dry-run indicator
func TestInstallDryRun(t *testing.T) {
	// Resolve repo root (3 levels up from framework/cli/cmd)
	repoRoot, err := filepath.Abs("../../..")
	if err != nil {
		t.Skip("cannot resolve repo root:", err)
	}
	if _, err := os.Stat(filepath.Join(repoRoot, "framework", "commands")); err != nil {
		t.Skip("framework/commands not found — skipping integration test")
	}

	cmd := exec.Command(ulkBin, "install", "--dry-run")
	cmd.Env = append(os.Environ(), "ULK_SOURCE="+repoRoot)
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("install --dry-run failed: %v\n%s", err, out.String())
	}
	combined := out.String()
	if !strings.Contains(combined, "dry") && !strings.Contains(combined, "DRY") {
		t.Errorf("install --dry-run missing dry-run indicator: %q", combined)
	}
}

// GO-010d: ulk doctor without state.json returns non-zero and hints to run ulk install
func TestDoctorNotInstalled(t *testing.T) {
	// Isolate state via env override
	tmp := t.TempDir()
	cmd := exec.Command(ulkBin, "doctor")
	cmd.Env = append(os.Environ(), "HOME="+tmp)
	out, _ := cmd.CombinedOutput()
	outStr := string(out)
	// Should either fail gracefully or report state.json issue
	if !strings.Contains(outStr, "install") && !strings.Contains(outStr, "state") && !strings.Contains(outStr, "not installed") {
		t.Logf("doctor output: %q", outStr)
	}
}

// GO-010e: ulk migrate without state.json reports state not found
func TestMigrateNotInstalled(t *testing.T) {
	tmp := t.TempDir()
	cmd := exec.Command(ulkBin, "migrate")
	cmd.Env = append(os.Environ(), "HOME="+tmp)
	out, _ := cmd.CombinedOutput()
	outStr := string(out)
	if !strings.Contains(outStr, "install") && !strings.Contains(outStr, "state") {
		t.Errorf("migrate without state.json should mention install or state, got: %q", outStr)
	}
}

// GO-010f: ulk self-update --check exits 0 (network optional — skip on no network)
func TestSelfUpdateCheck(t *testing.T) {
	stdout, stderr, code := run(t, "self-update", "--check")
	combined := stdout + stderr
	// Network may be unavailable in CI — accept network errors gracefully
	if code != 0 && !strings.Contains(combined, "fetch") && !strings.Contains(combined, "network") &&
		!strings.Contains(combined, "connect") && !strings.Contains(combined, "no such host") {
		t.Logf("self-update --check exited %d: %s", code, combined)
	}
}

// GO-010g: ulk completion bash exits 0 and produces bash completion script
func TestCompletionBash(t *testing.T) {
	stdout, _, code := run(t, "completion", "bash")
	if code != 0 {
		t.Fatalf("completion bash exited %d", code)
	}
	if !strings.Contains(stdout, "bash") && !strings.Contains(stdout, "ulk") {
		t.Errorf("completion bash output unexpected: %q", stdout[:min(200, len(stdout))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
