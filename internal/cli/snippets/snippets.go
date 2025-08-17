package snippets

import "github.com/spf13/cobra"

// NewSnippetsCmd creates a root command for managing snippets and adds subcommands to it.
func NewSnippetsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "snippets",
		Short:   "Snippets",
		Aliases: []string{"sn"},
	}

	cmd.AddCommand(newPortForwardAutoblocsCmd())

	return cmd
}
