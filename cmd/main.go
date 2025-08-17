package main

import (
	"github.com/maycon-jesus/mj-cli/internal/cli/root"
	"github.com/maycon-jesus/mj-cli/internal/config"
)

// main is the entry point of the application. It loads configurations, initializes the root command, and executes it.
func main() {
	config.LoadConfigs()
	cmd := root.NewRootCmd()

	cmd.Execute()
}
