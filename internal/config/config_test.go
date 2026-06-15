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
	if cfg.VariationsSafeSeedPermanentConsistency != "us" {
		t.Errorf("safe_seed_permanent: got %q, want us", cfg.VariationsSafeSeedPermanentConsistency)
	}
	if cfg.VariationsSafeSeedSessionConsistency != "us" {
		t.Errorf("safe_seed_session: got %q, want us", cfg.VariationsSafeSeedSessionConsistency)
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
	if cfg.VariationsSafeSeedPermanentConsistency != "cn" {
		t.Errorf("safe_seed_permanent: got %q, want cn", cfg.VariationsSafeSeedPermanentConsistency)
	}
	if cfg.VariationsSafeSeedSessionConsistency != "cn" {
		t.Errorf("safe_seed_session: got %q, want cn", cfg.VariationsSafeSeedSessionConsistency)
	}
}

func TestWriteConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Local State")

	cfg := &Config{
		Glic: &GlicConfig{
			LauncherEnabled:            true,
			MultiInstanceEnabledByTier: true,
		},
		Browser:                               &BrowserConfig{VariationsCountry: "us"},
		VariationsCountry:                      "us",
		VariationsSafeSeedPermanentConsistency: "us",
		VariationsSafeSeedSessionConsistency:   "us",
	}

	if err := Write(path, cfg); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	// Read it back
	cfg2, err := Read(path)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	// Verify
	if cfg2.Glic.LauncherEnabled != cfg.Glic.LauncherEnabled {
		t.Errorf("launcher_enabled mismatch")
	}
	if cfg2.Browser.VariationsCountry != cfg.Browser.VariationsCountry {
		t.Errorf("variations_country mismatch")
	}
}
