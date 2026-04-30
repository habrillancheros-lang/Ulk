package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const managedAgentsAPIBase = "https://api.anthropic.com/v1"
const managedAgentsBeta = "managed-agents-2026-04-01"

var maCmd = &cobra.Command{
	Use:   "ma <agent> <prompt>",
	Short: "Run a managed agent (Anthropic beta)",
	Long: `Run a managed agent by name. Loads the agent ID from .ulk/managed-agents/ids.json,
creates a session, and streams output text to stdout.

Requires ANTHROPIC_API_KEY env var. Agent IDs are provisioned via ./install.sh --with-managed-agents.

Example:
  ulk ma sargeras "Audit the codebase for security issues"
  ulk ma ed209 "Check framework/agents/ for vulnerabilities"`,
	Args: cobra.MinimumNArgs(2),
	RunE: runMA,
}

func init() {
	rootCmd.AddCommand(maCmd)
}

type idsFile struct {
	Agents map[string]string `json:"agents"`
}

type maSSEEvent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	Agent *struct {
		ID        string `json:"id"`
		Status    string `json:"status"`
		SessionID string `json:"session_id,omitempty"`
	} `json:"agent,omitempty"`
}

func runMA(cmd *cobra.Command, args []string) error {
	agentName := args[0]
	prompt := strings.Join(args[1:], " ")

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("ANTHROPIC_API_KEY env var not set")
	}

	agentID, err := loadAgentIDFromFile(agentName)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "[ulk ma] agent=%s id=%s\n", agentName, agentID)

	return streamManagedAgent(apiKey, agentID, prompt)
}

func loadAgentIDFromFile(name string) (string, error) {
	idsPath := filepath.Join(".ulk", "managed-agents", "ids.json")
	data, err := os.ReadFile(idsPath)
	if err != nil {
		return "", fmt.Errorf("ids.json not found at %s — run ./install.sh --with-managed-agents first", idsPath)
	}
	var ids idsFile
	if err := json.Unmarshal(data, &ids); err != nil {
		return "", fmt.Errorf("parse ids.json: %w", err)
	}
	id, ok := ids.Agents[name]
	if !ok {
		available := make([]string, 0, len(ids.Agents))
		for k := range ids.Agents {
			available = append(available, k)
		}
		return "", fmt.Errorf("agent %q not found in ids.json (available: %s)", name, strings.Join(available, ", "))
	}
	return id, nil
}

func streamManagedAgent(apiKey, agentID, prompt string) error {
	url := fmt.Sprintf("%s/agents/%s/sessions", managedAgentsAPIBase, agentID)

	body, _ := json.Marshal(map[string]string{"input": prompt})
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("anthropic-beta", managedAgentsBeta)
	req.Header.Set("content-type", "application/json")
	req.Header.Set("accept", "text/event-stream")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("API request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d: %s", resp.StatusCode, strings.TrimSpace(string(errBody)))
	}

	return parseSSEStream(resp.Body)
}

func parseSSEStream(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}

		var event maSSEEvent
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			continue
		}

		switch event.Type {
		case "session.created":
			if event.Agent != nil {
				fmt.Fprintf(os.Stderr, "[ulk ma] session=%s\n", event.Agent.SessionID)
			}
		case "text_delta":
			fmt.Print(event.Text)
		case "agent.stop":
			fmt.Println()
			return nil
		}
	}
	return scanner.Err()
}
