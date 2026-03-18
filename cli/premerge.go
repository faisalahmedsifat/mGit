package cli

import (
	"fmt"
	"strings"

	"github.com/faisalahmedsifat/mgit/internal/merge"
	"github.com/faisalahmedsifat/mgit/internal/repo"
	"github.com/spf13/cobra"
)

var preMergeCmd = &cobra.Command{
	Use:   "pre-merge <agents...>",
	Short: "Preview merge outcome for one or more agents",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := repo.Open()
		if err != nil {
			return err
		}

		// Use 'main' as base branch by default
		analysis, err := merge.Analyze(r, args, "main")
		if err != nil {
			return err
		}

		tier1 := 0
		tier2 := 0
		tier3 := 0

		fmt.Printf("Pre-merge analysis for agents: %s\n", strings.Join(args, ", "))
		fmt.Println(strings.Repeat("-", 40))

		for _, fa := range analysis {
			status := "AUTO"
			if fa.Tier == 2 {
				status = "STRUCTURED"
				tier2++
			} else if fa.Tier == 3 {
				status = "CONFLICT"
				tier3++
			} else {
				tier1++
			}
			fmt.Printf("%-10s %s\n", status, fa.Path)
		}

		fmt.Println(strings.Repeat("-", 40))
		fmt.Printf("Summary:\n")
		fmt.Printf("  Tier 1 (Auto):       %d files\n", tier1)
		fmt.Printf("  Tier 2 (Structured): %d files\n", tier2)
		fmt.Printf("  Tier 3 (Conflict):   %d files\n", tier3)

		if tier3 > 0 {
			fmt.Println("\nWarning: Overlapping changes detected. Merge will require manual resolution.")
		} else {
			fmt.Println("\nClean merge possible.")
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(preMergeCmd)
}
