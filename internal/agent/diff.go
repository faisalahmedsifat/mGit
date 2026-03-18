package agent

import (
	"fmt"

	"github.com/faisalahmedsifat/mgit/internal/meta"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/go-git/go-git/v5/plumbing"
)

// GetDiff produces a unified diff between two agent names.
// If agentB is empty, it compares agentA against "main".
func GetDiff(r *repo.MGitRepo, agentA, agentB string) (string, error) {
	hashA, err := resolveAgentHash(r, agentA)
	if err != nil {
		return "", err
	}

	var hashB plumbing.Hash
	if agentB == "" {
		// Default to main or master
		ref, err := r.GitRepo.Reference(plumbing.ReferenceName("refs/heads/main"), true)
		if err != nil {
			ref, err = r.GitRepo.Reference(plumbing.ReferenceName("refs/heads/master"), true)
		}

		if err != nil {
			return "", fmt.Errorf("could not resolve main or master branch: %w", err)
		}
		hashB = ref.Hash()
	} else {
		hashB, err = resolveAgentHash(r, agentB)
		if err != nil {
			return "", err
		}
	}

	commitA, _ := r.GitRepo.CommitObject(hashA)
	commitB, _ := r.GitRepo.CommitObject(hashB)

	treeA, _ := commitA.Tree()
	treeB, _ := commitB.Tree()

	patch, err := treeB.Patch(treeA) // Diff B -> A (what agentA did relative to B)
	if err != nil {
		return "", err
	}

	return patch.String(), nil
}

func resolveAgentHash(r *repo.MGitRepo, name string) (plumbing.Hash, error) {
	registry, err := meta.LoadAgents(r.MetaDir)
	if err != nil {
		return plumbing.ZeroHash, err
	}

	for _, a := range registry.Agents {
		if a.Name == name {
			ref, err := r.GitRepo.Reference(plumbing.ReferenceName(a.HeadRef), true)
			if err != nil {
				return plumbing.ZeroHash, fmt.Errorf("agent '%s' has no commits", name)
			}
			return ref.Hash(), nil
		}
	}

	return plumbing.ZeroHash, fmt.Errorf("agent not found: %s", name)
}
