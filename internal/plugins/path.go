package plugins

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"asimovbot/internal/config"
)

func resolveCommand(dir, command string, cfg config.Config) (string, error) {
	if command == "" {
		return "", fmt.Errorf("command vazio")
	}
	if !filepath.IsAbs(command) {
		command = filepath.Join(dir, command)
	}
	if runtime.GOOS == "windows" && filepath.Ext(command) == "" {
		command += cfg.Plugin.WindowsExtension
	}
	absolute, err := filepath.Abs(command)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(absolute); err != nil {
		return "", err
	}
	return absolute, nil
}
