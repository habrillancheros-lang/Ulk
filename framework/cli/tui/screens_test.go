package tui

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// Output capture (these helpers print directly to fmt.Print*).

func captureOut(fn func()) string {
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

func TestPrintSplashShowsVersionAndCount(t *testing.T) {
	out := captureOut(func() { PrintSplash("v6.4.2", 12) })
	if !strings.Contains(out, "6.4.2") {
		t.Errorf("splash must include version, got: %s", out)
	}
	// The number of modules should appear (somewhere) in the meta line.
	if !strings.Contains(out, "12") {
		t.Errorf("splash must include module count, got: %s", out)
	}
}

func TestPrintFastHeader(t *testing.T) {
	out := captureOut(func() { PrintFastHeader("v6.4.2", 8) })
	if !strings.Contains(out, "6.4.2") {
		t.Errorf("fast header must include version, got: %s", out)
	}
	if !strings.Contains(out, "8") {
		t.Errorf("fast header must include module count, got: %s", out)
	}
}

func TestPrintDoneReportsCounts(t *testing.T) {
	r := DoneResult{
		Commands: 12,
		Agents:   85,
		Skills:   21,
		Modules:  4,
		Version:  "v6.4.2",
	}
	out := captureOut(func() { PrintDone(r) })
	for _, want := range []string{"12 commandes", "85 agents", "21 skills", "4 modules"} {
		if !strings.Contains(out, want) {
			t.Errorf("done screen missing %q in output: %s", want, out)
		}
	}
}
