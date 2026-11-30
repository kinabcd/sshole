package config

import (
	"os"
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
