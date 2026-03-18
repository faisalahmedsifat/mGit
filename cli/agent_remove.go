package cli

import (
	"fmt"
	"os"

	"github.com/faisalahmedsifat/mgit/internal/meta"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/spf13/cobra"
)

var agentRemoveCmd = &cobra.Command{
	Use:     "remove <name>",
	Aliases: []string{"rm"},
	Short:   "Remove an agent and its workspace",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		r, err := repo.Open()
		if err != nil {
			return err
		}

		// 1. Load metadata to get path
		registry, err := meta.LoadAgents(r.MetaDir)
		if err != nil {
			return err
		}

		var target *meta.AgentMetadata
		for _, a := range registry.Agents {
			if a.Name == name {
				target = &a
				break
			}
		}

		if target == nil {
			return fmt.Errorf("agent not found: %s", name)
		}

		fmt.Printf("Removing agent '%s' and its workspace at %s...\n", name, target.WorktreePath)

		// 2. Delete physical worktree
		if err := os.RemoveAll(target.WorktreePath); err != nil {
			fmt.Printf("Warning: failed to delete worktree directory: %v\n", err)
		}

		// 3. Remove from metadata
		if err := meta.DeleteAgent(r.MetaDir, name); err != nil {
			return err
		}

		fmt.Printf("Agent '%s' removed successfully.\n", name)
		return nil
	},
}

func init() {
	agentCmd.AddCommand(agentRemoveCmd)
}
