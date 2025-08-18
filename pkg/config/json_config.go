package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type JSONConfig[configDto any] struct {
	Config     *configDto
	configPath string
}

func (j *JSONConfig[configDto]) Load() error {
	data, err := os.ReadFile(j.configPath)
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &j.Config)
	if err != nil {
		return err
	}

	return nil
}

func (j *JSONConfig[configDto]) Save() error {
	jsonData, err := json.MarshalIndent(j.Config, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(j.configPath, []byte(jsonData), 0644)
	if err != nil {
		return err
	}

	return nil
}

func NewJSONConfig[configDto interface{}](configPath string, defaultConfig configDto) (*JSONConfig[configDto], error) {
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		jsonData, err := json.MarshalIndent(defaultConfig, "", "  ")
		if err != nil {
			return nil, err
		}

		// Ensure the directory exists
		fmt.Println("Creating directory for config file:", filepath.Dir(configPath))
		err = os.MkdirAll(filepath.Dir(configPath), 0755)
		if err != nil {
			return nil, err
		}

		// Create and write default config
		err = os.WriteFile(configPath, []byte(jsonData), 0644)
		if err != nil {
			return nil, err
		}
	}
	fmt.Println("Using config file:", configPath)

	return &JSONConfig[configDto]{configPath: configPath}, nil
}
