package post_install

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type runnerWriteFileData struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Sudo    bool   `json:"sudo,omitempty"`
}

var runnerWriteFile = stepRunner{
	validateConfig: func(stepConfig Step) []error {
		errArr := make([]error, 0)

		configRaw := stepConfig.Config
		if configRaw == nil {
			errArr = append(errArr, errors.New("key config not found"))
			return errArr
		}

		config := new(runnerWriteFileData)
		err := json.Unmarshal(configRaw, config)
		if err != nil {
			errArr = append(errArr, err)
			return errArr
		}

		if config.Path == "" {
			errArr = append(errArr, errors.New("path key not found in config or empty"))
		}
		if config.Content == "" {
			errArr = append(errArr, errors.New("content key not found in config or empty"))
		}

		return errArr
	},
	run: func(globalConfig PostInstallConfig, stepConfig Step, vars map[string]string) {
		config := new(runnerWriteFileData)
		configRaw := stepConfig.Config
		json.Unmarshal(configRaw, config)

		content := config.Content
		path := config.Path
		sudo := config.Sudo

		// Atualizando o sistema
		reader, writer := io.Pipe()
		go func() {
			defer writer.Close()
			writer.Write([]byte(content))
		}()
		terminalOptions := createTerminalOptions()
		terminalOptions.Stdin = reader

		cmd := fmt.Sprintf("tee %s", path)

		fmt.Println("Writing file:", path, "with sudo:", sudo)
		if sudo {
			cmd = "sudo " + cmd
		}

		execCommand(cmd, terminalOptions)
	},
}
