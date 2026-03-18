package worktree

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/faisalahmedsifat/mgit/internal/errors"
	"github.com/faisalahmedsifat/mgit/internal/meta"
	"github.com/faisalahmedsifat/mgit/internal/repo"
)

// Create shells out to `git worktree add` to create the agent's worktree.
func Create(r *repo.MGitRepo, agent meta.AgentMetadata) error {
	// 1. git worktree add <path> -b <headRef>
	// Note: We omit --no-checkout because it conflicts with --orphan (inferred on empty repos)
	cmd := exec.Command("git", "worktree", "add", "-b", agent.Name, agent.WorktreePath)
	cmd.Dir = r.Root
	if out, err := cmd.CombinedOutput(); err != nil {
		return &errors.InternalError{Message: fmt.Sprintf("failed to create git worktree: %s", string(out)), Cause: err}
	}

	// 2. Adjust the dummy branch to the actual namespaced ref
	// We created a dummy branch because git worktree add requires a branch name.
	// Now we point the worktree's HEAD to our namespaced ref.
	headFile := filepath.Join(agent.WorktreePath, ".git")
	// If it's a file (worktree gitfile), we need to find the actual git dir
	data, err := os.ReadFile(headFile)
	if err != nil {
		return &errors.InternalError{Message: "failed to read worktree gitfile", Cause: err}
	}

	gitDirLink := string(data)
	if !filepath.IsAbs(gitDirLink) && len(gitDirLink) > 8 {
		// handle 'gitdir: /path/to/.git/worktrees/name'
		link := gitDirLink[8:]
		link = filepath.Clean(strings.TrimSpace(link))
		if !filepath.IsAbs(link) {
			link = filepath.Join(agent.WorktreePath, link)
		}

		actualHeadFile := filepath.Join(link, "HEAD")
		if err := os.WriteFile(actualHeadFile, []byte("ref: "+agent.HeadRef+"\n"), 0644); err != nil {
			return &errors.InternalError{Message: "failed to set worktree HEAD", Cause: err}
		}
	}

	// 3. Configure per-agent index
	// We'll use the git config for the worktree if possible, or relative index path
	// In mGit, we store the index in .mgit/indexes/<name>.idx
	configCmd := exec.Command("git", "-C", agent.WorktreePath, "config", "--local", "core.worktree", agent.WorktreePath)
	if out, err := configCmd.CombinedOutput(); err != nil {
		return &errors.InternalError{Message: fmt.Sprintf("failed to configure worktree core.worktree: %s", string(out)), Cause: err}
	}

	// 4. Initial checkout of main (if exists)
	checkoutCmd := exec.Command("git", "-C", agent.WorktreePath, "checkout", "main", "--", ".")
	// Check if main exists first
	if out, err := checkoutCmd.CombinedOutput(); err != nil {
		// If main doesn't exist, it might be a fresh repo, just continue
		fmt.Printf("Warning: initial checkout failed (might be an empty repo): %s\n", string(out))
	}

	return nil
}

// Path returns the absolute worktree path for an agent.
func Path(repoRoot, agentName string) string {
	return filepath.Join(repoRoot, "agents", agentName)
}
