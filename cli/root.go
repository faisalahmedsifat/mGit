package cli

import (
	stderrors "errors"
	"fmt"
	"os"

	"github.com/faisalahmedsifat/mgit/internal/errors"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "mgit",
	Short: "mGit is a Multi-Agent Git Orchestrator",
	Long: `mGit allows multiple AI coding agents to work concurrently on the same 
repository by providing isolated worktrees and namespaced refs.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		var userErr *errors.UserError
		var internalErr *errors.InternalError

		if stderrors.As(err, &userErr) {
			fmt.Fprintf(os.Stderr, "error: %s\n", userErr.Message)
			os.Exit(1)
		}

		if stderrors.As(err, &internalErr) {
			fmt.Fprintf(os.Stderr, "internal error: %v\n", internalErr)
			os.Exit(2)
		}

		var conflictErr *errors.ConflictError
		if stderrors.As(err, &conflictErr) {
			fmt.Fprintf(os.Stderr, "conflict: %s\n", conflictErr.Message)
			os.Exit(3)
		}

		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
