package utils

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func NormalizePath(globalPath string, path string) (string, error) {
	if !filepath.IsAbs(globalPath) {
		return "", errors.New("globalPath must be abslute path")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(globalPath, path)
	}
	path = filepath.Clean(path)

	return path, nil
}

func ReplaceHomePath(path string) (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return strings.Replace(path, "~", homeDir, 1), nil
}
