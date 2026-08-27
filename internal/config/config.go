package config

import (
	"encoding/json"
	"os"
)

// GlicConfig 包含 glic 子对象的字段。
type GlicConfig struct {
	LauncherEnabled            bool `json:"launcher_enabled"`
	MultiInstanceEnabledByTier bool `json:"multi_instance_enabled_by_tier"`
}

// BrowserConfig 包含 browser 子对象中的地区字段。
type BrowserConfig struct {
	VariationsCountry string `json:"variations_country"`
}

// Config 包装 Chrome Local State 的完整 JSON，通过 raw 保留所有
// Chrome 自有字段，避免写回时丢失数据。
type Config struct {
	Glic    *GlicConfig
	Browser *BrowserConfig

	// variations_permanent_overridden_country 是 Chromium 官方提供的
	// 永久地区覆盖项（见 variations_service.cc），设置后不会被 variations 服务器 seed 重置。
	VariationsPermanentOverriddenCountry string
	// 可持久化的 variations 安全种子地区字段
	VariationsSafeSeedPermanentConsistency string
	// variations 会话一致性国家
	VariationsSafeSeedSessionConsistency string
	// 顶层 variations_country
	VariationsCountry string

	// raw 保存文件中所有原始字段，MarshalJSON 时以此为基础覆盖。
	raw map[string]json.RawMessage
}

// UnmarshalJSON 从 Local State 解析，保留全部未知字段。
func (c *Config) UnmarshalJSON(data []byte) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	c.raw = m

	if v, ok := m["glic"]; ok {
		c.Glic = &GlicConfig{}
		if err := json.Unmarshal(v, c.Glic); err != nil {
			return err
		}
	}
	if v, ok := m["browser"]; ok {
		c.Browser = &BrowserConfig{}
		if err := json.Unmarshal(v, c.Browser); err != nil {
			return err
		}
	}
	if v, ok := m["variations_permanent_overridden_country"]; ok {
		_ = json.Unmarshal(v, &c.VariationsPermanentOverriddenCountry)
	}
	if v, ok := m["variations_safe_seed_permanent_consistency_country"]; ok {
		_ = json.Unmarshal(v, &c.VariationsSafeSeedPermanentConsistency)
	}
	if v, ok := m["variations_safe_seed_session_consistency_country"]; ok {
		_ = json.Unmarshal(v, &c.VariationsSafeSeedSessionConsistency)
	}
	if v, ok := m["variations_country"]; ok {
		_ = json.Unmarshal(v, &c.VariationsCountry)
	}
	return nil
}

// MarshalJSON 以 raw 为基础保留所有 Chrome 字段，
// 再覆盖我们管理的字段，返回紧凑 JSON（Write 负责缩进）。
func (c *Config) MarshalJSON() ([]byte, error) {
	m := make(map[string]json.RawMessage, len(c.raw))
	for k, v := range c.raw {
		m[k] = v
	}

	if c.Glic != nil {
		b, err := json.Marshal(c.Glic)
		if err != nil {
			return nil, err
		}
		m["glic"] = b
	} else {
		delete(m, "glic")
	}

	if c.Browser != nil {
		b, err := json.Marshal(c.Browser)
		if err != nil {
			return nil, err
		}
		m["browser"] = b
	}

	if err := marshalStringField(m, "variations_permanent_overridden_country", c.VariationsPermanentOverriddenCountry); err != nil {
		return nil, err
	}
	if err := marshalStringField(m, "variations_safe_seed_permanent_consistency_country", c.VariationsSafeSeedPermanentConsistency); err != nil {
		return nil, err
	}
	if err := marshalStringField(m, "variations_safe_seed_session_consistency_country", c.VariationsSafeSeedSessionConsistency); err != nil {
		return nil, err
	}
	if err := marshalStringField(m, "variations_country", c.VariationsCountry); err != nil {
		return nil, err
	}

	return json.Marshal(m)
}

