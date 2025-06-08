package post_install

var runnerDnfUpdate = stepRunner{
	run: func(config PostInstallConfig, stepConfig Step, vars map[string]string) {
		execCommand("sudo dnf update -y", createTerminalOptions())
	},
}
