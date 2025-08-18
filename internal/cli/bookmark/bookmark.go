package bookmark

import (
	"github.com/spf13/cobra"
)

type a struct {
	ABC string
}

func NewBookmarkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "bookmark",
		Short:   "Manage bookmarks",
		Aliases: []string{"bk"},
	}

	cmd.AddCommand(newSetBookmarkCmd())
	cmd.AddCommand(newRemoveBookmarkCmd())
	cmd.AddCommand(newListBookmarkCmd())
	cmd.AddCommand(newOpenBookmarkCmd())

	return cmd
}
