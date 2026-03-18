package cli

import (
	"fmt"
	"strings"

	"github.com/faisalahmedsifat/mgit/internal/errors"
	"github.com/faisalahmedsifat/mgit/internal/merge"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/spf13/cobra"
)

var mergeInto string

var mergeCmd = &cobra.Command{
	Use:   "merge <agents...>",
	Short: "Merge work from one or more agents into a branch",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return err
		}

		fmt.Printf("Merging agents: %s into '%s'...\n", strings.Join(args, ", "), mergeInto)

		// 1. Analyze
		analysis, err := merge.Analyze(r, args, mergeInto)
		if err != nil {
			return err
		}

		// 2. Apply
		results, err := merge.Apply(r, analysis, mergeInto)
		if err != nil {
			return err
		}

		conflictedFiles := 0
		for _, res := range results {
			if !res.Applied || len(res.Conflicts) > 0 {
				conflictedFiles++
				fmt.Printf("CONFLICT: %s (Tier %d)\n", res.Path, res.Tier)
				for _, c := range res.Conflicts {
					fmt.Printf("  → Conflict ID: %s\n", c.ID)
				}
			} else {
				fmt.Printf("MERGED:   %s\n", res.Path)
			}
		}

		if conflictedFiles > 0 {
			fmt.Printf("\nMerge completed with %d conflicts.\n", conflictedFiles)
			fmt.Println("Conflict markers have been injected into the files.")
			fmt.Println("Please resolve conflicts and commit manually.")
			return &errors.ConflictError{Message: fmt.Sprintf("merge completed with %d conflicts", conflictedFiles)}
		}

		fmt.Println("\nMerge successful! All changes applied.")
		return nil
	},
}

func init() {
	mergeCmd.Flags().StringVar(&mergeInto, "into", "main", "Target branch for merge")
	rootCmd.AddCommand(mergeCmd)
}
