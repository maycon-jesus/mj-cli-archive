package bookmark

import (
	"errors"

	"github.com/maycon-jesus/mj-cli/internal/config"
	"github.com/spf13/cobra"
)

func newRemoveBookmarkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "Remove <name>",
		Short:   "Remove a bookmark",
		Aliases: []string{"rm"},
		PreRunE: validateRemoveBookmarkArgs,
		RunE:    runRemoveBookmark,
	}

	return cmd
}

func validateRemoveBookmarkArgs(cmd *cobra.Command, args []string) error {
	if len(args) < 1 {
		return errors.New("bookmark name is required")
	}
	return nil
}

func runRemoveBookmark(cmd *cobra.Command, args []string) error {
	name := args[0]

	cfg, err := config.NewBookmarkConfig()
	cobra.CheckErr(err)

	cfg.RemoveBookmark(name)

	err = cfg.Save()
	cobra.CheckErr(err)
	return nil
}
