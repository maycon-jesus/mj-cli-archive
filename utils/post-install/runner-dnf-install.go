package post_install

import (
	"encoding/json"
	"errors"
)

type runnerDnfInstallData struct {
	Packages []string `json:"packages"`
}

var runnerDnfInstall = stepRunner{
	validateConfig: func(step Step) []error {
		errArr := make([]error, 0)

		configRaw := step.Config
		if configRaw == nil {
			errArr = append(errArr, errors.New("key config not found"))
			return errArr
		}

		config := new(runnerDnfInstallData)
		err := json.Unmarshal(configRaw, config)
		if err != nil {
			errArr = append(errArr, err)
			return errArr
		}

		if len(config.Packages) == 0 {
			errArr = append(errArr, errors.New("packages key not found in config or empty"))
		}

		return errArr

	},
	run: func(configGlobal PostInstallConfig, step Step, vars map[string]string) {
		configRaw := step.Config
		config := new(runnerDnfInstallData)
		json.Unmarshal(configRaw, config)

		cmd := "sudo dnf install -y"
		for _, pkg := range config.Packages {
			cmd += " " + pkg
		}
		topts := createTerminalOptions()

		execCommand(cmd, topts)
	},
}
