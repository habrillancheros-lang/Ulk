package cmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	yaml "go.yaml.in/yaml/v3"
)

const managedAgentsAPIBase = "https://api.anthropic.com/v1" // nocheck
const managedAgentsBeta = "managed-agents-2026-04-01"

// maHTTPClient bounds regular request/response calls so the CLI cannot hang
// indefinitely on an unresponsive API.
var maHTTPClient = &http.Client{Timeout: 60 * time.Second}

// maStreamHTTPClient is used for SSE: no overall Timeout (it would cut a healthy
// long-lived stream) but connection-level deadlines still prevent a stuck dial.
var maStreamHTTPClient = &http.Client{
	Transport: &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	},
}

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
	maCmd.AddCommand(maProvisionCmd)
	maProvisionCmd.Flags().Bool("dry-run", false, "Show what would be provisioned without calling the API")
	maProvisionCmd.Flags().String("agent", "", "Provision a single agent by name")
}

// ─── ulk ma provision ─────────────────────────────────────────────────────────

var maProvisionCmd = &cobra.Command{
	Use:   "provision",
	Short: "Provision managed agents via Anthropic API (beta)",
	Long: `Reads framework/managed-agents/**/*.agent.yaml, provisions priority agents
via the Anthropic Managed Agents API, and saves IDs to .ulk/managed-agents/ids.json.

Requires ANTHROPIC_API_KEY with Managed Agents beta access.

Examples:
  ulk ma provision                  # provision all priority agents
  ulk ma provision --agent ed209    # provision a single agent
  ulk ma provision --dry-run        # show what would be provisioned
  ulk ma provision --list           # list already-provisioned remote agents`,
	RunE: runMAProvision,
}

var maListCmd = &cobra.Command{
	Use:   "list",
	Short: "List provisioned managed agents",
	RunE: func(cmd *cobra.Command, _ []string) error {
		return runMAList(cmd)
	},
}

func init() {
	maCmd.AddCommand(maListCmd)
}

// Priority agents to provision — not all 103 YAMLs
var maAgentsPriority = []string{"ed209", "sargeras", "2b3", "ci-guard", "lovecraft"}

type agentYAML struct {
	name        string
	description string
	model       string
	environment string
	system      string
	tools       []string
}

