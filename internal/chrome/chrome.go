package chrome

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func ChromeBinary() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", nil
	case "linux":
		for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium-browser", "chromium"} {
			if _, err := exec.LookPath(name); err == nil {
				return name, nil
			}
		}
		return "", fmt.Errorf("chrome binary not found")
	case "windows":
		paths := []string{
			filepath.Join(os.Getenv("PROGRAMFILES"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("PROGRAMFILES(X86)"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "Application", "chrome.exe"),
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				return p, nil
			}
		}
		return "", fmt.Errorf("chrome binary not found")
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

func IsRunning() bool {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin", "linux":
		cmd = exec.Command("pgrep", "-x", "Google Chrome")
	case "windows":
		cmd = exec.Command("tasklist", "/FI", "IMAGENAME eq chrome.exe")
	default:
		return false
	}
	return cmd.Run() == nil
}

func Stop() error {
	if !IsRunning() {
		return nil
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("osascript", "-e", `quit app "Google Chrome"`)
	case "linux":
		cmd = exec.Command("pkill", "-x", "google-chrome")
	case "windows":
		cmd = exec.Command("taskkill", "/IM", "chrome.exe")
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	if err := cmd.Run(); err != nil {
		return err
	}

	for i := 0; i < 10; i++ {
		if !IsRunning() {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return ForceStop()
}

func ForceStop() error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pkill", "-9", "-x", "Google Chrome")
	case "linux":
		cmd = exec.Command("pkill", "-9", "-x", "google-chrome")
	case "windows":
		cmd = exec.Command("taskkill", "/F", "/IM", "chrome.exe")
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
	return cmd.Run()
}

func Launch(args ...string) error {
	binary, err := ChromeBinary()
	if err != nil {
		return err
	}

	cmd := exec.Command(binary, args...)
	return cmd.Start()
}
