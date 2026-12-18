package xdg

import (
	"fmt"
	"os"
	"path/filepath"
)

func GoogleTokenPath() (string, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		return "", fmt.Errorf("XDG_DATA_HOME is not set")
	}
	return filepath.Join(data, "cli", "google", "oauth-token.json"), nil
}

func EnsurePrivateDir(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return os.Chmod(path, 0o700)
}
