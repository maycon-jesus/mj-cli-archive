package post_install

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/maycon-jesus/mj-cli/utils"
)

type InstallDirs struct {
	Tmp string
	App string `json:"app"`
	Bin string `json:"bin"`
}

type Step struct {
	Type   string          `json:"type"`
	Config json.RawMessage `json:"config,omitempty"`
}

type Group struct {
	Name  string `json:"name"`
	Steps []Step `json:"steps"`
}

type PostInstallConfig struct {
	Dirs   InstallDirs `json:"dirs"`
	Groups []Group     `json:"groups"`
}

func setPostInstallConfigDefaultValues(config *PostInstallConfig) {
	tmpDir, err := os.MkdirTemp(os.TempDir(), "mj-cli-")
	if err != nil {
		panic(err)
	}
	config.Dirs.Tmp = tmpDir

	appPath, err := utils.ReplaceHomePath(config.Dirs.App)
	if err != nil {
		panic(err)
	}
	config.Dirs.App = appPath

	binPath, err := utils.ReplaceHomePath(config.Dirs.Bin)
	if err != nil {
		panic(err)
	}
	config.Dirs.Bin = binPath
}

func ReadPostInstallConfig(configData []byte) PostInstallConfig {
	var postInstallConfig PostInstallConfig
	err := json.Unmarshal(configData, &postInstallConfig)
	if err != nil {
		panic(err)
	}
	setPostInstallConfigDefaultValues(&postInstallConfig)
	return postInstallConfig
}

func ValidatePostInstallConfig(config PostInstallConfig) []error {
	errorArr := make([]error, 0)
	for _, group := range config.Groups {
		for _, step := range group.Steps {
			runner, ok := runnersMap[step.Type]
			if !ok {
				errorArr = append(errorArr, errors.New("step type runner not found"))
				continue
			}
			if runner.validateConfig != nil {
				err := runner.validateConfig(step)
				if err != nil {
					errorArr = append(errorArr, err...)
				}
			}
		}

	}

	return errorArr
}

func RunPostInstall(postInstallConfig PostInstallConfig) {
	for _, group := range postInstallConfig.Groups {
		fmt.Println("====[" + group.Name + "]====")
		for _, step := range group.Steps {
			runner, ok := runnersMap[step.Type]
			if !ok {
				fmt.Println("step type runner not found")
				return
			}
			runner.run(postInstallConfig, step)
		}
	}
}
