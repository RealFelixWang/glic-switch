package chrome

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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
		programFiles := os.Getenv("PROGRAMFILES")
		programFilesX86 := os.Getenv("PROGRAMFILES(X86)")
		if programFilesX86 == "" {
			programFilesX86 = os.Getenv("ProgramFiles(x86)")
		}
		localAppData := os.Getenv("LOCALAPPDATA")

		paths := []string{
			filepath.Join(programFiles, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(programFilesX86, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(localAppData, "Google", "Chrome", "Application", "chrome.exe"),
		}
		for _, p := range paths {
			if p != "" {
				if _, err := os.Stat(p); err == nil {
					return p, nil
				}
			}
		}
		return "", fmt.Errorf("chrome binary not found")
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

func IsRunning() bool {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("pgrep", "-x", "Google Chrome").Run() == nil
	case "linux":
		if exec.Command("pgrep", "-x", "google-chrome").Run() == nil {
			return true
		}
		if exec.Command("pgrep", "-x", "chrome").Run() == nil {
			return true
		}
		return exec.Command("pgrep", "-x", "Google Chrome").Run() == nil
	case "windows":
		out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq chrome.exe", "/NH").Output()
		if err != nil {
			return false
		}
		return strings.Contains(strings.ToLower(string(out)), "chrome.exe")
	default:
		return false
	}
}

func Stop() error {
	if !IsRunning() {
		return nil
	}

	switch runtime.GOOS {
	case "darwin":
		_ = exec.Command("osascript", "-e", `quit app "Google Chrome"`).Run()
	case "linux":
		_ = exec.Command("pkill", "-x", "google-chrome").Run()
		_ = exec.Command("pkill", "-x", "chrome").Run()
	case "windows":
		_ = exec.Command("taskkill", "/IM", "chrome.exe").Run()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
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
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("pkill", "-9", "-x", "Google Chrome").Run()
	case "linux":
		_ = exec.Command("pkill", "-9", "-x", "google-chrome").Run()
		_ = exec.Command("pkill", "-9", "-x", "chrome").Run()
		return nil
	case "windows":
		return exec.Command("taskkill", "/F", "/IM", "chrome.exe").Run()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

func Launch(args ...string) error {
	binary, err := ChromeBinary()
	if err != nil {
		return err
	}

	cmd := exec.Command(binary, args...)
	return cmd.Start()
}
