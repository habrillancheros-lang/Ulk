package registry

import (
	"encoding/json"
	"os"
)

// CLIInstall holds platform-specific install commands for a tool.
//
// MacOSSHA256/LinuxSHA256 are optional. When set, the matching install recipe
// must be a simple `curl <url> | sh|bash` pipe: install-deps then downloads the
// script itself, verifies its SHA256 against the declared hash, and only then
// pipes the verified bytes to the interpreter — closing the supply-chain gap
// where a tampered remote script would otherwise execute unchecked. Recipes
// without a declared hash keep the legacy freeform path (vendor `install.sh`
// URLs float by version and cannot be pinned).
type CLIInstall struct {
	MacOS       string `json:"macos"`
	Linux       string `json:"linux"`
	Note        string `json:"note,omitempty"`
	MacOSSHA256 string `json:"macos_sha256,omitempty"`
	LinuxSHA256 string `json:"linux_sha256,omitempty"`
}

// CLITool represents one entry in cli-registry.json.
type CLITool struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Command       string     `json:"command"`
	Check         string     `json:"check"`
	Install       CLIInstall `json:"install"`
	RequiredBy    []string   `json:"required_by"`
	Priority      string     `json:"priority"`
	Category      string     `json:"category"`
	AltCheckPaths []string   `json:"alt_check_paths,omitempty"` // paths to stat when command not in PATH
}

// CLIRegistry is the top-level structure of cli-registry.json.
type CLIRegistry struct {
	Version string    `json:"version"`
	Tools   []CLITool `json:"tools"`
}

// LoadCLIRegistry parses a cli-registry.json file.
func LoadCLIRegistry(path string) (*CLIRegistry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r CLIRegistry
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// ByCategories returns all tools matching any of the given categories,
// deduplicated by command name (a tool may appear in multiple categories).
func (r *CLIRegistry) ByCategories(categories ...string) []CLITool {
	want := make(map[string]bool, len(categories))
	for _, c := range categories {
		want[c] = true
	}
	seen := make(map[string]bool)
	var out []CLITool
	for _, t := range r.Tools {
		if want[t.Category] && !seen[t.Command] {
			seen[t.Command] = true
			out = append(out, t)
		}
	}
	return out
}
