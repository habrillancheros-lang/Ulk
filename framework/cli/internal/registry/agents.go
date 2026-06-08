package registry

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

// Agent is one entry in framework/agents/registry.json (the subset used by
// `ulk agents stats`; unknown JSON fields are ignored).
type Agent struct {
	Name        string   `json:"name"`
	File        string   `json:"file"`
	Category    string   `json:"category"`
	Model       string   `json:"model"`
	Phase       string   `json:"phase"`
	Description string   `json:"description"`
	Tools       []string `json:"tools"`
	Effort      string   `json:"effort"`
}

// AgentRegistry is the top-level structure of framework/agents/registry.json.
type AgentRegistry struct {
	Generated string  `json:"generated"`
	Generator string  `json:"generator"`
	Count     int     `json:"count"`
	Agents    []Agent `json:"agents"`
}

// LoadAgentRegistry parses an agents registry.json file.
func LoadAgentRegistry(path string) (*AgentRegistry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r AgentRegistry
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// AgentStats is the registry composition. The true agent count is always
// len(Agents); the registry's own Count field is checked against it.
type AgentStats struct {
	Total         int            `json:"total"`
	CountFieldOK  bool           `json:"count_field_ok"` // registry.Count == len(Agents)
	DeclaredCount int            `json:"declared_count"` // value of the registry Count field
	ByCategory    map[string]int `json:"by_category"`
	ByModel       map[string]int `json:"by_model"`
	ByPhase       map[string]int `json:"by_phase"`
}

// Stats computes the composition of the registry.
func (r *AgentRegistry) Stats() AgentStats {
	s := AgentStats{
		Total:         len(r.Agents),
		DeclaredCount: r.Count,
		CountFieldOK:  r.Count == len(r.Agents),
		ByCategory:    map[string]int{},
		ByModel:       map[string]int{},
		ByPhase:       map[string]int{},
	}
	for _, a := range r.Agents {
		s.ByCategory[orUnset(a.Category)]++
		s.ByModel[orUnset(a.Model)]++
		s.ByPhase[orUnset(a.Phase)]++
	}
	return s
}

func orUnset(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(unset)"
	}
	return s
}

// NamesSet returns a lowercase-keyed lookup set of all agent names.
func (r *AgentRegistry) NamesSet() map[string]bool {
	m := make(map[string]bool, len(r.Agents))
	for _, a := range r.Agents {
		m[strings.ToLower(a.Name)] = true
	}
	return m
}

// AgentUsage is best-effort runtime usage derived from
// .ulk-reports/accountability.jsonl. Attribution is incomplete by design:
// until agent attribution is auto-propagated (accountability protocol v1.2),
// many mutations carry agent="unknown". Callers MUST surface AttributionRatio
// and never present absence of activity as proof an agent is unused.
type AgentUsage struct {
	Available        bool           `json:"available"`
	TotalMutations   int            `json:"total_mutations"`
	Attributed       int            `json:"attributed"`
	Unknown          int            `json:"unknown"`
	ByAgent          map[string]int `json:"by_agent"`
	AttributionRatio float64        `json:"attribution_ratio"`
}

type accountabilityEntry struct {
	Agent string `json:"agent"`
}

// LoadAgentUsage parses .ulk-reports/accountability.jsonl. A missing file is
// not an error: it returns an AgentUsage with Available=false.
func LoadAgentUsage(path string) (*AgentUsage, error) {
	u := &AgentUsage{ByAgent: map[string]int{}}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return u, nil
		}
		return nil, err
	}
	defer f.Close()

	u.Available = true
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e accountabilityEntry
		if json.Unmarshal([]byte(line), &e) != nil {
			continue // skip malformed lines
		}
		u.TotalMutations++
		if e.Agent == "" || e.Agent == "unknown" {
			u.Unknown++
			continue
		}
		u.Attributed++
		u.ByAgent[e.Agent]++
	}
	if u.TotalMutations > 0 {
		u.AttributionRatio = float64(u.Attributed) / float64(u.TotalMutations)
	}
	return u, sc.Err()
}
