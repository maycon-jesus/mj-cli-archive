package post_install

// It contains functions for running a step and validating its configuration.
// The run function executes the step with the given configuration and step details.
// The validateConfig function checks if the step configuration is valid and returns any errors found.
type stepRunner struct {
	run            func(globalConfig PostInstallConfig, step Step, vars map[string]string)
	validateConfig func(step Step) []error
}

// runnersMap maps step runner names to their corresponding execution functions.
// Each key represents a supported step type that can be executed during post-installation,
// and each value is a stepRunner function that handles the specific operation.
//
// Supported step types:
//   - "dnf-update": Updates system packages using DNF package manager
//   - "flatpak-update": Updates Flatpak applications
//   - "dnf-install": Installs packages using DNF package manager
//   - "write-file": Creates or writes content to a file
//   - "custom-command": Executes arbitrary shell commands
//   - "flatpak-install": Installs Flatpak applications
var runnersMap = map[string]stepRunner{
	"dnf-update":                runnerDnfUpdate,
	"flatpak-update":            runnerFlatpakUpdate,
	"dnf-install":               runnerDnfInstall,
	"write-file":                runnerWriteFile,
	"custom-command":            runnerCustomCommand,
	"flatpak-install":           runnerFlatpakInstall,
	"dnf-install-external-rpms": runnerDnfInstallExternalRpms,
}
