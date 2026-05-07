package cmd

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// In-process invocation of cobra RunE handlers. Unlike integration_test.go
// (which spawns the binary via os/exec and gets no Go coverage credit),
// these tests count toward the cmd package coverage.

// captureStdout runs fn while redirecting fd 1.
func captureStdout(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	fn()
	_ = w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

// ── runDoctor (no install) ──────────────────────────────────────────────────

func TestRunDoctorNoInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_HOME", "/nonexistent")
	c := &cobra.Command{Use: "doctor"}
	c.Flags().Bool("fix", false, "")
	c.Flags().Bool("json", false, "")

	var out string
	err := error(nil)
	out = captureStdout(func() {
		err = runDoctor(c, nil)
	})
	// runDoctor exits non-zero when there are unfixed issues — that's expected
	// without an install. We assert on output content, not on err.
	_ = err
	if !strings.Contains(out, "state.json readable") {
		t.Errorf("expected state.json check in output, got: %s", out)
	}
	if !strings.Contains(out, "passed") || !strings.Contains(out, "failed") {
		t.Errorf("expected pass/fail summary, got: %s", out)
	}
}

func TestRunDoctorJSONNoInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_HOME", "/nonexistent")
	c := &cobra.Command{Use: "doctor"}
	c.Flags().Bool("fix", false, "")
	c.Flags().Bool("json", false, "")
	_ = c.Flags().Set("json", "true")

	out := captureStdout(func() {
		_ = runDoctor(c, nil)
	})
	// JSON output must contain at least the keys.
	for _, key := range []string{`"pass"`, `"fail"`, `"fixed"`} {
		if !strings.Contains(out, key) {
			t.Errorf("missing JSON key %s in output: %s", key, out)
		}
	}
	// Plain-text labels must NOT appear in --json mode.
	if strings.Contains(out, "Run `ulk doctor --fix`") {
		t.Errorf("JSON mode leaked plain-text helper line: %s", out)
	}
}

// ── runStatus (no install) ──────────────────────────────────────────────────

func TestRunStatusNoInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_HOME", "/nonexistent")
	c := &cobra.Command{Use: "status"}
	c.Flags().Bool("json", false, "")

	out := captureStdout(func() {
		_ = runStatus(c, nil)
	})
	if !strings.Contains(out, "ulk is not installed") {
		t.Errorf("expected not-installed text, got: %s", out)
	}
}

func TestRunStatusJSONNoInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_HOME", "/nonexistent")
	c := &cobra.Command{Use: "status"}
	c.Flags().Bool("json", false, "")
	_ = c.Flags().Set("json", "true")

	out := captureStdout(func() {
		_ = runStatus(c, nil)
	})
	if !strings.Contains(out, `"installed":false`) {
		t.Errorf("expected JSON {\"installed\":false}, got: %s", out)
	}
}

// ── runCheck ────────────────────────────────────────────────────────────────

func TestRunCheckPlainTextDoesNotPanic(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	c := &cobra.Command{Use: "check"}
	c.Flags().Bool("impact", false, "")
	c.Flags().String("source", "", "")
	c.Flags().Bool("json", false, "")

	out := captureStdout(func() {
		_ = runCheck(c, nil)
	})
	if !strings.Contains(out, "CLI Tools:") {
		t.Errorf("expected CLI Tools header, got: %s", out)
	}
	// Each entry begins with ✓ or ○.
	if !strings.ContainsAny(out, "✓○") {
		t.Errorf("expected ✓ or ○ markers, got: %s", out)
	}
}

func TestRunCheckJSON(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	c := &cobra.Command{Use: "check"}
	c.Flags().Bool("impact", false, "")
	c.Flags().String("source", "", "")
	c.Flags().Bool("json", false, "")
	_ = c.Flags().Set("json", "true")

	out := captureStdout(func() {
		_ = runCheck(c, nil)
	})
	for _, key := range []string{`"found"`, `"total"`, `"tools"`} {
		if !strings.Contains(out, key) {
			t.Errorf("missing JSON key %s in output: %s", key, out)
		}
	}
}

// ── runVerify (no install) ──────────────────────────────────────────────────

func TestRunVerifyNoInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("ULK_HOME", "/nonexistent")
	out := captureStdout(func() {
		_ = runVerify(nil, nil)
	})
	if !strings.Contains(out, "Verifying installation") {
		t.Errorf("expected verifying header, got: %s", out)
	}
	if !strings.Contains(out, "passed") || !strings.Contains(out, "failed") {
		t.Errorf("expected pass/fail summary, got: %s", out)
	}
}
