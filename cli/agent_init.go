package cli

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/faisalahmedsifat/mgit/internal/meta"
	"github.com/faisalahmedsifat/mgit/internal/namespace"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/faisalahmedsifat/mgit/internal/worktree"
	"github.com/spf13/cobra"
)

var agentInitCmd = &cobra.Command{
	Use:   "init <name>",
	Short: "Create a new agent namespace and worktree",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if err := namespace.ValidateName(name); err != nil {
			return err
		}

		r, err := repo.Open()
		if err != nil {
			return err
		}

		wtPath := worktree.Path(r.Root, name)
		indexPath := filepath.Join(r.MetaDir, "indexes", name+".idx")

		agent := meta.AgentMetadata{
			Name:         name,
			WorktreePath: wtPath,
			RefNamespace: namespace.Namespace(name),
			HeadRef:      namespace.HeadRef(name),
			IndexPath:    indexPath,
			CreatedAt:    time.Now(),
			Status:       meta.StatusActive,
		}

		fmt.Printf("Creating agent workspace '%s'...\n", name)
		fmt.Printf("→ Namespace  %s\n", agent.RefNamespace)
		fmt.Printf("→ Worktree   %s\n", agent.WorktreePath)

		if err := worktree.Create(r, agent); err != nil {
			return err
		}

		fmt.Printf("→ Index      %s\n", agent.IndexPath)

		if err := meta.AddAgent(r.MetaDir, agent); err != nil {
			return err
		}

		fmt.Printf("\nAgent '%s' initialized.\n", name)
		fmt.Printf("To start working, run: cd %s\n", wtPath)
		return nil
	},
}

func init() {
	agentCmd.AddCommand(agentInitCmd)
}
