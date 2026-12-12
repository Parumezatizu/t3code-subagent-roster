package catalog

import (
	"encoding/json"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type OptionDescriptor struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Values  []string `json:"values"`
	Default string   `json:"default,omitempty"`
}

type ModelProfile struct {
	Tier         string   `json:"tier"`
	BestFor      string   `json:"bestFor"`
	AvoidFor     string   `json:"avoidFor"`
	IsOverridden bool     `json:"isOverridden"`
	Family       string   `json:"family"`    // gemini, claude, gpt, deepseek, qwen, glm, minimax, other
	Coding       int      `json:"coding"`    // 0-100
	Reasoning    int      `json:"reasoning"` // 0-100
	Speed        int      `json:"speed"`     // 0-100
	Cost         int      `json:"cost"`      // 0-100 (higher = more expensive)
	IsFree       bool     `json:"isFree"`
	Specialized  bool     `json:"specialized"` // deep-research / orchestrator meta models
	Tags         []string `json:"tags"`
}

type ModelInfo struct {
	QuotaFiveHourPct   *float64           `json:"quotaFiveHourPct,omitempty"`
	QuotaWeeklyPct     *float64           `json:"quotaWeeklyPct,omitempty"`
	Key                string             `json:"key"`
	ProviderInstanceID string             `json:"providerInstanceId"`
	ProviderName       string             `json:"providerName"`
	Driver             string             `json:"driver"`
	Slug               string             `json:"slug"`
	Name               string             `json:"name"`
	SubProvider        string             `json:"subProvider,omitempty"`
	IsDefault          bool               `json:"isDefault"`
	Options            []OptionDescriptor `json:"options,omitempty"`
	Profile            ModelProfile       `json:"profile"`
	QuotaRemainingPct  *float64           `json:"quotaRemainingPct,omitempty"`
	QuotaSource        string             `json:"quotaSource,omitempty"`
}

type ProviderInfo struct {
	InstanceID  string      `json:"instanceId"`
	Driver      string      `json:"driver"`
	DisplayName string      `json:"displayName"`
	Enabled     bool        `json:"enabled"`
	Installed   bool        `json:"installed"`
	Status      string      `json:"status"`
	Ready       bool        `json:"ready"`
	Models      []ModelInfo `json:"models"`
}

type QuotaPoolInfo struct {
	FiveHourPct     *float64 `json:"fiveHourPct"`
	WeeklyPct       *float64 `json:"weeklyPct"`
	MonthlyPct      *float64 `json:"monthlyPct"`
	MinPct          *float64 `json:"minPct"`
	ResetAt         int64    `json:"resetAt"`
	FiveHourResetAt int64    `json:"-"`
	WeeklyResetAt   int64    `json:"-"`
}
type Snapshot struct {
	QuotaPools map[string]QuotaPoolInfo `json:"quotaPools"`
	Providers  []ProviderInfo           `json:"providers"`
	QuotaOK    bool                     `json:"quotaOk"`
}

type rawProviderCache struct {
	InstanceID  string `json:"instanceId"`
	Driver      string `json:"driver"`
	DisplayName string `json:"displayName"`
	Enabled     bool   `json:"enabled"`
	Installed   bool   `json:"installed"`
	Status      string `json:"status"`
	Models      []struct {
		Slug         string `json:"slug"`
		Name         string `json:"name"`
		SubProvider  string `json:"subProvider"`
		IsDefault    bool   `json:"isDefault"`
		Capabilities struct {
			OptionDescriptors []struct {
				ID      string `json:"id"`
				Label   string `json:"label"`
				Options []struct {
					ID        string `json:"id"`
					IsDefault bool   `json:"isDefault"`
				} `json:"options"`
			} `json:"optionDescriptors"`
		} `json:"capabilities"`
	} `json:"models"`
}

type rawSettings struct {
	ProviderInstances map[string]struct {
		Driver  string `json:"driver"`
		Enabled *bool  `json:"enabled"`
		Label   string `json:"label"`
	} `json:"providerInstances"`
}

