package post_install

var runnerDnfUpdate = stepRunner{
	run: func(config PostInstallConfig, stepConfig Step) {
		execCommand("sudo dnf update -y", createTerminalOptions())
	},
}
