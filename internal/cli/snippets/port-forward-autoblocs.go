package snippets

import (
	"time"

	"github.com/maycon-jesus/mj-cli/utils/terminal"
	"github.com/spf13/cobra"
)

// newPortForwardAutoblocsCmd creates a Cobra command for port-forwarding to the Autoblocs API service.
func newPortForwardAutoblocsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "port-forward-autoblocs-api",
		Short: "Port-forward para o Autoblocs API",
		Run:   runPortForwardAutoblocsCmd,
	}

	return cmd
}

// runPortForwardAutoblocsCmd establishes a port-forwarding session to the Autoblocs API service and reattempts if interrupted.
func runPortForwardAutoblocsCmd(_ *cobra.Command, _ []string) {
	gcloudLogin()

	for {
		_ = terminal.RunCommandRealtime("kubectl port-forward --namespace apps autoblocs-api-infra-api-0 8081:8080", terminal.RunCommandOptions{})
		time.Sleep(3 * time.Second)
	}
}

// gcloudLogin ensures the user is authenticated with Google Cloud by checking the current session and prompting login if necessary.
func gcloudLogin() {
	logged := checkIsLoggedGcloud()
	if logged {
		return
	}

	err := terminal.RunCommandRealtime("gcloud auth login", terminal.RunCommandOptions{})
	cobra.CheckErr(err)
}

// checkIsLoggedGcloud verifies if a user is currently authenticated with Google Cloud CLI by checking the identity token.
func checkIsLoggedGcloud() bool {
	_, err := terminal.RunCommand("gcloud", []string{"auth", "print-identity-token"})

	if err != nil {
		return false
	}
	return true
}
