package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/faisalahmedsifat/mgit/internal/agent"
	"github.com/faisalahmedsifat/mgit/internal/fmtutil"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/spf13/cobra"
)

var agentListCmd = &cobra.Command{
	Use:   "list",
	Short: "Show all active agents",
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return err
		}

		infos, err := agent.ListAgents(r)
		if err != nil {
			return err
		}

		if len(infos) == 0 {
			fmt.Println("No agents found.")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', 0)
		fmt.Fprintln(w, "AGENT\tSTATUS\tUPDATED\tLAST COMMIT")

		for _, info := range infos {
			commitStr := "(no commits yet)"
			updatedStr := fmtutil.RelativeTime(info.Metadata.CreatedAt)

			if info.LastCommit != nil {
				commitStr = fmt.Sprintf("%.7s %s", info.LastCommit.Hash, info.LastCommit.Message)
				// Use commit time for "updated" if commit exists
				updatedStr = fmtutil.RelativeTime(info.LastCommit.Author.When)
			}

			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
				info.Metadata.Name,
				info.Metadata.Status,
				updatedStr,
				commitStr,
			)
		}
		w.Flush()

		return nil
	},
}

func init() {
	agentCmd.AddCommand(agentListCmd)
}