type rawQuotaSnapshot struct {
	Providers map[string]struct {
		Status  string `json:"status"`
		Windows []struct {
			Tier             string   `json:"tier"`
			ResetAt          int64    `json:"resetAt"`
			Pool             string   `json:"pool"`
			RemainingPercent *float64 `json:"remainingPercent"`
		} `json:"windows"`
	} `json:"providers"`
}

type quotaPoolMap struct {
	ok    bool
	pools map[string]QuotaPoolInfo // key: "codex", "antigravity:gemini", "antigravity:claude_gpt", "opencode-go"
}

func loadQuotaPools(t3Home string) quotaPoolMap {
	res := quotaPoolMap{pools: map[string]QuotaPoolInfo{}}
	p := filepath.Join(t3Home, "quota-plugin", "snapshot.json")
	data, err := os.ReadFile(p)
	if err != nil {
		return res
	}
	var snap rawQuotaSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return res
	}
	res.ok = true
	for provKey, prov := range snap.Providers {
		if prov.Status != "ok" {
			continue
		}
		for _, w := range prov.Windows {
			if w.RemainingPercent == nil {
				continue
			}
			poolKey := provKey
			if w.Pool != "" {
				poolKey = provKey + ":" + w.Pool
			}
			p := res.pools[poolKey]
			v := w.RemainingPercent
			if *v < 0 || *v > 100 {
				continue
			}
			switch w.Tier {
			case "five_hour":
				if p.FiveHourPct == nil || *v < *p.FiveHourPct {
					p.FiveHourPct, p.FiveHourResetAt = v, w.ResetAt
				}
			case "weekly":
				if p.WeeklyPct == nil || *v < *p.WeeklyPct {
					p.WeeklyPct, p.WeeklyResetAt = v, w.ResetAt
				}
			case "monthly":
				if p.MonthlyPct == nil || *v < *p.MonthlyPct {
					p.MonthlyPct = v
				}
			default:
				continue
			}
			if p.MinPct == nil || *v < *p.MinPct {
				p.MinPct, p.ResetAt = v, w.ResetAt
			}
			res.pools[poolKey] = p
		}
	}
	return res
}

func Load(t3Home string) (*Snapshot, error) {
	settingsPath := filepath.Join(t3Home, "userdata", "settings.json")
	var settings rawSettings
	if data, err := os.ReadFile(settingsPath); err == nil {
		_ = json.Unmarshal(data, &settings)
	}

	quotas := loadQuotaPools(t3Home)

	cacheDir := filepath.Join(t3Home, "caches")
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return &Snapshot{Providers: []ProviderInfo{}, QuotaPools: quotas.pools, QuotaOK: quotas.ok}, nil
	}

	providers := []ProviderInfo{}
	seen := map[string]bool{}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, "acp-model-options-") || strings.HasSuffix(name, "-probe.json") {
			continue
		}
		rawBytes, err := os.ReadFile(filepath.Join(cacheDir, name))
		if err != nil {
			continue
		}
		var rc rawProviderCache
		if err := json.Unmarshal(rawBytes, &rc); err != nil {
			continue
		}
		if rc.InstanceID == "" {
			continue
		}
		if seen[rc.InstanceID] {
			continue
		}
		seen[rc.InstanceID] = true

		enabled := rc.Enabled
		displayName := rc.DisplayName
		if inst, ok := settings.ProviderInstances[rc.InstanceID]; ok {
			if inst.Enabled != nil {
				enabled = *inst.Enabled
			}
			if inst.Label != "" {
				displayName = inst.Label
			}
		}
		if displayName == "" {
			displayName = rc.InstanceID
		}
		ready := enabled && rc.Installed && rc.Status == "ready" && len(rc.Models) > 0

		models := make([]ModelInfo, 0, len(rc.Models))
		for _, m := range rc.Models {
			if m.Slug == "" {
				continue
			}
			label := m.Name
			if label == "" {
				label = m.Slug
			}
			var opts []OptionDescriptor
			for _, od := range m.Capabilities.OptionDescriptors {
				if od.ID == "" || len(od.Options) == 0 {
					continue
				}
				desc := OptionDescriptor{ID: od.ID, Label: od.Label}
				for _, o := range od.Options {
					desc.Values = append(desc.Values, o.ID)
					if o.IsDefault {
						desc.Default = o.ID
					}
				}
				opts = append(opts, desc)
			}
			profile := InferProfile(rc.InstanceID, m.Slug, label, m.SubProvider)
			var qSrc string
			if !profile.IsFree {
				qSrc = matchQuota(rc.InstanceID, m.Slug, m.SubProvider, profile.Family)
			}
			pool, found := quotas.pools[qSrc]
			if !found {
				qSrc = ""
			}
			models = append(models, ModelInfo{
				Key:                rc.InstanceID + "::" + m.Slug,
				ProviderInstanceID: rc.InstanceID,
				ProviderName:       displayName,
				Driver:             rc.Driver,
				Slug:               m.Slug,
				Name:               label,
				SubProvider:        m.SubProvider,
				IsDefault:          m.IsDefault,
				Options:            opts,
				Profile:            profile,
				QuotaRemainingPct:  pool.MinPct, QuotaFiveHourPct: pool.FiveHourPct, QuotaWeeklyPct: pool.WeeklyPct,
				QuotaSource: qSrc,
			})
		}

		providers = append(providers, ProviderInfo{
			InstanceID:  rc.InstanceID,
			Driver:      rc.Driver,
			DisplayName: displayName,
			Enabled:     enabled,
			Installed:   rc.Installed,
			Status:      rc.Status,
			Ready:       ready,
			Models:      models,
		})
	}

	sort.Slice(providers, func(i, j int) bool {
		if providers[i].Ready != providers[j].Ready {
			return providers[i].Ready
		}
		return strings.ToLower(providers[i].DisplayName) < strings.ToLower(providers[j].DisplayName)
	})

	return &Snapshot{
		Providers:  providers,
		QuotaPools: quotas.pools, QuotaOK: quotas.ok,
	}, nil
}

