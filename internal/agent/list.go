package agent

import (
	"github.com/faisalahmedsifat/mgit/internal/meta"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

type AgentInfo struct {
	Metadata   meta.AgentMetadata
	LastCommit *object.Commit
}

// ListAgents returns a list of all agents with their last commit info.
func ListAgents(r *repo.MGitRepo) ([]AgentInfo, error) {
	registry, err := meta.LoadAgents(r.MetaDir)
	if err != nil {
		return nil, err
	}

	var infos []AgentInfo
	for _, a := range registry.Agents {
		info := AgentInfo{Metadata: a}

		// Try to get the last commit
		ref, err := r.GitRepo.Reference(plumbing.ReferenceName(a.HeadRef), true)
		if err == nil {
			commit, err := r.GitRepo.CommitObject(ref.Hash())
			if err == nil {
				info.LastCommit = commit
			}
		}

		infos = append(infos, info)
	}

	return infos, nil
}
