package uuid

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

// newUuidV7Cmd creates a Cobra command for generating and displaying a UUID v7.
func newUuidV7Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "v7",
		Short: "Generate a new UUID v7",
		Run:   runV7Command,
	}

	return cmd
}

// RunV7Command executes the given Cobra command, generates a UUID v7, and prints it to the standard output.
func runV7Command(cmd *cobra.Command, args []string) {
	u, e := uuid.NewV7()
	if e != nil {
		panic(e)
	}
	fmt.Println(u)
}
