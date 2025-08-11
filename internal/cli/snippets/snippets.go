package snippets

import "github.com/spf13/cobra"

func NewSnippetsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "snippets",
		Short:   "Snippets",
		Aliases: []string{"sn"},
	}

	cmd.AddCommand(newPortForwardAutoblocsCmd())

	return cmd
}
