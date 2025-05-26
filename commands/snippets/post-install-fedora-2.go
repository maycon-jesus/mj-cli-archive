package snippets

import (
	"bufio"
	_ "embed"
	"fmt"
	post_install "github.com/maycon-jesus/mj-cli/utils/post-install"
	"github.com/spf13/cobra"
	"os"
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
	post_install.RunPostInstall(config)
}

func GetPostInstallFedora2Command() *cobra.Command {
	return PostInstallFedora2Command
}