func parseAgentYAMLFile(filePath string) (*agentYAML, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	// Use a real YAML parser: the previous hand-rolled line scanner silently
	// truncated literal block scalars (system prompts), provisioning managed
	// agents with an empty system prompt and no error.
	var raw struct {
		Name        string   `yaml:"name"`
		Description string   `yaml:"description"`
		Model       string   `yaml:"model"`
		Environment string   `yaml:"environment"`
		System      string   `yaml:"system"`
		Tools       []string `yaml:"tools"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filePath, err)
	}
	ag := &agentYAML{
		name:        raw.Name,
		description: raw.Description,
		model:       raw.Model,
		environment: raw.Environment,
		system:      raw.System,
		tools:       raw.Tools,
	}
	return ag, nil
}

func collectAgentYAMLs(dir string) []string {
	var files []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		return files
	}
	for _, e := range entries {
		full := filepath.Join(dir, e.Name())
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			files = append(files, collectAgentYAMLs(full)...)
		} else if strings.HasSuffix(e.Name(), ".agent.yaml") {
			files = append(files, full)
		}
	}
	return files
}

type maCreatePayload struct {
	Name         string              `json:"name"`
	Description  string              `json:"description"`
	Model        string              `json:"model"`
	SystemPrompt string              `json:"system_prompt"`
	Tools        []map[string]string `json:"tools"`
	Environment  string              `json:"environment"`
}

var toolTypeMap = map[string]string{
	"bash":       "bash",
	"computer":   "computer",
	"web_fetch":  "web_fetch",
	"web_search": "web_search",
}

func buildMAPayload(ag *agentYAML) maCreatePayload {
	var tools []map[string]string
	for _, t := range ag.tools {
		if typ, ok := toolTypeMap[t]; ok {
			tools = append(tools, map[string]string{"type": typ})
		}
	}
	model := ag.model
	if model == "" {
		model = "claude-sonnet-4-6"
	}
	env := ag.environment
	if env == "" {
		env = "ulk-audit"
	}
	return maCreatePayload{
		Name:         ag.name,
		Description:  ag.description,
		Model:        model,
		SystemPrompt: strings.TrimSpace(ag.system),
		Tools:        tools,
		Environment:  env,
	}
}

func maAPIRequest(method, endpoint, apiKey string, payload interface{}) (map[string]interface{}, error) {
	var bodyBytes []byte
	var err error
	if payload != nil {
		bodyBytes, err = json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal: %w", err)
		}
	}
	req, err := http.NewRequest(method, managedAgentsAPIBase+endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("anthropic-beta", managedAgentsBeta)
	req.Header.Set("content-type", "application/json")
	req.Header.Set("accept", "application/json")

	resp, err := maHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API %d: %s", resp.StatusCode, strings.TrimSpace(string(errBody)))
	}
	var result map[string]interface{}
	if decErr := json.NewDecoder(resp.Body).Decode(&result); decErr != nil {
		return nil, fmt.Errorf("decode response: %w", decErr)
	}
	return result, nil
}

func runMAList(cmd *cobra.Command) error {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("ANTHROPIC_API_KEY not set — set it with: export ANTHROPIC_API_KEY=sk-ant-...")
	}
	result, err := maAPIRequest(http.MethodGet, "/agents", apiKey, nil)
	if err != nil {
		return err
	}
	agents, _ := result["data"].([]interface{})
	if len(agents) == 0 {
		fmt.Println("No agents provisioned — run `ulk ma provision` to create them.")
		return nil
	}
	for _, a := range agents {
		m, _ := a.(map[string]interface{})
		fmt.Printf("  %s  %s  %s\n", m["id"], m["name"], m["model"])
	}
	return nil
}

func runMAProvision(cmd *cobra.Command, _ []string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" && !dryRun {
		return fmt.Errorf("ANTHROPIC_API_KEY not set — set it with: export ANTHROPIC_API_KEY=sk-ant-...")
	}
	agentFilter, _ := cmd.Flags().GetString("agent")

	priority := make(map[string]bool, len(maAgentsPriority))
	for _, n := range maAgentsPriority {
		priority[n] = true
	}

	maDir := filepath.Join("framework", "managed-agents")
	files := collectAgentYAMLs(maDir)

	idsPath := IDS_FILE_PATH
	var idsData idsFile
	if raw, err := os.ReadFile(idsPath); err == nil {
		_ = json.Unmarshal(raw, &idsData)
	}
	if idsData.Agents == nil {
		idsData.Agents = make(map[string]string)
	}

	fmt.Printf("\nManaged Agents Provisioning%s\n", func() string {
		if dryRun {
			return " [dry-run]"
		}
		return ""
	}())
	fmt.Printf("Priority: %s\n\n", strings.Join(maAgentsPriority, ", "))

	provisioned := 0
	for _, f := range files {
		ag, err := parseAgentYAMLFile(f)
		if err != nil || ag.name == "" {
			continue
		}
		if agentFilter != "" && ag.name != agentFilter {
			continue
		}
		if agentFilter == "" && !priority[ag.name] {
			continue
		}
		if existing, ok := idsData.Agents[ag.name]; ok {
			fmt.Printf("  ✓ %s — already provisioned (%s)\n", ag.name, existing)
			continue
		}
		payload := buildMAPayload(ag)
		if dryRun {
			fmt.Printf("  [dry] %s → POST /v1/agents (model=%s env=%s tools=%v)\n",
				ag.name, payload.Model, payload.Environment, ag.tools)
			continue
		}
		// Fail fast rather than provisioning a blank agent: a named agent with
		// no system prompt is a source/parse error, never a valid state.
		if payload.SystemPrompt == "" {
			fmt.Fprintf(os.Stderr, "  ✗ %s: empty system prompt — skipped (check the .agent.yaml source)\n", ag.name)
			continue
		}
		result, err := maAPIRequest(http.MethodPost, "/agents", apiKey, payload)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ✗ %s: %v\n", ag.name, err)
			continue
		}
		id, _ := result["id"].(string)
		if id == "" {
			id, _ = result["agent_id"].(string)
		}
		if id == "" {
			fmt.Fprintf(os.Stderr, "  ✗ %s: no id in response: %v\n", ag.name, result)
			continue
		}
		idsData.Agents[ag.name] = id
		fmt.Printf("  ✓ %s → %s\n", ag.name, id)
		provisioned++
	}

	if !dryRun && provisioned > 0 {
		_ = os.MkdirAll(filepath.Dir(idsPath), 0o755)
		raw, _ := json.MarshalIndent(idsData, "", "  ")
		if err := os.WriteFile(idsPath, append(raw, '\n'), 0o600); err != nil {
			return fmt.Errorf("write ids.json: %w", err)
		}
		fmt.Printf("\n✓ %d agent(s) provisioned → %s\n", provisioned, idsPath)
	} else if !dryRun {
		fmt.Println("\n· Nothing to provision — all agents already up to date.")
	}

	return nil
}

const IDS_FILE_PATH = ".ulk/managed-agents/ids.json"

type idsFile struct {
	Agents map[string]string `json:"agents"`
}

type maSSEEvent struct {
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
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

	resp, err := maStreamHTTPClient.Do(req)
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
