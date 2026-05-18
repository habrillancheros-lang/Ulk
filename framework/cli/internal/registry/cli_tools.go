package registry

import (
	"encoding/json"
	"os"
)

// CLIInstall holds platform-specific install commands for a tool.
type CLIInstall struct {
	MacOS string `json:"macos"`
	Linux string `json:"linux"`
	Note  string `json:"note,omitempty"`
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
