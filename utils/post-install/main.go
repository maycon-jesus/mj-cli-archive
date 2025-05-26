package post_install

import (
	"encoding/json"
	"fmt"
	"github.com/maycon-jesus/mj-cli/utils"
	"os"
)

type InstallDirs struct {
	Tmp string
	App string `json:"app"`
	Bin string `json:"bin"`
}

type PostInstallConfig struct {
	Dirs  InstallDirs         `json:"dirs"`
	Steps []map[string]string `json:"steps"`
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
	fmt.Println(postInstallConfig)
	return postInstallConfig
}

func RunPostInstall(postInstallConfig PostInstallConfig) {
	for _, step := range postInstallConfig.Steps {
		stepType, ok := step["type"]
		if !ok {
			fmt.Println("step type not found")
			return
		}
		runner, ok := runnersMap[stepType]
		if !ok {
			fmt.Println("step type runner not found")
			return
		}
		runner.run(postInstallConfig, step)
	}
}
