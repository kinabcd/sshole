package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Dir returns the directory for sshole server state: the host key,
// authorized_keys and config.json.
//
// override (from the -dir flag) takes precedence when non-empty, followed by
// the SSHOLE_CONFIG_DIR environment variable. Otherwise the current working
// directory is used.
func Dir(override string) string {
	if override != "" {
		return override
	}
	if dir := os.Getenv("SSHOLE_CONFIG_DIR"); dir != "" {
		return dir
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

// ResolveWorkDir turns the workDir setting from config.json into the absolute
// directory that sessions start in:
//
//   - "" means the user's home directory.
//   - "~" or a path starting with "~/" (or "~\" on Windows) is relative to the
//     user's home directory.
//   - Any other relative path is relative to configDir, the directory holding
//     config.json.
//
// The result must be an existing directory.
func ResolveWorkDir(configDir, workDir string) (string, error) {
	var dir string
	switch {
	case workDir == "", workDir == "~", strings.HasPrefix(workDir, "~/"),
		filepath.Separator == '\\' && strings.HasPrefix(workDir, `~\`):
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find home directory: %w", err)
		}
		dir = home
		if len(workDir) > 2 {
			dir = filepath.Join(home, workDir[2:])
		}
	case filepath.IsAbs(workDir):
		dir = workDir
	default:
		dir = filepath.Join(configDir, workDir)
	}

	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a directory", dir)
	}
	return dir, nil
}
