package root

import (
	"github.com/maycon-jesus/mj-cli/internal/cli/snippets"
	"github.com/maycon-jesus/mj-cli/internal/config"
	"github.com/spf13/cobra"
)

func getConfigDefinitionRootCmd() config.ConfigDefinition {
	return config.ConfigDefinition{}
}

func NewRootCmd() *cobra.Command {
	config.RegisterConfigDefinition(getConfigDefinitionRootCmd())

	cmd := &cobra.Command{
		Use:   "mj-cli",
		Short: "mj-cli os a command line interface with tools to day-to-day tasks.",
		Long:  `mj-cli os a command line interface with tools to day-to-day tasks.`,
	}

	cmd.AddCommand(snippets.NewSnippetsCmd())

	return cmd
}
