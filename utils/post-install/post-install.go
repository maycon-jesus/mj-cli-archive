package post_install

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/maycon-jesus/mj-cli/utils"
)

type InstallDirs struct {
	Tmp  string
	App  string `json:"app"`
	Bin  string `json:"bin"`
	Home string
}

type Step struct {
	Type   string          `json:"type"`
	Config json.RawMessage `json:"config,omitempty"`
}

type Group struct {
	Name          string              `json:"name"`
	Steps         []Step              `json:"steps"`
	LoopVariables []map[string]string `json:"loopVariables,omitempty"`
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

	homePath, err := utils.ReplaceHomePath("~")
	if err != nil {
		panic(err)
	}
	config.Dirs.Home = homePath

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

// RunPostInstall executes all configured post-install groups and steps.
// Returns an error slice containing any failures that occurred during execution.
func RunPostInstall(postInstallConfig PostInstallConfig) []error {
	var errors []error

	for groupIndex, group := range postInstallConfig.Groups {
		groupErrors := runGroup(group, postInstallConfig, groupIndex)
		if len(groupErrors) > 0 {
			errors = append(errors, groupErrors...)
			return errors
		}
	}

	return errors
}

// runGroup executes a single group, handling loop variables if present.
func runGroup(group Group, config PostInstallConfig, groupIndex int) []error {
	var errors []error

	if len(group.LoopVariables) == 0 {
		// Executa uma vez sem variáveis de loop
		printGroupName(group.Name)
		stepErrors := runSteps(group.Steps, config, nil)
		errors = append(errors, stepErrors...)
	} else {
		// Executa para cada conjunto de variáveis de loop
		for loopIndex, loopVars := range group.LoopVariables {
			groupNameWithLoop := fmt.Sprintf("%s (Loop %d/%d)", group.Name, loopIndex+1, len(group.LoopVariables))
			printGroupName(groupNameWithLoop)

			stepErrors := runSteps(group.Steps, config, loopVars)
			errors = append(errors, stepErrors...)
		}
	}

	return errors
}

// runSteps executes all steps in a group with optional loop variables.
func runSteps(steps []Step, config PostInstallConfig, loopVars map[string]string) []error {
	var errors []error

	for stepIndex, step := range steps {
		stepError := runStep(step, config, loopVars, stepIndex)
		if stepError != nil {
			errors = append(errors, stepError)
			// Continue executando outros steps mesmo se um falhar
		}
	}

	return errors
}

// runStep executes a single step with error handling.
func runStep(step Step, config PostInstallConfig, loopVars map[string]string, stepIndex int) error {
	runner, ok := runnersMap[step.Type]
	if !ok {
		err := fmt.Errorf("step %d: runner type '%s' not found", stepIndex+1, step.Type)
		fmt.Printf("ERROR: %v\n", err)
		return err
	}

	// Execute o runner (assumindo que runners podem retornar erros no futuro)
	runner.run(config, step, loopVars)

	return nil
}

// replaceTemplateVars substitutes template variables in the command string.
func replaceTemplateVars(command string, dirs InstallDirs) string {
	replacements := map[string]string{
		"{{TMP_DIR}}":  dirs.Tmp,
		"{{APP_DIR}}":  dirs.App,
		"{{BIN_DIR}}":  dirs.Bin,
		"{{HOME_DIR}}": dirs.Home,
	}

	result := command
	for placeholder, value := range replacements {
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}

func replaceTemplateLoopVars(command string, replacements map[string]string) string {
	result := command
	for placeholder, value := range replacements {
		str := fmt.Sprintf("{{%s}}", placeholder)
		result = strings.ReplaceAll(result, str, value)
	}
	return result
}
