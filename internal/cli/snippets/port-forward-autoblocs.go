package snippets

import (
	"time"

	"github.com/maycon-jesus/mj-cli/utils/terminal"
	"github.com/spf13/cobra"
)

// checkIsLogged validates if the user has an active session by attempting to retrieve an identity token using gcloud CLI.
// Returns true if successfully authenticated, otherwise returns false.
func checkIsLoggedGcloud() bool {
	_, err := terminal.RunCommand("gcloud", []string{"auth", "print-identity-token"})

	if err != nil {
		return false
	}
	return true
}

// gcloudLogin ensures the user is authenticated with gcloud by checking logged-in status and triggering login if necessary.
func gcloudLogin() {
	logged := checkIsLoggedGcloud()
	if logged {
		return
	}

	err := terminal.RunCommandRealtime("gcloud auth login", terminal.RunCommandOptions{})
	cobra.CheckErr(err)
}

func runPortForwardAutoblocsCmd(cmd *cobra.Command, args []string) {
	gcloudLogin()

	for {
		terminal.RunCommandRealtime("kubectl port-forward --namespace apps autoblocs-api-infra-api-0 8081:8080", terminal.RunCommandOptions{})
		time.Sleep(3 * time.Second)
	}
}

func newPortForwardAutoblocsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "port-forward-autoblocs-api",
		Short: "Port-forward para o Autoblocs API",
		Run:   runPortForwardAutoblocsCmd,
	}

	return cmd
}
