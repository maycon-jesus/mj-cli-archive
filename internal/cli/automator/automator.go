// Package automator provides CLI commands to manage automator workflows.
//
// It exposes a root `automator` command and registers subcommands that
// implement specific automator actions (for example, the run subcommand).
package automator

import "github.com/spf13/cobra"

// NewAutomatorCmd constructs and returns the root cobra command for automator.
//
// The returned command is configured with usage, a short description, and
// aliases. Available subcommands are registered prior to returning the command.
//
// Returns:
//
//	*cobra.Command configured as the automator root command.
//
// Notes:
//   - This function does not execute any actions by itself; behavior is
//     implemented by the registered subcommands.
//   - Subcommands such as newRunAutomatorCmd are expected to be defined in
//     the same package and return *cobra.Command.
func NewAutomatorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "automator",
		Short:   "Manage automator workflows",
		Aliases: []string{"auto"},
	}

	// Register subcommands for automator operations.
	cmd.AddCommand(newRunAutomatorCmd())

	return cmd
}
