package post_install

var runnerFlatpakUpdate = stepRunner{
	run: func(config PostInstallConfig, stepConfig Step, vars map[string]string) {
		execCommand("flatpak update -y", createTerminalOptions())
	},
}