func marshalStringField(m map[string]json.RawMessage, key, value string) error {
	if value == "" {
		return nil
	}
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	m[key] = b
	return nil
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

// Enable 设置所有 Glic 激活字段，并修补 Local State 原始 profile 资格标记。
func Enable(cfg *Config) {
	cfg.Glic = &GlicConfig{
		LauncherEnabled:            true,
		MultiInstanceEnabledByTier: true,
	}
	cfg.Browser = &BrowserConfig{VariationsCountry: "us"}
	cfg.VariationsPermanentOverriddenCountry = "us"
	cfg.VariationsSafeSeedPermanentConsistency = "us"
	cfg.VariationsSafeSeedSessionConsistency = "us"
	cfg.VariationsCountry = "us"

	patchGlicEligibility(cfg.raw, true)
}

// Disable 还原所有字段并清除资格标记。
func Disable(cfg *Config) {
	cfg.Glic = nil
	cfg.Browser = &BrowserConfig{VariationsCountry: "cn"}
	cfg.VariationsPermanentOverriddenCountry = "cn"
	cfg.VariationsSafeSeedPermanentConsistency = "cn"
	cfg.VariationsSafeSeedSessionConsistency = "cn"
	cfg.VariationsCountry = "cn"

	patchGlicEligibility(cfg.raw, false)
}

// patchGlicEligibility 遍历 profile.info_cache 下所有 profile，
// 将 is_glic_eligible 设为 eligible。
func patchGlicEligibility(raw map[string]json.RawMessage, eligible bool) {
	if raw == nil {
		return
	}
	profileRaw, ok := raw["profile"]
	if !ok {
		return
	}
	var profile map[string]json.RawMessage
	if json.Unmarshal(profileRaw, &profile) != nil {
		return
	}
	infoCacheRaw, ok := profile["info_cache"]
	if !ok {
		return
	}
	var infoCache map[string]json.RawMessage
	if json.Unmarshal(infoCacheRaw, &infoCache) != nil {
		return
	}

	eligibleJSON, _ := json.Marshal(eligible)
	for name, profileDataRaw := range infoCache {
		var profileData map[string]json.RawMessage
		if json.Unmarshal(profileDataRaw, &profileData) != nil {
			continue
		}
		profileData["is_glic_eligible"] = eligibleJSON
		if b, err := json.Marshal(profileData); err == nil {
			infoCache[name] = b
		}
	}
	if b, err := json.Marshal(infoCache); err == nil {
		profile["info_cache"] = b
	}
	if b, err := json.Marshal(profile); err == nil {
		raw["profile"] = b
	}
}

// PatchProfilePreferences 修补每个 Profile 目录下的 Preferences 文件，
// 启用/禁用 rollout_eligibility、multi_instance_enabled_by_tier 并重置 previously_not_allowed。
func PatchProfilePreferences(prefPaths []string, enable bool) error {
	for _, path := range prefPaths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var pref map[string]interface{}
		if err := json.Unmarshal(data, &pref); err != nil {
			continue
		}

		glicMap, _ := pref["glic"].(map[string]interface{})
		if glicMap == nil {
			glicMap = make(map[string]interface{})
		}

		if enable {
			glicMap["rollout_eligibility"] = true
			glicMap["previously_not_allowed"] = false
			glicMap["multi_instance_enabled_by_tier"] = true
			glicMap["completed_fre"] = 1
		} else {
			glicMap["rollout_eligibility"] = false
			glicMap["multi_instance_enabled_by_tier"] = false
			glicMap["previously_not_allowed"] = true
		}
		pref["glic"] = glicMap

		updated, err := json.MarshalIndent(pref, "", "  ")
		if err != nil {
			continue
		}
		_ = os.WriteFile(path, updated, 0644)
	}
	return nil
}

// CheckProfileMultiInstance 检查所有 Profile Preferences 中是否存在 multi_instance 资格配置。
func CheckProfileMultiInstance(prefPaths []string) bool {
	for _, path := range prefPaths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var pref map[string]interface{}
		if err := json.Unmarshal(data, &pref); err != nil {
			continue
		}
		if glicMap, ok := pref["glic"].(map[string]interface{}); ok {
			if v, ok := glicMap["multi_instance_enabled_by_tier"].(bool); ok && v {
				return true
			}
			if v, ok := glicMap["rollout_eligibility"].(bool); ok && v {
				return true
			}
		}
	}
	return false
}

// CheckProfileEligibility 检查 Local State 的 profile.info_cache 中是否有 is_glic_eligible = true。
func CheckProfileEligibility(cfg *Config) bool {
	if cfg == nil || cfg.raw == nil {
		return false
	}
	profileRaw, ok := cfg.raw["profile"]
	if !ok {
		return false
	}
	var profile map[string]json.RawMessage
	if json.Unmarshal(profileRaw, &profile) != nil {
		return false
	}
	infoCacheRaw, ok := profile["info_cache"]
	if !ok {
		return false
	}
	var infoCache map[string]json.RawMessage
	if json.Unmarshal(infoCacheRaw, &infoCache) != nil {
		return false
	}

	for _, pRaw := range infoCache {
		var p map[string]interface{}
		if json.Unmarshal(pRaw, &p) == nil {
			if el, ok := p["is_glic_eligible"].(bool); ok && el {
				return true
			}
		}
	}
	return false
}
