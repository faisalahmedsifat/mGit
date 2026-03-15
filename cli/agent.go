package cli

import (
	"github.com/spf13/cobra"
)

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Manage AI agent workspaces",
}

func init() {
	rootCmd.AddCommand(agentCmd)
}
