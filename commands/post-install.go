package commands

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	post_install "github.com/maycon-jesus/mj-cli/utils/post-install"
	"github.com/spf13/cobra"
)

var PostInstallCommand = &cobra.Command{
	Use: "post-install",
	Run: RunPostInstallCommand,
}

func RunPostInstallCommand(cmd *cobra.Command, args []string) {
	inputBytes := bufio.NewScanner(os.Stdin)
	allLines := ""
	for inputBytes.Scan() {
		line := inputBytes.Text()
		allLines += line + "\n"
	}

	config := post_install.ReadPostInstallConfig([]byte(allLines))
	errs := post_install.ValidatePostInstallConfig(config)
	if len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		panic(errors.New("ERRO"))
	}
	errors := post_install.RunPostInstall(config)
	for _, err := range errors {
		fmt.Println(err)
	}
	if len(errors) > 0 {
		panic(errors[0])
	}
	fmt.Println("Post-installation completed successfully.")
}

func GetPostInstallCommand() *cobra.Command {
	return PostInstallCommand
}
