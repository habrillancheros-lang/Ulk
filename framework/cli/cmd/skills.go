package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

type skillSource struct {
	Slug        string `json:"slug"`
	Repo        string `json:"repo,omitempty"`
	Skill       string `json:"skill,omitempty"`
	SourceURL   string `json:"source_url,omitempty"`
	Type        string `json:"type"`
	Description string `json:"description"`
	License     string `json:"license"`
}

var skillsCmd = &cobra.Command{
	Use:   "skills",
	Short: "Manage external skill sources",
}

var skillsUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Fetch/refresh all skills declared in framework/skills-sources.json",
	RunE:  runSkillsUpdate,
}

var skillsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all declared skill sources",
	RunE:  runSkillsList,
}

func init() {
	skillsUpdateCmd.Flags().Bool("dry-run", false, "Print commands without executing")
	skillsCmd.AddCommand(skillsUpdateCmd)
	skillsCmd.AddCommand(skillsListCmd)
	rootCmd.AddCommand(skillsCmd)
}

func loadSkillSources(sourceDir string) ([]skillSource, error) {
	path := filepath.Join(sourceDir, "framework", "skills-sources.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read skills-sources.json: %w", err)
	}
	var sources []skillSource
	if err := json.Unmarshal(data, &sources); err != nil {
		return nil, fmt.Errorf("invalid skills-sources.json: %w", err)
	}
	return sources, nil
}

func runSkillsUpdate(cmd *cobra.Command, _ []string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	sourceDir, err := resolveSourceDir("")
	if err != nil {
		return fmt.Errorf("cannot locate ulk source: %w", err)
	}

	sources, err := loadSkillSources(sourceDir)
	if err != nil {
		return err
	}

	var registry, docs []skillSource
	for _, s := range sources {
		if s.Type == "registry" {
			registry = append(registry, s)
		} else {
			docs = append(docs, s)
		}
	}

	fmt.Printf("Updating %d registry skill(s)…\n", len(registry))
	ok, failed := 0, 0
	for _, s := range registry {
		npxArgs := []string{"skills", "add", s.Repo, "--skill", s.Skill, "-a", "claude-code", "-g", "-y"}
		fmt.Printf("  npx %v\n", npxArgs)
		if dryRun {
			ok++
			continue
		}
		out, err := exec.Command("npx", npxArgs...).CombinedOutput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ✗ %s: %v\n%s\n", s.Slug, err, out)
			failed++
		} else {
			fmt.Printf("  ✓ %s\n", s.Slug)
			ok++
		}
	}

	if len(docs) > 0 {
		fmt.Printf("\n%d docs-type skill(s) require manual update:\n", len(docs))
		for _, s := range docs {
			fmt.Printf("  ~ %s  →  %s\n", s.Slug, s.SourceURL)
		}
		fmt.Println("  Run `ulk skills regen <slug>` (coming soon) to regenerate from source.")
	}

	if failed > 0 {
		return fmt.Errorf("%d skill(s) failed to update", failed)
	}
	fmt.Printf("\n✓ %d skill(s) updated\n", ok)
	return nil
}

func runSkillsList(_ *cobra.Command, _ []string) error {
	sourceDir, err := resolveSourceDir("")
	if err != nil {
		return fmt.Errorf("cannot locate ulk source: %w", err)
	}

	sources, err := loadSkillSources(sourceDir)
	if err != nil {
		return err
	}

	fmt.Printf("%-30s %-10s %-10s %s\n", "SLUG", "TYPE", "LICENSE", "SOURCE")
	fmt.Printf("%-30s %-10s %-10s %s\n", "----", "----", "-------", "------")
	for _, s := range sources {
		src := s.Repo
		if s.SourceURL != "" {
			src = s.SourceURL
		}
		fmt.Printf("%-30s %-10s %-10s %s\n", s.Slug, s.Type, s.License, src)
	}
	return nil
}
