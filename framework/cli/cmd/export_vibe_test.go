package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func vibeTestRegistry(t *testing.T, dir string) (agentRegistry, string) {
	t.Helper()
	entry := agentEntry{
		Name:          "bruce",
		File:          "agents/orchestrators/25-bruce.md",
		Model:         "opus",
		Description:   `Point d'entrée principal ulk — orchestre tous les agents.`,
		Tools:         []string{"Task", "Read", "View", "Write", "Bash", "Glob", "Grep", "AskUserQuestionTool"},
		ContextBudget: 16000,
	}
	body := "---\nname: bruce\nmodel: opus\n---\n\n# Bruce\n\nOrchestrateur avec un backslash \\d et des \"quotes\".\n"
	srcPath := filepath.Join(dir, "framework", "agents", "orchestrators", "25-bruce.md")
	if err := os.MkdirAll(filepath.Dir(srcPath), 0755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(srcPath, []byte(body), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}
	return agentRegistry{Agents: []agentEntry{entry}}, dir
}

func TestVibeModelForAlias(t *testing.T) {
	cases := map[string]string{
		"fable":   "mistral-medium-latest",
		"opus":    "mistral-medium-latest",
		"sonnet":  "mistral-small-latest",
		"haiku":   "ministral-8b-latest",
		"":        "mistral-small-latest",
		"unknown": "mistral-small-latest",
	}
	for alias, want := range cases {
		if got := vibeModelForAlias(alias); got != want {
			t.Errorf("vibeModelForAlias(%q) = %q, want %q", alias, got, want)
		}
		if strings.Contains(vibeModelForAlias(alias), "devstral") {
			t.Errorf("vibeModelForAlias(%q) must never emit Devstral (deprecated)", alias)
		}
	}
}

func TestVibeTools_MapsAndDedupes(t *testing.T) {
	got := vibeTools([]string{"View", "Read", "Glob", "Grep", "MultiEdit", "Edit", "AskUserQuestionTool", "UnknownTool"})
	want := []string{"read", "grep", "edit", "ask_user_question"}
	if len(got) != len(want) {
		t.Fatalf("vibeTools = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("vibeTools[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestStripFrontmatter(t *testing.T) {
	in := "---\nname: x\n---\n\n# Body\n"
	if got := stripFrontmatter(in); got != "# Body\n" {
		t.Errorf("stripFrontmatter = %q", got)
	}
	noFM := "# Body only\n"
	if got := stripFrontmatter(noFM); got != noFM {
		t.Errorf("stripFrontmatter should be a no-op without frontmatter, got %q", got)
	}
}

func TestTomlMultiline_LiteralAndFallback(t *testing.T) {
	// Corps sans ''' → chaîne littérale, contenu verbatim (backslashes intacts).
	lit := tomlMultiline(`regex \d et "quotes"`)
	if !strings.HasPrefix(lit, "'''") || !strings.Contains(lit, `regex \d et "quotes"`) {
		t.Errorf("literal form corrupted: %q", lit)
	}
	// Corps avec ''' → fallback basic string échappé.
	fb := tomlMultiline(`a ''' b \ c`)
	if !strings.HasPrefix(fb, `"""`) || !strings.Contains(fb, `\\`) {
		t.Errorf("fallback form not escaped: %q", fb)
	}
}

// TestVibeTOMLGolden_Bruce vérifie la structure complète du TOML généré.
func TestVibeTOMLGolden_Bruce(t *testing.T) {
	reg, _ := vibeTestRegistry(t, t.TempDir())
	entry := reg.Agents[0]
	toml := buildVibeTOML(entry, "---\nname: bruce\n---\n\n# Bruce\n\nCorps.\n")

	for _, want := range []string{
		vibeGeneratedHeader,
		"[agent]",
		`name = "bruce"`,
		`model = "mistral-medium-latest"`,
		"[agent.system]",
		"# Bruce",
		"[agent.tools]",
		`enabled = ["task", "read", "write_file", "bash", "grep", "ask_user_question"]`,
		"[agent.context]",
		"budget = 16000", // nocheck — assertion golden, pas une config
	} {
		if !strings.Contains(toml, want) {
			t.Errorf("generated TOML missing %q\n---\n%s", want, toml)
		}
	}
	if strings.Contains(toml, "name: bruce") {
		t.Error("frontmatter leaked into system prompt")
	}
	if strings.Contains(strings.ToLower(toml), "devstral") {
		t.Error("generated TOML must never mention Devstral")
	}
}

// TestExportVibe_Idempotent : deux runs → bytes identiques (Principe 7).
func TestExportVibe_Idempotent(t *testing.T) {
	dir := t.TempDir()
	reg, sourceDir := vibeTestRegistry(t, dir)
	out := filepath.Join(dir, "out")

	if err := exportVibe(reg, sourceDir, out, []string{"bruce"}, false); err != nil {
		t.Fatalf("first run: %v", err)
	}
	first, err := os.ReadFile(filepath.Join(out, ".vibe", "agents", "bruce.toml"))
	if err != nil {
		t.Fatalf("read first: %v", err)
	}
	if err := exportVibe(reg, sourceDir, out, []string{"bruce"}, false); err != nil {
		t.Fatalf("second run: %v", err)
	}
	second, err := os.ReadFile(filepath.Join(out, ".vibe", "agents", "bruce.toml"))
	if err != nil {
		t.Fatalf("read second: %v", err)
	}
	if string(first) != string(second) {
		t.Error("export is not idempotent: outputs differ between runs")
	}
}

// TestExportVibe_SkipsCustomTOML : un TOML sans header GENERATED n'est jamais écrasé.
func TestExportVibe_SkipsCustomTOML(t *testing.T) {
	dir := t.TempDir()
	reg, sourceDir := vibeTestRegistry(t, dir)
	out := filepath.Join(dir, "out")

	custom := "[agent]\nname = \"bruce\"\n# customisé à la main\n"
	dst := filepath.Join(out, ".vibe", "agents", "bruce.toml")
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(dst, []byte(custom), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	if err := exportVibe(reg, sourceDir, out, []string{"bruce"}, false); err != nil {
		t.Fatalf("exportVibe: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(got) != custom {
		t.Error("custom TOML without GENERATED header was overwritten")
	}
}

// TestExportVibe_PrintsTrustHint : l'export affiche le hint trusted folder —
// sans trust, Vibe ignore AGENTS.md et .vibe/agents/ silencieusement (W5 §3).
func TestExportVibe_PrintsTrustHint(t *testing.T) {
	dir := t.TempDir()
	reg, sourceDir := vibeTestRegistry(t, dir)

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	exportErr := exportVibe(reg, sourceDir, filepath.Join(dir, "out"), []string{"bruce"}, true)
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	if exportErr != nil {
		t.Fatalf("exportVibe: %v", exportErr)
	}
	if !strings.Contains(string(out), "trustez ce dossier") {
		t.Errorf("export output missing trusted-folder hint:\n%s", out)
	}
}

// TestExportVibe_UnknownAgent : nom absent du registry → erreur explicite.
func TestExportVibe_UnknownAgent(t *testing.T) {
	dir := t.TempDir()
	reg, sourceDir := vibeTestRegistry(t, dir)

	err := exportVibe(reg, sourceDir, filepath.Join(dir, "out"), []string{"bruce", "nonexistent"}, false)
	if err == nil || !strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("expected error naming the missing agent, got %v", err)
	}
}
