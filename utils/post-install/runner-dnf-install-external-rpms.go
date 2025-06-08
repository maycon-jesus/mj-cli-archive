package post_install

import (
	"encoding/json"
	"errors"
	"fmt"
)

type runnerDnfInstallExternalRpmsConfig struct {
	Urls []string `json:"urls"`
}

var runnerDnfInstallExternalRpms = stepRunner{
	validateConfig: func(step Step) []error {
		errArr := make([]error, 0)

		configRaw := step.Config
		if configRaw == nil {
			errArr = append(errArr, errors.New("key config not found"))
			return errArr
		}

		config := new(runnerDnfInstallExternalRpmsConfig)
		err := json.Unmarshal(configRaw, config)
		if err != nil {
			errArr = append(errArr, err)
			return errArr
		}

		if len(config.Urls) == 0 {
			errArr = append(errArr, errors.New("urls key not found in config or empty"))
		}

		return errArr
	},
	run: func(globalConfig PostInstallConfig, step Step, vars map[string]string) {
		configRaw := step.Config
		config := new(runnerDnfInstallExternalRpmsConfig)
		json.Unmarshal(configRaw, config)

		topts := createTerminalOptions()

		for _, url := range config.Urls {
			fmt.Println("=> Instalando pacote RPM de URL:", url)
			downloadCmd := replaceTemplateVars(fmt.Sprintf("wget %s -O {{TMP_DIR}}/package.rpm", url), globalConfig.Dirs)
			execCommand(downloadCmd, topts)
			installCmd := replaceTemplateVars("sudo dnf install -y {{TMP_DIR}}/package.rpm", globalConfig.Dirs)
			execCommand(installCmd, topts)
			removeCmd := replaceTemplateVars("rm -f {{TMP_DIR}}/package.rpm", globalConfig.Dirs)
			execCommand(removeCmd, topts)
			fmt.Println("=> Pacote RPM instalado com sucesso de URL:", url)
		}
	},
}
