package utils

import (
	"os"
	"regexp"

	"github.com/spf13/viper"
)

type ConfigValueValidator = func(value string) (bool, string)

type ConfigValue struct {
	Description  string
	DefaultValue string
	Validators   []ConfigValueValidator
}

var AllConfigs = map[string]ConfigValue{
	"OBSIDIAN_VAULT_DIR": {
		Description: "Directory default of obsidian vault",
	},
	"OBSIDIAN_TEMPLATES_DIR": {
		Description:  "Directory where Obsidian templates are stored",
		DefaultValue: "99 - Meta/00 - Templates",
	},
	"OBSIDIAN_BULLET_JOURNAL_DIR": {
		Description:  "Directory default of bullet journal on obsidian vault",
		DefaultValue: "03 - Journal",
	},
	"OBSIDIAN_BULLET_JOURNAL_DAILY_DIR": {
		Description:  "Subdirectory for daily bullet journal entries",
		DefaultValue: "03 - Diários",
	},
	"OBSIDIAN_BULLET_JOURNAL_DAILY_TEMPLATE_PATH": {
		Description: "Path to the daily template file. If not provided, the default template will be used.",
	},
	"OBSIDIAN_BULLET_JOURNAL_WEEKLY_DIR": {
		Description:  "Subdirectory for weekly bullet journal entries",
		DefaultValue: "02 - Semanas",
	},
	"OBSIDIAN_BULLET_JOURNAL_WEEKLY_TEMPLATE_PATH": {
		Description: "Path to the weekly template file. If not provided, the default template will be used.",
	},
	"OBSIDIAN_BULLET_JOURNAL_MONTHLY_DIR": {
		Description:  "Subdirectory for monthly bullet journal entries",
		DefaultValue: "01 - Meses",
	},
	"OBSIDIAN_BULLET_JOURNAL_MONTHLY_TEMPLATE_PATH": {
		Description: "Path to the monthly template file. If not provided, the default template will be used.",
	},
}

func LoadViper() {
	home, _ := os.UserHomeDir()
	viper.AddConfigPath(home)
	viper.SetConfigName(".mj-cli")
	viper.SetConfigType("json")
	viper.SetEnvPrefix("MJ")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		//panic(err)
	}

	for k, v := range AllConfigs {
		if val := viper.Get(k); val == "" || val == nil {
			viper.Set(k, v.DefaultValue)
		}
	}

}

func validatorRegex(regex string) ConfigValueValidator {
	return func(value string) (bool, string) {
		match, _ := regexp.Match(regex, []byte(value))
		if match {
			return match, ""
		}
		return match, "Valor não bate com o Regexp"
	}
}
