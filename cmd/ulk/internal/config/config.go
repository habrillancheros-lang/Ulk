package config

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	Home         string
	ClaudeDir    string
	CommandsDir  string
	AgentsDir    string
	SkillsDir    string
	ULKDir       string
	MemoryDir    string
	SettingsFile string
	LegacyDirs   []string
)

func init() {
	var err error
	Home, err = os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ulk: cannot determine home directory: %v\n", err)
		os.Exit(1)
	}

	ClaudeDir = filepath.Join(Home, ".claude")
	CommandsDir = filepath.Join(ClaudeDir, "commands")
	AgentsDir = filepath.Join(ClaudeDir, "agents")
	SkillsDir = filepath.Join(ClaudeDir, "skills")
	ULKDir = filepath.Join(CommandsDir, "ulk")
	MemoryDir = filepath.Join(ClaudeDir, "agent-memory-local")
	SettingsFile = filepath.Join(ClaudeDir, "settings.json")
	LegacyDirs = []string{
		filepath.Join(CommandsDir, "woodman"),
		filepath.Join(CommandsDir, "wm"),
	}
}
