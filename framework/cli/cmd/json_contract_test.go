package cmd_test

// JSON contract tests: lock the --json output shape of status / doctor / check.
// The macOS companion app (apps/macos/Ulk/) parses these as a stable contract.
// Any breaking change to a field name or type will fail these tests, forcing
// a coordinated update on the Swift side (apps/macos/Ulk/Ulk/Models/).

import (
	"encoding/json"
	"strings"
	"testing"
)

// ── status --json ───────────────────────────────────────────────────────────

// statusContract mirrors the shape consumed by the Swift app.
// When not installed: {"installed": false}
// When installed: full payload (other fields populated).
type statusContract struct {
	Installed *bool           `json:"installed"`
	Version   string          `json:"version,omitempty"`
	Commands  *int            `json:"commands,omitempty"`
	Agents    *int            `json:"agents,omitempty"`
	Skills    *int            `json:"skills,omitempty"`
	Modules   map[string]bool `json:"modules,omitempty"`
}

func TestStatusJSONContract(t *testing.T) {
	stdout, _, _ := run(t, "status", "--json")
	if stdout == "" {
		t.Fatal("status --json produced no stdout")
	}

	var got statusContract
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("status --json is not valid JSON matching the contract:\n  err: %v\n  stdout: %s", err, stdout)
	}

	if got.Installed == nil {
		t.Fatal("status --json missing required field `installed` (bool)")
	}

	// In CI, ~/.ulk/state.json is absent → installed must be false.
	if *got.Installed {
		// If somehow installed, the full contract must be respected.
		if got.Commands == nil || got.Agents == nil || got.Skills == nil {
			t.Errorf("status --json with installed=true missing counters (commands/agents/skills): %s", stdout)
		}
	}
}

// ── doctor --json ───────────────────────────────────────────────────────────

type doctorContract struct {
	Pass   *int             `json:"pass"`
	Fail   *int             `json:"fail"`
	Fixed  *int             `json:"fixed"`
	Issues []doctorIssueDTO `json:"issues,omitempty"`
}

type doctorIssueDTO struct {
	Label string `json:"label"`
	Fixed bool   `json:"fixed,omitempty"`
	Hint  string `json:"hint,omitempty"`
}

func TestDoctorJSONContract(t *testing.T) {
	// doctor exits non-zero when there are unfixed issues. We don't care about
	// the exit code here — only the JSON shape on stdout.
	stdout, _, _ := run(t, "doctor", "--json")
	if stdout == "" {
		t.Fatal("doctor --json produced no stdout")
	}

	var got doctorContract
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("doctor --json is not valid JSON matching the contract:\n  err: %v\n  stdout: %s", err, stdout)
	}

	if got.Pass == nil || got.Fail == nil || got.Fixed == nil {
		t.Errorf("doctor --json missing required counters pass/fail/fixed: %s", stdout)
	}

	// If issues are reported, every entry must have a non-empty Label.
	for i, iss := range got.Issues {
		if strings.TrimSpace(iss.Label) == "" {
			t.Errorf("doctor --json issue[%d] has empty label", i)
		}
	}
}

// ── check --json ────────────────────────────────────────────────────────────

type checkContract struct {
	Found *int            `json:"found"`
	Total *int            `json:"total"`
	Tools []checkToolsDTO `json:"tools"`
}

type checkToolsDTO struct {
	Name  string `json:"name"`
	Path  string `json:"path,omitempty"`
	Found bool   `json:"found"`
}

func TestCheckJSONContract(t *testing.T) {
	stdout, _, _ := run(t, "check", "--json")
	if stdout == "" {
		t.Fatal("check --json produced no stdout")
	}

	var got checkContract
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("check --json is not valid JSON matching the contract:\n  err: %v\n  stdout: %s", err, stdout)
	}

	if got.Found == nil || got.Total == nil {
		t.Fatal("check --json missing required counters found/total")
	}

	if len(got.Tools) == 0 {
		t.Error("check --json must report at least one tool entry")
	}

	for i, tool := range got.Tools {
		if strings.TrimSpace(tool.Name) == "" {
			t.Errorf("check --json tools[%d] has empty name", i)
		}
		if tool.Found && tool.Path == "" {
			t.Errorf("check --json tools[%d] (%s) found=true but path is empty", i, tool.Name)
		}
	}
}