func matchQuota(providerID, slug, subProvider, family string) string {
	switch providerID {
	case "codex", "opencode-go":
		return providerID
	case "antigravity":
		if family == "gemini" {
			return "antigravity:gemini"
		}
		return "antigravity:claude_gpt"
	}
	s := strings.ToLower(slug + " " + subProvider)
	if strings.Contains(s, "opencode-go") || strings.Contains(s, "opencode go") {
		return "opencode-go"
	}
	if strings.Contains(s, "openai-codex") {
		return "codex"
	}
	return ""
}

func InferFamily(slug, name string) string {
	s := strings.ToLower(slug + " " + name)
	switch {
	case strings.Contains(s, "claude"):
		return "claude"
	case strings.Contains(s, "gemini"):
		return "gemini"
	case strings.Contains(s, "gpt") || strings.Contains(s, "codex") || strings.Contains(s, "o1") || strings.Contains(s, "o3") || strings.Contains(s, "o4"):
		return "gpt"
	case strings.Contains(s, "deepseek"):
		return "deepseek"
	case strings.Contains(s, "qwen"):
		return "qwen"
	case strings.Contains(s, "glm"):
		return "glm"
	case strings.Contains(s, "minimax"):
		return "minimax"
	default:
		return "other"
	}
}

func InferProfile(providerID, slug, name, subProvider string) ModelProfile {
	s := strings.ToLower(slug + " " + name + " " + subProvider)
	fam := InferFamily(slug, name)
	p := ModelProfile{
		Family:    fam,
		Coding:    72,
		Reasoning: 72,
		Speed:     70,
		Cost:      45,
		Tags:      []string{},
	}

	if strings.Contains(s, "free") || strings.Contains(s, "big-pickle") {
		p.IsFree = true
		p.Cost = 5
		p.Tags = append(p.Tags, "free")
	}

	if strings.Contains(s, "orchestrator") || strings.Contains(s, "deep-research") {
		p.Specialized = true
		p.Speed = 35
		p.Cost = 90
		p.Tags = append(p.Tags, "specialized")
	}

	switch {
	case strings.Contains(s, "claude-opus") || strings.Contains(s, "claude opus"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 97, 95, 45, 95
	case strings.Contains(s, "claude-sonnet") || strings.Contains(s, "claude sonnet"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 88, 94, 72, 65
	case strings.Contains(s, "claude-haiku") || strings.Contains(s, "claude haiku"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 66, 72, 94, 20
	case strings.Contains(s, "gpt-6.3-astra"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 96, 95, 52, 90
	case strings.Contains(s, "gpt-6.2-astra") || strings.Contains(s, "gpt-6-astra"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 92, 92, 60, 80
	case strings.Contains(s, "gpt-6.2-sol") || strings.Contains(s, "gpt-6.1-sol") || strings.Contains(s, "gpt-6.1-terra"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 87, 93, 76, 55
	case strings.Contains(s, "gpt-6-luna") || strings.Contains(s, "-mini") || strings.Contains(s, "nano"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 72, 78, 92, 25
	case strings.Contains(s, "gemini-4-neon") || strings.Contains(s, "gemini 4 neon"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 94, 92, 68, 75
	case strings.Contains(s, "gemini-4-carbon") || strings.Contains(s, "gemini 4 carbon"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 88, 88, 76, 60
	case strings.Contains(s, "gemini-4-hydrogen") || strings.Contains(s, "gemini 4 hydrogen"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 74, 78, 96, 18
	case strings.Contains(s, "gemini") && strings.Contains(s, "flash"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 72, 76, 94, 18
	case strings.Contains(s, "deepseek") && strings.Contains(s, "flash"):
		p.Reasoning, p.Coding, p.Speed = 76, 78, 93
		if !p.IsFree {
			p.Cost = 18
		}
	case strings.Contains(s, "qwen") && strings.Contains(s, "max"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 85, 86, 68, 50
	case strings.Contains(s, "qwen") && strings.Contains(s, "plus"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 80, 83, 76, 38
	case strings.Contains(s, "qwen") && strings.Contains(s, "flash"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 70, 74, 92, 15
	case strings.Contains(s, "qwen4-35b") || strings.Contains(s, "nvfp4"):
		p.Reasoning, p.Coding, p.Speed, p.Cost = 74, 78, 86, 5
		p.Tags = append(p.Tags, "local")
	case strings.Contains(s, "flash") || strings.Contains(s, "fast") || strings.Contains(s, "lite"):
		p.Speed = 92
		if !p.IsFree {
			p.Cost = 20
		}
	}

	if p.Reasoning >= 90 {
		p.Tags = append(p.Tags, "high-reasoning")
	}
	if p.Coding >= 90 {
		p.Tags = append(p.Tags, "top-coding")
	}
	if p.Speed >= 90 {
		p.Tags = append(p.Tags, "fast")
	}
	switch {
	case p.Reasoning >= 90:
		p.Tier, p.BestFor, p.AvoidFor = "S", "難解な不具合調査・設計・厳格な監査", "単純置換・大量の定型処理"
	case p.Speed >= 86:
		p.Tier, p.BestFor, p.AvoidFor = "B", "定型修正・検索・要約", "複雑な状態設計・難解なバグ調査"
	default:
		p.Tier, p.BestFor, p.AvoidFor = "A", "通常実装・調査・テスト", "最高難度の設計判断"
	}
	if p.IsFree {
		p.Cost = 0
	}
	return p
}

func ApplyOverride(m ModelInfo, c *config.Config) ModelInfo {
	if o, ok := c.ModelCardOverrides[config.ModelKey(m.ProviderInstanceID, m.Slug)]; ok {
		switch o.Tier {
		case "S", "A", "B":
			m.Profile.Tier = o.Tier
		}
		if o.BestFor != "" {
			m.Profile.BestFor = o.BestFor
		}
		if o.AvoidFor != "" {
			m.Profile.AvoidFor = o.AvoidFor
		}
		m.Profile.IsOverridden = true
	}
	return m
}

func (s *Snapshot) WithOverrides(c *config.Config) *Snapshot {
	out := *s
	out.Providers = make([]ProviderInfo, len(s.Providers))
	for i, p := range s.Providers {
		models := make([]ModelInfo, len(p.Models))
		for j, m := range p.Models {
			models[j] = ApplyOverride(m, c)
		}
		p.Models = models
		out.Providers[i] = p
	}
	return &out
}
