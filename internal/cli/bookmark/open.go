package bookmark

import (
	"errors"

	"github.com/maycon-jesus/mj-cli/pkg/so"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newOpenBookmarkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "open <name>",
		Short:   "Open a bookmark in the default browser",
		Aliases: []string{"o"},
		PreRunE: validateOpenBookmarkArgs,
		RunE:    runOpenBookmark,
	}

	return cmd
}

func validateOpenBookmarkArgs(cmd *cobra.Command, args []string) error {
	if len(args) < 1 {
		return errors.New("bookmark name is required")
	}
	return nil
}

func runOpenBookmark(cmd *cobra.Command, args []string) error {
	name := args[0]
	url := viper.GetString("bookmark.list." + name)

	if url == "" {
		return errors.New("bookmark not found")
	}

	return so.OpenBrowserUrl(url)
}
