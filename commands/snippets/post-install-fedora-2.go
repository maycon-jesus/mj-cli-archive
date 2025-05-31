package snippets

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"os"

	post_install "github.com/maycon-jesus/mj-cli/utils/post-install"
	"github.com/spf13/cobra"
)

var PostInstallFedora2Command = &cobra.Command{
	Use: "post-install-fedora2",
	Run: RunPostInstallFedora2Command,
}

func RunPostInstallFedora2Command(cmd *cobra.Command, args []string) {
	inputBytes := bufio.NewScanner(os.Stdin)
	allLines := ""
	for inputBytes.Scan() {
		line := inputBytes.Text()
		allLines += line + "\n"
		fmt.Println("Line read", line)
	}

	config := post_install.ReadPostInstallConfig([]byte(allLines))
	errs := post_install.ValidatePostInstallConfig(config)
	if len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		panic(errors.New("ERRO"))
	}
	post_install.RunPostInstall(config)
}

func GetPostInstallFedora2Command() *cobra.Command {
	return PostInstallFedora2Command
}
