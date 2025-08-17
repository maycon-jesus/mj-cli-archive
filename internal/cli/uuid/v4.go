package uuid

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

// newUuidV4Cmd creates a new Cobra command for generating and printing a UUID v4 to the standard output.
func newUuidV4Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "v4",
		Short: "Generate a new UUID v4",
		Run:   runV4Command,
	}

	return cmd
}

// runV4Command executes the given Cobra command, generates a new UUID v4, and prints it to the standard output.
func runV4Command(cmd *cobra.Command, args []string) {
	u := uuid.New()
	fmt.Println(u)
}
