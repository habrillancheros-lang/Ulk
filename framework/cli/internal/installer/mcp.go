package installer

import (
	"fmt"
	"os/exec"
	"strings"
)

// MCPModule registers an MCP server with `claude mcp add`. Idempotent.
type MCPModule struct {
	base
	mcpName   string
	transport string // "http", "sse", "stdio"
	mcpURL    string
}

func (m *MCPModule) Install(ctx *Context) error {
	if ctx.DryRun {
		ctx.progress(m.label, fmt.Sprintf("[dry-run] claude mcp add %s", m.mcpName))
		return nil
	}
	if _, err := exec.LookPath("claude"); err != nil {
		ctx.progress(m.label, "claude CLI introuvable — configurez manuellement le MCP")
		return nil
	}
	if m.isRegistered() {
		ctx.progress(m.label, "déjà configuré")
		return nil
	}
	args := []string{"mcp", "add", "--transport", m.transport, m.mcpName, m.mcpURL}
	if err := exec.Command("claude", args...).Run(); err != nil {
		return fmt.Errorf("claude mcp add %s: %w", m.mcpName, err)
	}
	ctx.progress(m.label, "MCP configuré")
	return nil
}

func (m *MCPModule) isRegistered() bool {
	out, err := exec.Command("claude", "mcp", "list").Output()
	return err == nil && strings.Contains(string(out), m.mcpName)
}

func (m *MCPModule) Uninstall(_ *Context) error {
	if _, err := exec.LookPath("claude"); err != nil {
		return nil
	}
	exec.Command("claude", "mcp", "remove", m.mcpName).Run() //nolint:errcheck
	return nil
}
