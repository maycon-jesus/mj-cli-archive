package utils

import "strings"

func ReplaceVariables(input string, variables map[string]string) string {
	output := input
	for key, value := range variables {
		placeholder := "{{" + key + "}}"
		output = strings.ReplaceAll(output, placeholder, value)
	}
	return output
}
