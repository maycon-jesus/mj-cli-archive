package post_install

import (
	"fmt"

	"github.com/maycon-jesus/mj-cli/utils/terminal"
	"github.com/spf13/cobra"
)

var defaultTerminalOptions = terminal.RunCommandOptions{
	Debug: true,
}

func createTerminalOptions() terminal.RunCommandOptions {
	return terminal.RunCommandOptions{
		Debug: true,
	}
}

func printGroupName(groupName string) {
	fmt.Println("====[" + groupName + "]====")
}

func printGroupCommand(cmd string) {
	fmt.Println("==> " + cmd)
}

func execCommand(command string, topts terminal.RunCommandOptions) {
	printGroupCommand("Executando o comando: " + command)
	err := terminal.RunCommandRealtime(command, topts)
	if err != nil {
		printGroupCommand("Erro ao executar o comando")
		cobra.CheckErr(err)
		return
	}
}
