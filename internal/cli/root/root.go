package root

import (
	"github.com/maycon-jesus/mj-cli/internal/cli/automator"
	"github.com/maycon-jesus/mj-cli/internal/cli/bookmark"
	"github.com/maycon-jesus/mj-cli/internal/cli/snippets"
	"github.com/maycon-jesus/mj-cli/internal/cli/uuid"
	"github.com/maycon-jesus/mj-cli/internal/config"
	"github.com/spf13/cobra"
)

// getConfigDefinitionRootCmd returns the root configuration definition map for the CLI.
func getConfigDefinitionRootCmd() config.ConfigDefinition {
	return config.ConfigDefinition{}
}

// NewRootCmd initializes and returns the root command for the CLI, registering configurations and adding subcommands.
func NewRootCmd() *cobra.Command {
	config.RegisterConfigDefinition(getConfigDefinitionRootCmd())

	cmd := &cobra.Command{
		Use:   "mj-cli",
		Short: "mj-cli os a command line interface with tools to day-to-day tasks.",
		Long:  `mj-cli os a command line interface with tools to day-to-day tasks.`,
	}

	cmd.AddCommand(snippets.NewSnippetsCmd())
	cmd.AddCommand(uuid.NewUuidCmd())
	cmd.AddCommand(bookmark.NewBookmarkCmd())
	cmd.AddCommand(automator.NewAutomatorCmd())

	return cmd
}
