// Package post_install defines step runners that are executed after
// the main CLI action. Each runner validates its configuration and
// executes commands in sequence.
package post_install

import (
	"encoding/json"
	"errors"
)

// runnerFlatpakInstallData holds the JSON configuration for the flatpak
// install step. It expects a "packages" key whose value is a list of
// [remote, application] pairs.
type runnerFlatpakInstallData struct {
	// Packages is a slice of tuples: [0]=remote/source, [1]=package name.
	Packages [][2]string `json:"packages"`
}

// runnerFlatpakInstall is a stepRunner that installs a list of Flatpak
// applications. It will:
//  1. Validate that `step.Config` is present and decodable.
//  2. Ensure at least one package is specified.
//  3. For each package, build and execute:
//     flatpak install -y <remote> <application>
var runnerFlatpakInstall = stepRunner{
	// validateConfig checks that the step.Config contains a non-empty
	// "packages" array in the expected format.
	validateConfig: func(step Step) []error {
		var errs []error

		if step.Config == nil {
			errs = append(errs, errors.New("key config not found"))
			return errs
		}

		cfg := new(runnerFlatpakInstallData)
		if err := json.Unmarshal(step.Config, cfg); err != nil {
			errs = append(errs, err)
			return errs
		}

		if len(cfg.Packages) == 0 {
			errs = append(errs, errors.New("packages key not found in config or empty"))
		}
		return errs
	},

	// run executes `flatpak install -y` for each entry in the packages list.
	run: func(globalCfg PostInstallConfig, step Step, vars map[string]string) {
		cfg := new(runnerFlatpakInstallData)
		_ = json.Unmarshal(step.Config, cfg) // already validated above

		opts := createTerminalOptions()
		for _, pkg := range cfg.Packages {
			cmd := "flatpak install -y " + pkg[0] + " " + pkg[1]
			execCommand(cmd, opts)
		}
	},
}
