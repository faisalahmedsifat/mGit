package meta

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/faisalahmedsifat/mgit/internal/errors"
)

type AgentStatus string

const (
	StatusActive  AgentStatus = "active"
	StatusMerged  AgentStatus = "merged"
	StatusRemoved AgentStatus = "removed"
)

type AgentMetadata struct {
	Name         string      `json:"name"`
	WorktreePath string      `json:"worktree_path"`
	RefNamespace string      `json:"ref_namespace"`
	HeadRef      string      `json:"head_ref"`
	IndexPath    string      `json:"index_path"`
	CreatedAt    time.Time   `json:"created_at"`
	Status       AgentStatus `json:"status"`
}

type AgentsRegistry struct {
	Version int             `json:"version"`
	Agents  []AgentMetadata `json:"agents"`
}

// LoadAgents loads the agents registry from .mgit/agents.json.
func LoadAgents(metaDir string) (*AgentsRegistry, error) {
	path := filepath.Join(metaDir, "agents.json")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return &AgentsRegistry{Version: 1, Agents: []AgentMetadata{}}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &errors.InternalError{Message: "failed to read agents.json", Cause: err}
	}

	var registry AgentsRegistry
	if err := json.Unmarshal(data, &registry); err != nil {
		return nil, &errors.InternalError{Message: "failed to parse agents.json", Cause: err}
	}

	return &registry, nil
}

// SaveAgents saves the agents registry to .mgit/agents.json.
func SaveAgents(metaDir string, registry *AgentsRegistry) error {
	path := filepath.Join(metaDir, "agents.json")
	data, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return &errors.InternalError{Message: "failed to serialize agents.json", Cause: err}
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return &errors.InternalError{Message: "failed to write agents.json", Cause: err}
	}

	return nil
}

// AddAgent adds an agent to the registry.
func AddAgent(metaDir string, agent AgentMetadata) error {
	registry, err := LoadAgents(metaDir)
	if err != nil {
		return err
	}

	for _, a := range registry.Agents {
		if a.Name == agent.Name {
			return &errors.UserError{Message: "agent already exists: " + agent.Name}
		}
	}
	registry.Agents = append(registry.Agents, agent)
	return SaveAgents(metaDir, registry)
}

// DeleteAgent removes an agent from the registry.
func DeleteAgent(metaDir string, name string) error {
	registry, err := LoadAgents(metaDir)
	if err != nil {
		return err
	}

	var found bool
	var newAgents []AgentMetadata
	for _, a := range registry.Agents {
		if a.Name == name {
			found = true
			continue
		}
		newAgents = append(newAgents, a)
	}

	if !found {
		return &errors.UserError{Message: fmt.Sprintf("agent '%s' not found", name)}
	}

	registry.Agents = newAgents
	return SaveAgents(metaDir, registry)
}
