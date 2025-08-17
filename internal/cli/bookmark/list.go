package bookmark

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newListBookmarkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List all bookmarks",
		Aliases: []string{"ls"},
		RunE:    runListBookmark,
	}

	return cmd
}

func runListBookmark(cmd *cobra.Command, args []string) error {
	bookmarks := viper.GetStringMapString("bookmark.list")

	for name, url := range bookmarks {
		if url == "" {
			continue // Skip empty bookmarks
		}
		cmd.Println(name + ": " + url)
	}
	return nil
}
