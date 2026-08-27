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
		"variations_permanent_overridden_country": "us",
		"variations_safe_seed_permanent_consistency_country": "us",
		"variations_safe_seed_session_consistency_country": "us",
		"variations_country": "us",
		"some_chrome_field": "preserved"
	}`
	os.WriteFile(path, []byte(content), 0644)

	cfg, err := Read(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Glic == nil || !cfg.Glic.LauncherEnabled {
		t.Errorf("launcher_enabled: got %v, want true", cfg.Glic)
	}
	if cfg.Browser == nil || cfg.Browser.VariationsCountry != "us" {
		t.Errorf("browser.variations_country: got %q, want us", cfg.Browser.VariationsCountry)
	}
	if cfg.VariationsPermanentOverriddenCountry != "us" {
		t.Errorf("variations_permanent_overridden_country: got %q, want us", cfg.VariationsPermanentOverriddenCountry)
	}
	if cfg.VariationsSafeSeedPermanentConsistency != "us" {
		t.Errorf("safe_seed_permanent: got %q, want us", cfg.VariationsSafeSeedPermanentConsistency)
	}
	if cfg.VariationsSafeSeedSessionConsistency != "us" {
		t.Errorf("safe_seed_session: got %q, want us", cfg.VariationsSafeSeedSessionConsistency)
	}
	if cfg.VariationsCountry != "us" {
		t.Errorf("variations_country: got %q, want us", cfg.VariationsCountry)
	}
}

func TestEnableConfig(t *testing.T) {
	cfg := &Config{}
	Enable(cfg)

	if cfg.Glic == nil || !cfg.Glic.LauncherEnabled {
		t.Errorf("launcher_enabled: got %v, want true", cfg.Glic)
	}
	if cfg.Glic == nil || !cfg.Glic.MultiInstanceEnabledByTier {
		t.Errorf("multi_instance_enabled_by_tier: got %v, want true", cfg.Glic)
	}
	if cfg.Browser == nil || cfg.Browser.VariationsCountry != "us" {
		t.Errorf("browser.variations_country: got %q, want us", cfg.Browser.VariationsCountry)
	}
	if cfg.VariationsPermanentOverriddenCountry != "us" {
		t.Errorf("variations_permanent_overridden_country: got %q, want us", cfg.VariationsPermanentOverriddenCountry)
	}
	if cfg.VariationsSafeSeedPermanentConsistency != "us" {
		t.Errorf("safe_seed_permanent: got %q, want us", cfg.VariationsSafeSeedPermanentConsistency)
	}
	if cfg.VariationsSafeSeedSessionConsistency != "us" {
		t.Errorf("safe_seed_session: got %q, want us", cfg.VariationsSafeSeedSessionConsistency)
	}
	if cfg.VariationsCountry != "us" {
		t.Errorf("variations_country: got %q, want us", cfg.VariationsCountry)
	}
}

func TestDisableConfig(t *testing.T) {
	cfg := &Config{}
	Enable(cfg)
	Disable(cfg)

	if cfg.Glic != nil {
		t.Errorf("glic: got %v, want nil", cfg.Glic)
	}
	if cfg.Browser == nil || cfg.Browser.VariationsCountry != "cn" {
		t.Errorf("browser.variations_country: got %q, want cn", cfg.Browser.VariationsCountry)
	}
	if cfg.VariationsPermanentOverriddenCountry != "cn" {
		t.Errorf("variations_permanent_overridden_country: got %q, want cn", cfg.VariationsPermanentOverriddenCountry)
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

	cfg := &Config{}
	Enable(cfg)

	if err := Write(path, cfg); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	cfg2, err := Read(path)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	if cfg2.Glic == nil || cfg2.Glic.LauncherEnabled != cfg.Glic.LauncherEnabled {
		t.Errorf("launcher_enabled mismatch")
	}
	if cfg2.Glic == nil || cfg2.Glic.MultiInstanceEnabledByTier != cfg.Glic.MultiInstanceEnabledByTier {
		t.Errorf("multi_instance_enabled_by_tier mismatch")
	}
	if cfg2.Browser == nil || cfg2.Browser.VariationsCountry != cfg.Browser.VariationsCountry {
		t.Errorf("browser.variations_country mismatch")
	}
	if cfg2.VariationsPermanentOverriddenCountry != cfg.VariationsPermanentOverriddenCountry {
		t.Errorf("variations_permanent_overridden_country mismatch")
	}
	if cfg2.VariationsSafeSeedPermanentConsistency != cfg.VariationsSafeSeedPermanentConsistency {
		t.Errorf("safe_seed_permanent mismatch")
	}
	if cfg2.VariationsSafeSeedSessionConsistency != cfg.VariationsSafeSeedSessionConsistency {
		t.Errorf("safe_seed_session mismatch")
	}
}

// TestUnknownFieldsPreserved 验证写回时 Chrome 自有字段不会丢失。
func TestUnknownFieldsPreserved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Local State")

	original := `{
		"glic": {"launcher_enabled": false},
		"browser": {"variations_country": "cn"},
		"variations_permanent_overridden_country": "cn",
		"variations_safe_seed_permanent_consistency_country": "cn",
		"variations_safe_seed_session_consistency_country": "cn",
		"variations_country": "cn",
		"profile": {"info_cache": {"Default": {"is_glic_eligible": false, "name": "Person 1"}}},
		"chrome_owned_field": "do not touch",
		"bookmark_bar": {"children": []}
	}`
	os.WriteFile(path, []byte(original), 0644)

	cfg, err := Read(path)
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}

	Enable(cfg)

	if err := Write(path, cfg); err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	cfg2, err := Read(path)
	if err != nil {
		t.Fatalf("Read after Enable failed: %v", err)
	}

	raw := cfg2.raw

	if v, ok := raw["chrome_owned_field"]; !ok || string(v) != `"do not touch"` {
		t.Errorf("chrome_owned_field lost or changed: got %s", v)
	}
	if _, ok := raw["bookmark_bar"]; !ok {
		t.Errorf("bookmark_bar lost after write")
	}
	if cfg2.Glic == nil || !cfg2.Glic.LauncherEnabled {
		t.Errorf("launcher_enabled should be true")
	}
	if cfg2.Glic == nil || !cfg2.Glic.MultiInstanceEnabledByTier {
		t.Errorf("multi_instance_enabled_by_tier should be true")
	}
	if cfg2.VariationsPermanentOverriddenCountry != "us" {
		t.Errorf("variations_permanent_overridden_country: got %q, want us", cfg2.VariationsPermanentOverriddenCountry)
	}
	if cfg2.VariationsSafeSeedSessionConsistency != "us" {
		t.Errorf("safe_seed_session: got %q, want us", cfg2.VariationsSafeSeedSessionConsistency)
	}
	if cfg2.VariationsCountry != "us" {
		t.Errorf("variations_country: got %q, want us", cfg2.VariationsCountry)
	}
}

// TestPatchProfilePreferences 验证 Profile Preferences 文件修补。
func TestPatchProfilePreferences(t *testing.T) {
	dir := t.TempDir()
	prefPath := filepath.Join(dir, "Preferences")
	original := `{
		"glic": {
			"previously_not_allowed": true
		}
	}`
	os.WriteFile(prefPath, []byte(original), 0644)

	if err := PatchProfilePreferences([]string{prefPath}, true); err != nil {
		t.Fatalf("PatchProfilePreferences failed: %v", err)
	}

	if !CheckProfileMultiInstance([]string{prefPath}) {
		t.Errorf("expected CheckProfileMultiInstance to be true")
	}

	// 禁用
	if err := PatchProfilePreferences([]string{prefPath}, false); err != nil {
		t.Fatalf("PatchProfilePreferences disable failed: %v", err)
	}
	if CheckProfileMultiInstance([]string{prefPath}) {
		t.Errorf("expected CheckProfileMultiInstance to be false after disable")
	}
}
