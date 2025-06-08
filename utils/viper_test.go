package utils

import (
	"testing"

	"github.com/spf13/viper"
)

func TestViperGetStringVariablesResolved(t *testing.T) {
	// Setup
	viper.Reset()

	tests := []struct {
		name     string
		key      string
		setup    func()
		expected string
	}{
		{
			name: "empty value returns empty string",
			key:  "empty_key",
			setup: func() {
				viper.Set("empty_key", "")
			},
			expected: "",
		},
		{
			name: "no variables in string returns original",
			key:  "no_vars",
			setup: func() {
				viper.Set("no_vars", "hello world")
			},
			expected: "hello world",
		},
		{
			name: "single variable replacement",
			key:  "single_var",
			setup: func() {
				viper.Set("name", "John")
				viper.Set("single_var", "Hello {{name}}")
			},
			expected: "Hello John",
		},
		{
			name: "multiple variable replacement",
			key:  "multiple_vars",
			setup: func() {
				viper.Set("first", "John")
				viper.Set("last", "Doe")
				viper.Set("multiple_vars", "{{first}} {{last}}")
			},
			expected: "John Doe",
		},
		{
			name: "variable with underscores and numbers",
			key:  "complex_var",
			setup: func() {
				viper.Set("var_name_123", "test_value")
				viper.Set("complex_var", "Value: {{var_name_123}}")
			},
			expected: "Value: test_value",
		},
		{
			name: "undefined variable becomes empty",
			key:  "undefined_var",
			setup: func() {
				viper.Set("undefined_var", "Hello {{undefined}}")
			},
			expected: "Hello ",
		},
		{
			name: "mixed defined and undefined variables",
			key:  "mixed_vars",
			setup: func() {
				viper.Set("defined", "world")
				viper.Set("mixed_vars", "Hello {{defined}} and {{undefined}}")
			},
			expected: "Hello world and ",
		},
		{
			name: "non-existent key returns empty string",
			key:  "non_existent",
			setup: func() {
				// No setup - key doesn't exist
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viper.Reset()
			tt.setup()

			result := ViperGetStringVariablesResolved(tt.key)

			if result != tt.expected {
				t.Errorf("ViperGetStringVariablesResolved(%q) = %q, want %q", tt.key, result, tt.expected)
			}
		})
	}
}
