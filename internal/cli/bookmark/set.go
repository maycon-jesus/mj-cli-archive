package bookmark

import (
	"errors"

	"github.com/maycon-jesus/mj-cli/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newSetBookmarkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "set <name> <url>",
		Short:   "Set a bookmark for the current project",
		Aliases: []string{"add"},
		PreRunE: validateSetBookmarkArgs,
		RunE:    runSetBookmark,
	}

	return cmd
}

func validateSetBookmarkArgs(cmd *cobra.Command, args []string) error {
	if len(args) < 2 {
		return errors.New("bookmark name and URL are required")
	}
	return nil
}

func runSetBookmark(cmd *cobra.Command, args []string) error {
	name := args[0]
	url := args[1]

	viper.Set("bookmark.list."+name, url)
	config.SaveConfig()
	return nil
}
