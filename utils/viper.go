package utils

import (
	"regexp"

	"github.com/spf13/viper"
)

var variableRegex = regexp.MustCompile(`{{([a-zA-Z0-9_.]+)}}`)

func ViperGetStringVariablesResolved(key string) string {
	value := viper.GetString(key)
	if value == "" {
		return ""
	}

	exp := variableRegex

	// Track visited values to detect loops
	visited := make(map[string]bool)
	visited[value] = true

	// Keep replacing until no more variables are found
	for {
		newValue := exp.ReplaceAllStringFunc(value, func(match string) string {
			varName := match[2 : len(match)-2] // Remove {{ and }}
			if str := viper.GetString(varName); str != "" {
				return str
			}
			return match // If variable not found, return the original match
		})

		// If no replacements were made, we're done
		if newValue == value {
			break
		}

		// Check for infinite loop
		if visited[newValue] {
			panic("Circular reference detected in variable replacement: " + key)
		}

		visited[newValue] = true
		value = newValue
	}

	return value
}
