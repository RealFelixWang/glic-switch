package chrome

import (
	"runtime"
	"testing"
)

func TestChromeBinary(t *testing.T) {
	path, err := ChromeBinary()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	switch runtime.GOOS {
	case "darwin":
		if path != "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" {
			t.Errorf("unexpected path: %s", path)
		}
	case "linux":
		if path != "google-chrome" && path != "google-chrome-stable" {
			t.Errorf("unexpected path: %s", path)
		}
	case "windows":
		if path == "" {
			t.Error("expected non-empty path")
		}
	}
}
