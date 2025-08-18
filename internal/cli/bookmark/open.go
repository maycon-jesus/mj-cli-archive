package bookmark

import (
	"errors"

	"github.com/maycon-jesus/mj-cli/internal/config"
	"github.com/maycon-jesus/mj-cli/pkg/so"
	"github.com/spf13/cobra"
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

	cfg, err := config.NewBookmarkConfig()
	cobra.CheckErr(err)

	url, exists := cfg.GetBookmark(name)

	if !exists {
		return errors.New("bookmark not found")
	}

	return so.OpenBrowserUrl(url)
}
