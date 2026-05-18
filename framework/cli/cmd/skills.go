package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/izo/ulk/tui"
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

	tui.PrintSkillsUpdateHeader(len(registry))
	ok, failed := 0, 0
	for _, s := range registry {
		npxArgs := []string{"skills", "add", s.Repo, "--skill", s.Skill, "-a", "claude-code", "-g", "-y"}
		if dryRun {
			fmt.Printf("  → npx %v\n", npxArgs)
			ok++
			continue
		}
		out, err := exec.Command("npx", npxArgs...).CombinedOutput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ✗ %s: %v\n%s\n", s.Slug, err, out)
			tui.PrintSkillsUpdateResult(s.Slug, false, err.Error())
			failed++
		} else {
			tui.PrintSkillsUpdateResult(s.Slug, true, "")
			ok++
		}
	}

	if len(docs) > 0 {
		var docSrcs []tui.SkillSource
		for _, s := range docs {
			docSrcs = append(docSrcs, tui.SkillSource{Slug: s.Slug, Source: s.SourceURL})
		}
		tui.PrintSkillsDocSources(docSrcs)
	}

	if failed > 0 {
		return fmt.Errorf("%d skill(s) en échec", failed)
	}
	tui.PrintSkillsUpdateDone(ok)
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

	var rows []tui.SkillSource
	for _, s := range sources {
		src := s.Repo
		if s.SourceURL != "" {
			src = s.SourceURL
		}
		rows = append(rows, tui.SkillSource{Slug: s.Slug, Type: s.Type, License: s.License, Source: src})
	}
	return tui.RunPanel("Sources de skills", tui.BuildSkillsListContent(rows))
}
