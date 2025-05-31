package post_install

// It contains functions for running a step and validating its configuration.
// The run function executes the step with the given configuration and step details.
// The validateConfig function checks if the step configuration is valid and returns any errors found.
type stepRunner struct {
	run            func(globalConfig PostInstallConfig, step Step)
	validateConfig func(step Step) []error
}

// runnersMap maps step type identifiers to their corresponding runner functions.
// It provides a registry of available post-installation step runners that can be
// executed based on configuration. Supported step types include:
//   - "dnf-update": Updates system packages using DNF package manager
//   - "flatpak-update": Updates Flatpak applications
//   - "dnf-install": Installs packages using DNF package manager
//   - "write-file": Writes content to a specified file
var runnersMap = map[string]stepRunner{
	"dnf-update":     runnerDnfUpdate,
	"flatpak-update": runnerFlatpakUpdate,
	"dnf-install":    runnerDnfInstall,
	"write-file":     runnerWriteFile,
	"custom-command": runnerCustomCommand,
}
