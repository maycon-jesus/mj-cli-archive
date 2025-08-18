package bookmark

import (
	"github.com/maycon-jesus/mj-cli/internal/config"
	"github.com/spf13/cobra"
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
	cfg, err := config.NewBookmarkConfig()
	cobra.CheckErr(err)

	for name, url := range cfg.GetAllBookmarks() {
		if url == "" {
			continue // Skip empty bookmarks
		}
		cmd.Println(name + ": " + url)
	}
	return nil
}
