package post_install

import (
	"fmt"
	"github.com/maycon-jesus/mj-cli/utils/terminal"
	"github.com/spf13/cobra"
)

var terminalOptions = terminal.RunCommandOptions{
	Debug: true,
}

func printGroupName(groupName string) {
	fmt.Println("====[" + groupName + "]====")
}

func printGroupCommand(cmd string) {
	fmt.Println("==> " + cmd)
}

func execCommandsGroup(groupName string, commands []string) {
	printGroupName(groupName)
	for _, command := range commands {
		execCommand(command)
	}
}

func execCommand(command string) {
	printGroupCommand("Executando o comando: " + command)
	err := terminal.RunCommandRealtime(command, terminalOptions)
	if err != nil {
		printGroupCommand("Erro ao executar o comando")
		cobra.CheckErr(err)
		return
	}
}
