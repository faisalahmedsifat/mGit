package cli

import (
	"fmt"

	"github.com/faisalahmedsifat/mgit/internal/agent"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff <agentA> [agentB]",
	Short: "Show cross-agent diff",
	Long:  `Show a cross-agent diff. If agentB is omitted, compares agentA against the main branch.`,
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		agentA := args[0]
		agentB := ""
		if len(args) > 1 {
			agentB = args[1]
		}

		r, err := repo.Open()
		if err != nil {
			return err
		}

		diff, err := agent.GetDiff(r, agentA, agentB)
		if err != nil {
			return err
		}

		if diff == "" {
			fmt.Println("No differences found.")
		} else {
			fmt.Print(diff)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(diffCmd)
}
