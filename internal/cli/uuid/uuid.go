package uuid

import "github.com/spf13/cobra"

// NewUuidCmd initializes and returns a new cobra.Command for generating UUIDs.
func NewUuidCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uuid",
		Short: "Generate uuids",
	}

	cmd.AddCommand(newUuidV4Cmd())
	cmd.AddCommand(newUuidV7Cmd())

	return cmd
}
