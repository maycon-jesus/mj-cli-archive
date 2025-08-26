package utils

import "github.com/spf13/cobra"

// Use a type alias so callers can assign values of this type to fields
// that expect the unnamed function signature (e.g. cobra.Command.PreRunE/RunE).
type CobraRun = func(cmd *cobra.Command, args []string) error

func CobraRunAll[T CobraRun](funcs ...T) CobraRun {
	return func(cmd *cobra.Command, args []string) error {
		for _, run := range funcs {
			if err := run(cmd, args); err != nil {
				return err
			}
		}
		return nil
	}
}
