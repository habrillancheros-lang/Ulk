package cmd

import (
	"strings"
	"testing"
)

func TestResolveInitProfile(t *testing.T) {
	tests := []struct {
		name           string
		answers        initAnswers
		wantProfile    string
		wantExtrasKeys []string
	}{
		{
			name:        "web intent",
			answers:     initAnswers{intent: "web"},
			wantProfile: "web",
		},
		{
			name:        "mobile intent",
			answers:     initAnswers{intent: "mobile"},
			wantProfile: "mobile",
		},
		{
			name:           "design intent → web + figma + hue",
			answers:        initAnswers{intent: "design"},
			wantProfile:    "web",
			wantExtrasKeys: []string{"figma-skills", "hue"},
		},
		{
			name:        "backend → minimal",
			answers:     initAnswers{intent: "backend"},
			wantProfile: "minimal",
		},
		{
			name:        "docs → minimal",
			answers:     initAnswers{intent: "docs"},
			wantProfile: "minimal",
		},
		{
			name:        "empty intent → minimal",
			answers:     initAnswers{intent: ""},
			wantProfile: "minimal",
		},
		{
			name:           "web + token optimization",
			answers:        initAnswers{intent: "web", tokens: true},
			wantProfile:    "web",
			wantExtrasKeys: []string{"caveman-output", "session-defaults", "context-mode"},
		},
		{
			name:           "web + managed agents",
			answers:        initAnswers{intent: "web", managed: true},
			wantProfile:    "web",
			wantExtrasKeys: []string{"managed-agents"},
		},
		{
			name:           "design + tokens + managed",
			answers:        initAnswers{intent: "design", tokens: true, managed: true},
			wantProfile:    "web",
			wantExtrasKeys: []string{"figma-skills", "hue", "caveman-output", "session-defaults", "context-mode", "managed-agents"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			profile, extras := resolveInitProfile(tc.answers)
			if profile != tc.wantProfile {
				t.Errorf("profile = %q, want %q", profile, tc.wantProfile)
			}
			for _, key := range tc.wantExtrasKeys {
				if !extras[key] {
					t.Errorf("extras[%q] = false, want true", key)
				}
			}
		})
	}
}

func TestNormalizeIntent(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"web", "web"},
		{"Web", "web"},
		{"WEB", "web"},
		{"w", "web"},
		{"mobile", "mobile"},
		{"m", "mobile"},
		{"backend", "backend"},
		{"back", "backend"},
		{"b", "backend"},
		{"cli", "backend"},
		{"c", "backend"},
		{"design", "design"},
		{"d", "design"},
		{"ui", "design"},
		{"ux", "design"},
		{"docs", "docs"},
		{"doc", "docs"},
		{"documentation", "docs"},
		{"unknown", ""},
		{"", ""},
		{"  web  ", "web"},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := normalizeIntent(tc.input)
			if got != tc.want {
				t.Errorf("normalizeIntent(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestIsTruthy(t *testing.T) {
	truthy := []string{"o", "O", "oui", "OUI", "y", "Y", "yes", "YES", "1", "true"}
	falsy := []string{"n", "non", "no", "0", "false", "", "  "}

	for _, s := range truthy {
		if !isTruthy(s) {
			t.Errorf("isTruthy(%q) = false, want true", s)
		}
	}
	for _, s := range falsy {
		if isTruthy(s) {
			t.Errorf("isTruthy(%q) = true, want false", s)
		}
	}
}

func TestAskInitQuestions(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantIntent  string
		wantTokens  bool
		wantManaged bool
	}{
		{
			name:        "web + oui + non",
			input:       "web\no\nn\n",
			wantIntent:  "web",
			wantTokens:  true,
			wantManaged: false,
		},
		{
			name:        "mobile + non + non",
			input:       "mobile\nn\nn\n",
			wantIntent:  "mobile",
			wantTokens:  false,
			wantManaged: false,
		},
		{
			name:        "design + non + oui",
			input:       "design\nn\no\n",
			wantIntent:  "design",
			wantTokens:  false,
			wantManaged: true,
		},
		{
			name:        "unknown intent falls back to backend",
			input:       "xyz\nn\nn\n",
			wantIntent:  "backend",
			wantTokens:  false,
			wantManaged: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			answers, err := askInitQuestions(strings.NewReader(tc.input), &out)
			if err != nil {
				t.Fatal(err)
			}
			if answers.intent != tc.wantIntent {
				t.Errorf("intent = %q, want %q", answers.intent, tc.wantIntent)
			}
			if answers.tokens != tc.wantTokens {
				t.Errorf("tokens = %v, want %v", answers.tokens, tc.wantTokens)
			}
			if answers.managed != tc.wantManaged {
				t.Errorf("managed = %v, want %v", answers.managed, tc.wantManaged)
			}
		})
	}
}
