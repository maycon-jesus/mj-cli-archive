package main

import (
	"os"

	"github.com/maycon-jesus/mj-cli/internal/cli/root"
	"github.com/maycon-jesus/mj-cli/internal/config"
)

func main() {
	config.LoadConfigs()
	cmd := root.NewRootCmd()

	err := cmd.Execute()
	if err != nil {
		println(err.Error())
		os.Exit(-1)
	}
}
