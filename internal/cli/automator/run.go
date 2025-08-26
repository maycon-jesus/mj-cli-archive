package automator

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"strings"

	"github.com/maycon-jesus/mj-cli/internal/utils"
	"github.com/maycon-jesus/mj-cli/pkg/automator"
	"github.com/spf13/cobra"
)

// Package automator provides CLI support to execute automator workflows.
// It wires Cobra commands that read workflow JSON files, execute them, and
// write execution results to an output file.

// newRunAutomatorCmd creates the 'run' Cobra command used to execute automator
// workflows from a JSON file. It registers flags and validation hooks, and
// returns the constructed command ready to be attached to the root command.
func newRunAutomatorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "run <workflow-file>",
		Short:   "Run an automator workflow from a JSON file",
		PreRunE: utils.CobraRunAll(validateAutomatorArgs, validateAutomatorFlagOutput),
		RunE:    runAutomator,
	}

	cmd.Flags().StringP("output", "o", "output.json", "Specify output file for results")

	return cmd
}

// validateAutomatorArgs checks the command arguments for the 'run' command.
// It returns an error when no workflow path is provided, when an argument is
// empty, when the file cannot be stat'ed, or when the file does not end with
// the '.json' extension.
func validateAutomatorArgs(cmd *cobra.Command, args []string) error {
	if len(args) < 1 {
		return errors.New("workflow file path is required")
	}
	for _, arg := range args {
		if arg == "" {
			return errors.New("empty argument provided")
		}
		fi, err := os.Stat(arg)
		if !os.IsExist(err) {
			return err
		}

		if isJson := strings.HasSuffix(fi.Name(), ".json"); !isJson {
			return errors.New("workflow file must be a .json file")
		}
	}
	return nil
}

// validateAutomatorFlagOutput validates the output flag provided to the
// 'run' command. It ensures the flag exists, is not empty, and points to a
// file whose name ends with '.json'.
func validateAutomatorFlagOutput(cmd *cobra.Command, args []string) error {
	output, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}
	if output == "" {
		return errors.New("output file path cannot be empty")
	}
	if !strings.HasSuffix(output, ".json") {
		return errors.New("output file must be a .json file")
	}
	return nil
}

// runAutomator executes the workflows described by each provided file path.
// For each workflow file it reads the JSON, unmarshals into an automator.Workflow,
// runs the workflow, marshals the resulting workflow state to JSON, and writes
// the output to the path provided by the 'output' flag.
func runAutomator(cmd *cobra.Command, args []string) error {
	for _, filePath := range args {
		workflow := automator.NewWorkflow()
		workflowFile, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}

		json.Unmarshal(workflowFile, &workflow)
		workflow.Execute()

		resultJson, _ := json.MarshalIndent(workflow, "", "  ")
		outputFilePath, err := cmd.Flags().GetString("output")
		if err != nil {
			return err
		}
		os.MkdirAll(path.Dir(outputFilePath), os.ModePerm)
		os.WriteFile(outputFilePath, resultJson, os.ModePerm)
	}

	return nil
}
