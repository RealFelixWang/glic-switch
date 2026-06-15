package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Local State")

	content := `{
		"glic": {"launcher_enabled": true},
		"browser": {"variations_country": "us"},
		"variations_country": "us"
	}`
	os.WriteFile(path, []byte(content), 0644)

	cfg, err := Read(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Glic.LauncherEnabled != true {
		t.Errorf("launcher_enabled: got %v, want true", cfg.Glic.LauncherEnabled)
	}
	if cfg.Browser.VariationsCountry != "us" {
		t.Errorf("variations_country: got %q, want us", cfg.Browser.VariationsCountry)
	}
}

func TestEnableConfig(t *testing.T) {
	cfg := &Config{}

	Enable(cfg)

	if cfg.Glic.LauncherEnabled != true {
		t.Errorf("launcher_enabled: got %v, want true", cfg.Glic.LauncherEnabled)
	}
	if cfg.Browser.VariationsCountry != "us" {
		t.Errorf("variations_country: got %q, want us", cfg.Browser.VariationsCountry)
	}
	if cfg.VariationsCountry != "us" {
		t.Errorf("variations_country: got %q, want us", cfg.VariationsCountry)
	}
}

func TestDisableConfig(t *testing.T) {
	cfg := &Config{
		Glic: &GlicConfig{LauncherEnabled: true},
		Browser: &BrowserConfig{VariationsCountry: "us"},
		VariationsCountry: "us",
	}

	Disable(cfg)

	if cfg.Glic != nil {
		t.Errorf("glic: got %v, want nil", cfg.Glic)
	}
	if cfg.Browser.VariationsCountry != "cn" {
		t.Errorf("variations_country: got %q, want cn", cfg.Browser.VariationsCountry)
	}
}
