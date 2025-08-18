package config

import (
	_ "embed"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

//go:embed defaultConfig.toml
var defaultConfig string

type ConfigValueValidator = func(value string) (bool, string)

type ConfigValue struct {
	Name         string
	Description  string
	DefaultValue string
	Validators   []ConfigValueValidator
}

func (c ConfigValue) GetValue() string {
	return viper.GetString(c.Name)
}

type ConfigDefinition = map[string]ConfigValue

func LoadConfigs() {
	home, _ := os.UserHomeDir()

	// Create default config file if it doesn't exist
	createDefaultConfigIfNotExists(home)

	viper.AddConfigPath(".")
	viper.AddConfigPath(home)
	viper.SetConfigName(".mj-cli")
	viper.SetConfigType("toml")
	viper.SetEnvPrefix("MJ")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}

}

// RegisterConfigDefinition registers a map of configuration definitions and applies their default values if not already set.
func RegisterConfigDefinition(cmd ConfigDefinition) {
	for k, v := range cmd {
		if val := viper.Get(k); val == "" || val == nil {
			viper.Set(k, v.DefaultValue)
		}
	}
}

func createDefaultConfigIfNotExists(homeDir string) {
	configPath := filepath.Join(homeDir, ".mj-cli.toml")

	// Check if config file already exists
	if _, err := os.Stat(configPath); err == nil {
		return // File exists, nothing to do
	}

	// Write the default config file
	if err := os.WriteFile(configPath, []byte(defaultConfig), 0644); err != nil {
		// If we can't write the config file, just continue silently
		// The application will work with default values
		return
	}
}

func SaveConfig() error {
	err := viper.WriteConfig()
	if err != nil {
		//If config file not exists try create new
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			err := viper.SafeWriteConfig()
			if err != nil {
				return err
			}
		} else {
			return err
		}
	}
	return nil
}

func getJsonConfigPath(name string) string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".mj-cli", name+".json")
}
