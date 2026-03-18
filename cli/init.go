package cli

import (
	"fmt"

	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init [path]",
	Short: "Initialize a mGit repository",
	Long: `Initialize a mGit repository. Creates .mgit/ directory and sets up 
shared object store. If path is omitted, initializes in the current directory.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}

		_, err := repo.Init(path)
		if err != nil {
			return err
		}

		fmt.Printf("Initialized empty mGit repository in %s\n", path)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
