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
	return viper.GetString(c.Description)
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

	allConfigs := ConfigDefinition{
		"OBSIDIAN.VAULT_DIR": {
			Description: "Directory default of obsidian vault",
		},
		"OBSIDIAN.TEMPLATES_DIR": {
			Description:  "Directory where Obsidian templates are stored",
			DefaultValue: "99 - Meta/00 - Templates",
		},
		"OBSIDIAN.BULLET_JOURNAL.DIR": {
			Description:  "Directory default of bullet journal on obsidian vault",
			DefaultValue: "03 - Journal",
		},
		"OBSIDIAN.BULLET_JOURNAL.DAILY_DIR": {
			Description:  "Subdirectory for daily bullet journal entries",
			DefaultValue: "03 - Diários",
		},
		"OBSIDIAN.BULLET_JOURNAL.DAILY_TEMPLATE_PATH": {
			Description: "Path to the daily template file. If not provided, the default template will be used.",
		},
		"OBSIDIAN.BULLET_JOURNAL.WEEKLY_DIR": {
			Description:  "Subdirectory for weekly bullet journal entries",
			DefaultValue: "02 - Semanas",
		},
		"OBSIDIAN.BULLET_JOURNAL.WEEKLY_TEMPLATE_PATH": {
			Description: "Path to the weekly template file. If not provided, the default template will be used.",
		},
		"OBSIDIAN.BULLET_JOURNAL.MONTHLY_DIR": {
			Description:  "Subdirectory for monthly bullet journal entries",
			DefaultValue: "01 - Meses",
		},
		"OBSIDIAN.BULLET_JOURNAL.MONTHLY_TEMPLATE_PATH": {
			Description: "Path to the monthly template file. If not provided, the default template will be used.",
		},
	}

	RegisterConfigDefinition(allConfigs)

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
