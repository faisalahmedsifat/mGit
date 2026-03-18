package cli

import (
	"fmt"

	"github.com/faisalahmedsifat/mgit/internal/agent"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/spf13/cobra"
)

var agentStatusCmd = &cobra.Command{
	Use:   "status <name>",
	Short: "Show detailed status for one agent",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		r, err := repo.Open()
		if err != nil {
			return err
		}

		status, err := agent.GetStatus(r, name)
		if err != nil {
			return err
		}

		fmt.Printf("Agent: %s\n", name)

		if len(status.Staged) > 0 {
			fmt.Println("\nStaged changes:")
			for _, f := range status.Staged {
				fmt.Printf("  modified: %s\n", f)
			}
		}

		if len(status.Unstaged) > 0 {
			fmt.Println("\nUnstaged changes:")
			for _, f := range status.Unstaged {
				fmt.Printf("  modified: %s\n", f)
			}
		}

		if len(status.Untracked) > 0 {
			fmt.Println("\nUntracked files:")
			for _, f := range status.Untracked {
				fmt.Printf("  %s\n", f)
			}
		}

		if len(status.Staged) == 0 && len(status.Unstaged) == 0 && len(status.Untracked) == 0 {
			fmt.Println("No changes in worktree.")
		}

		return nil
	},
}

func init() {
	agentCmd.AddCommand(agentStatusCmd)
}
