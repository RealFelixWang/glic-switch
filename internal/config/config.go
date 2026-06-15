package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Glic                                   *GlicConfig    `json:"glic,omitempty"`
	Browser                                *BrowserConfig `json:"browser"`
	VariationsCountry                      string         `json:"variations_country"`
	VariationsSafeSeedPermanentConsistency string         `json:"variations_safe_seed_permanent_consistency_country"`
	VariationsSafeSeedSessionConsistency   string         `json:"variations_safe_seed_session_consistency_country"`
}

type GlicConfig struct {
	LauncherEnabled            bool `json:"launcher_enabled"`
	MultiInstanceEnabledByTier bool `json:"multi_instance_enabled_by_tier"`
}

type BrowserConfig struct {
	VariationsCountry string `json:"variations_country"`
}

func Read(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func Write(path string, cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func Enable(cfg *Config) {
	cfg.Glic = &GlicConfig{
		LauncherEnabled:            true,
		MultiInstanceEnabledByTier: true,
	}
	cfg.Browser = &BrowserConfig{VariationsCountry: "us"}
	cfg.VariationsCountry = "us"
	cfg.VariationsSafeSeedPermanentConsistency = "us"
	cfg.VariationsSafeSeedSessionConsistency = "us"
}

func Disable(cfg *Config) {
	cfg.Glic = nil
	cfg.Browser = &BrowserConfig{VariationsCountry: "cn"}
	cfg.VariationsCountry = "cn"
	cfg.VariationsSafeSeedPermanentConsistency = "cn"
	cfg.VariationsSafeSeedSessionConsistency = "cn"
}
