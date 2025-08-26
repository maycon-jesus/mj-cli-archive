package automator

import "github.com/spf13/cobra"

func NewAutomatorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "automator",
		Short:   "Manage automator workflows",
		Aliases: []string{"auto"},
	}

	cmd.AddCommand(newRunAutomatorCmd())

	return cmd
}
