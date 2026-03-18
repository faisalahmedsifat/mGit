package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/faisalahmedsifat/mgit/internal/meta"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/faisalahmedsifat/mgit/internal/worktree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMGitAgentInit(t *testing.T) {
	dir := t.TempDir()

	r, err := repo.Init(dir)
	require.NoError(t, err)

	// Set git config for testing
	cmd := exec.Command("git", "-C", dir, "config", "user.email", "test@example.com")
	require.NoError(t, cmd.Run())
	cmd = exec.Command("git", "-C", dir, "config", "user.name", "Test User")
	require.NoError(t, cmd.Run())

	// Need at least one commit for checkout to work during agent init
	cmd = exec.Command("git", "-C", dir, "commit", "--allow-empty", "-m", "initial commit")
	require.NoError(t, cmd.Run())

	agent := meta.AgentMetadata{
		Name:         "agentA",
		WorktreePath: filepath.Join(dir, "agents", "agentA"),
		HeadRef:      "refs/agents/agentA/heads/main",
		Status:       meta.StatusActive,
	}

	err = worktree.Create(r, agent)
	require.NoError(t, err)

	// Verify worktree directory exists
	_, err = os.Stat(agent.WorktreePath)
	assert.NoError(t, err)

	// Verify worktree HEAD points to agent ref
	// Since worktree uses a gitfile, we check the actual git dir
	_, err = os.ReadFile(filepath.Join(agent.WorktreePath, ".git"))
	require.NoError(t, err)
	// Example content: gitdir: /tmp/.../.git/worktrees/agentA

	// Verify we can commit in the worktree
	cmd = exec.Command("git", "-C", agent.WorktreePath, "commit", "--allow-empty", "-m", "agent commit")
	require.NoError(t, cmd.Run())

	// Verify the commit is in the agent's ref, NOT in main
	cmd = exec.Command("git", "-C", dir, "rev-parse", "refs/agents/agentA/heads/main")
	out, err := cmd.CombinedOutput()
	assert.NoError(t, err, string(out))

	cmd = exec.Command("git", "-C", dir, "rev-parse", "main")
	mainOut, _ := cmd.CombinedOutput()
	assert.NotEqual(t, string(out), string(mainOut))
}
