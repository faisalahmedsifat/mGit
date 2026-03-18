package agent

import (
	"fmt"

	"github.com/faisalahmedsifat/mgit/internal/meta"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/go-git/go-git/v5"
)

type WorkspaceStatus struct {
	Staged    []string
	Unstaged  []string
	Untracked []string
}

// GetStatus returns the worktree status for a specific agent.
func GetStatus(r *repo.MGitRepo, agentName string) (*WorkspaceStatus, error) {
	registry, err := meta.LoadAgents(r.MetaDir)
	if err != nil {
		return nil, err
	}

	var target *meta.AgentMetadata
	for _, a := range registry.Agents {
		if a.Name == agentName {
			target = &a
			break
		}
	}

	if target == nil {
		return nil, fmt.Errorf("agent not found: %s", agentName)
	}

	// Open the agent's worktree as a repository
	agentRepo, err := git.PlainOpen(target.WorktreePath)
	if err != nil {
		return nil, err
	}

	wt, err := agentRepo.Worktree()
	if err != nil {
		return nil, err
	}

	status, err := wt.Status()
	if err != nil {
		return nil, err
	}

	ws := &WorkspaceStatus{}
	for path, s := range status {
		if s.Staging != git.Unmodified && s.Staging != git.Untracked {
			ws.Staged = append(ws.Staged, path)
		}
		if s.Worktree != git.Unmodified && s.Worktree != git.Untracked {
			ws.Unstaged = append(ws.Unstaged, path)
		}
		if s.Staging == git.Untracked {
			ws.Untracked = append(ws.Untracked, path)
		}
	}

	return ws, nil
}
