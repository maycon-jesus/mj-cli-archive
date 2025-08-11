package main

import (
	"os"

	"github.com/maycon-jesus/mj-cli/internal/cli/root"
)

func main() {
	cmd := root.NewRootCmd()

	err := cmd.Execute()
	if err != nil {
		println(err.Error())
		os.Exit(-1)
	}
}
