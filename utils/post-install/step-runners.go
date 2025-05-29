package post_install

import (
	"errors"
	"fmt"
	"io"
	"os"
)

type stepRunner struct {
	run            func(config PostInstallConfig, stepConfig map[string]string)
	validateConfig func(stepConfig map[string]string) []error
}

var runnerDnfUpdate = stepRunner{
	run: func(config PostInstallConfig, stepConfig map[string]string) {
		execCommand("sudo dnf update -y")
	},
}

var runnerFlatpakUpdate = stepRunner{
	run: func(config PostInstallConfig, stepConfig map[string]string) {
		execCommand("flatpak update -y")
	},
}

var runnerWriteFile = stepRunner{
	validateConfig: func(stepConfig map[string]string) []error {
		errArr := make([]error, 0)
		_, ok := stepConfig["path"]
		if !ok {
			errArr = append(errArr, errors.New("key path not found"))
		}
		_, ok = stepConfig["content"]
		if !ok {
			errArr = append(errArr, errors.New("key content not found"))
		}
		return errArr
	},
	run: func(config PostInstallConfig, stepConfig map[string]string) {
		content, _ := stepConfig["content"]
		path, _ := stepConfig["path"]
		sudo, _ := stepConfig["sudo"]
		// Atualizando o sistema
		reader, writer := io.Pipe()
		go func() {
			defer writer.Close()
			writer.Write([]byte(content))
		}()
		terminalOptions.Stdin = reader

		cmd := fmt.Sprintf("tee %s", path)

		if sudo == "true" {
			cmd = "sudo " + cmd
		}

		execCommand(cmd)
		terminalOptions.Stdin = os.Stdin
	},
}

var runnersMap = map[string]stepRunner{
	"dnf-update":     runnerDnfUpdate,
	"flatpak-update": runnerFlatpakUpdate,
}
