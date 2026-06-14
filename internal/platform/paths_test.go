// internal/platform/paths_test.go
package platform

import (
	"os"
	"runtime"
	"testing"
)

func TestLocalStatePath(t *testing.T) {
	path, err := LocalStatePath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	switch runtime.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		expected := home + "/Library/Application Support/Google/Chrome/Local State"
		if path != expected {
			t.Errorf("got %q, want %q", path, expected)
		}
	case "linux":
		home, _ := os.UserHomeDir()
		expected := home + "/.config/google-chrome/Local State"
		if path != expected {
			t.Errorf("got %q, want %q", path, expected)
		}
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		expected := localAppData + `\Google\Chrome\User Data\Local State`
		if path != expected {
			t.Errorf("got %q, want %q", path, expected)
		}
	}
}
