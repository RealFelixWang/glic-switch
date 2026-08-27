// internal/platform/paths.go
package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

func ChromeDataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot get home directory: %w", err)
	}

	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Google", "Chrome"), nil
	case "linux":
		return filepath.Join(home, ".config", "google-chrome"), nil
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			return "", fmt.Errorf("LOCALAPPDATA environment variable not set")
		}
		return filepath.Join(localAppData, "Google", "Chrome", "User Data"), nil
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

func LocalStatePath() (string, error) {
	dir, err := ChromeDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Local State"), nil
}

func ProfilePreferencePaths() ([]string, error) {
	dir, err := ChromeDataDir()
	if err != nil {
		return nil, err
	}

	var paths []string
	defaultPref := filepath.Join(dir, "Default", "Preferences")
	if _, err := os.Stat(defaultPref); err == nil {
		paths = append(paths, defaultPref)
	}

	matches, _ := filepath.Glob(filepath.Join(dir, "Profile *", "Preferences"))
	paths = append(paths, matches...)

	return paths, nil
}
