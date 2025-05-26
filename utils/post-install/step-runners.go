package post_install

type stepRunner struct {
	run func(config PostInstallConfig, stepConfig map[string]string)
}

var runnerDnfUpdate = stepRunner{
	run: func(config PostInstallConfig, stepConfig map[string]string) {
		execCommandsGroup("dnf-update", []string{
			"sudo dnf update -y",
		})
	},
}

var runnerFlatpakUpdate = stepRunner{
	run: func(config PostInstallConfig, stepConfig map[string]string) {
		execCommandsGroup("flatpak-update", []string{
			"flatpak update -y",
		})
	},
}

var runnersMap = map[string]stepRunner{
	"dnf-update":     runnerDnfUpdate,
	"flatpak-update": runnerFlatpakUpdate,
}
