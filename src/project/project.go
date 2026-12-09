package project

import (
	"fmt"
	. "github.com/pixel2175/errs"
	"github.com/pixel2175/merodi/src/utils/path"
	"os"
	"path/filepath"
)

func GetProjectDir(dir string) (string, error) {
	if dir == "" {
		dir = path.Getwd()
	}

	return filepath.Abs(dir)
}

func SetProjectDir(dir string) (string, error) {
	projectPath := TryV(GetProjectDir(dir))

	start := projectPath
	for {
		if IsProjectExists(projectPath) {
			return projectPath, nil
		}

		parent := filepath.Dir(projectPath)
		if parent == projectPath {
			return "", fmt.Errorf("no config.toml in %s or any parent folder (run `merodi init` to create a project): %w", start, os.ErrNotExist)
		}
		projectPath = parent
	}
}

func IsProjectExists(path string) bool {
	configPath := filepath.Join(path, "config.toml")

	_, err := os.Stat(configPath)
	return err == nil
}
