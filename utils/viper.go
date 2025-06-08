package utils

import (
	"regexp"

	"github.com/spf13/viper"
)

func ViperGetStringVariablesResolved(key string) string {
	value := viper.GetString(key)
	if value == "" {
		return ""
	}

	exp, err := regexp.Compile(`{{([a-zA-Z0-9_]+)}}`)
	if err != nil {
		panic(err)
	}

	variablesReplaced := exp.ReplaceAllStringFunc(value, func(match string) string {
		varName := match[2 : len(match)-2] // Remove {{ and }}
		return viper.GetString(varName)
	})

	return variablesReplaced
}
