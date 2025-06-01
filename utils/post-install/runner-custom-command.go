package post_install

import (
	"encoding/json"
	"errors"
)

type runnerCustomCommandConfig struct {
	Command string `json:"command"`
}

var runnerCustomCommand = stepRunner{
	validateConfig: func(step Step) []error {
		errArr := make([]error, 0)

		configRaw := step.Config
		if configRaw == nil {
			errArr = append(errArr, errors.New("key config not found"))
			return errArr
		}

		config := new(runnerCustomCommandConfig)
		err := json.Unmarshal(configRaw, config)
		if err != nil {
			errArr = append(errArr, err)
			return errArr
		}

		if config.Command == "" {
			errArr = append(errArr, errors.New("command key not found in config or empty"))
		}

		return errArr
	},
	run: func(globalConfig PostInstallConfig, step Step, vars map[string]string) {
		configRaw := step.Config
		config := new(runnerCustomCommandConfig)
		json.Unmarshal(configRaw, config)

		topts := createTerminalOptions()

		config.Command = replaceTemplateVars(config.Command, globalConfig.Dirs)
		config.Command = replaceTemplateLoopVars(config.Command, vars)

		execCommand(config.Command, topts)
	},
}
