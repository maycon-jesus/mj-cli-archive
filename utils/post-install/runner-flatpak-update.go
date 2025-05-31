package post_install

var runnerFlatpakUpdate = stepRunner{
	run: func(config PostInstallConfig, stepConfig Step) {
		execCommand("flatpak update -y", createTerminalOptions())
	},
}
