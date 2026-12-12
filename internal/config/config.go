package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

const CurrentSchemaVersion = 1

type GlobalMode string

const (
	ModeAuto  GlobalMode = "auto"
	ModeEco   GlobalMode = "eco"
	ModeSwarm GlobalMode = "swarm"
	ModeOff   GlobalMode = "off"
)

type SelectionMode string

const (
	SelectAuto     SelectionMode = "auto"
	SelectPriority SelectionMode = "priority"
	SelectPinned   SelectionMode = "pinned"
)

type AutoPolicy string

const (
	PolicyCoding    AutoPolicy = "coding"
	PolicyReasoning AutoPolicy = "reasoning"
	PolicyFast      AutoPolicy = "fast"
	PolicyBalanced  AutoPolicy = "balanced"
)

type ModelRef struct {
	ProviderInstanceID string `json:"providerInstanceId"`
	Model              string `json:"model"`
}

// ModelRule implements the 3-stage gate per model:
// 1. Visible: show/use in T3 at all (if false, hidden from picker & excluded from subagents)
// 2. AllowSubagent: allow as subagent (if false, main-chat only)
// 3. DisabledRoles: role IDs disallowed when AllowSubagent is true (default empty = all roles ON)
type ModelRule struct {
	Visible       bool     `json:"visible"`
	AllowSubagent bool     `json:"allowSubagent"`
	DisabledRoles []string `json:"disabledRoles"`
}

func (r *ModelRule) UnmarshalJSON(b []byte) error {
	type rule ModelRule
	*r = DefaultModelRule()
	return json.Unmarshal(b, (*rule)(r))
}

func DefaultModelRule() ModelRule {
	return ModelRule{
		Visible:       true,
		AllowSubagent: true,
		DisabledRoles: []string{},
	}
}

func (r ModelRule) IsRoleAllowed(roleID string) bool {
	if !r.Visible || !r.AllowSubagent {
		return false
	}
	for _, id := range r.DisabledRoles {
		if id == roleID {
			return false
		}
	}
	return true
}

type ProviderRule struct {
	Visible       bool `json:"visible"`
	AllowSubagent bool `json:"allowSubagent"`
}

func (r *ProviderRule) UnmarshalJSON(b []byte) error {
	type rule ProviderRule
	*r = DefaultProviderRule()
	return json.Unmarshal(b, (*rule)(r))
}

func DefaultProviderRule() ProviderRule {
	return ProviderRule{
		Visible:       true,
		AllowSubagent: true,
	}
}

type RoleDef struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	Description       string        `json:"description"`
	Enabled           bool          `json:"enabled"`
	ShowInQuick       bool          `json:"showInQuick"`
	SelectionMode     SelectionMode `json:"selectionMode"`
	AutoPolicy        AutoPolicy    `json:"autoPolicy"`
	PreferCrossFamily bool          `json:"preferCrossFamily"`
	Pinned            *ModelRef     `json:"pinned,omitempty"`
	Priority          []ModelRef    `json:"priority"`
	Effort            string        `json:"effort"`    // "", "low", "medium", "high", "xhigh"
	Isolation         string        `json:"isolation"` // "shared", "worktree"
	ReadOnly          bool          `json:"readOnly"`
	Guidance          string        `json:"guidance"`
}

type QuotaConfig struct {
	Enabled       bool    `json:"enabled"`
	AvoidBelowPct float64 `json:"avoidBelowPct"`
	HardSkipPct   float64 `json:"hardSkipPct"`
}

type ModelCardOverride struct {
	Tier     string `json:"tier"`
	BestFor  string `json:"bestFor"`
	AvoidFor string `json:"avoidFor"`
}
type WindDownConfig struct {
	Enabled                bool    `json:"enabled"`
	FiveHourThresholdPct   float64 `json:"fiveHourThresholdPct"`
	WeeklyThresholdPct     float64 `json:"weeklyThresholdPct"`
	SubagentMode           string  `json:"subagentMode"`
	MainWarnEnabled        bool    `json:"mainWarnEnabled"`
	SubagentPromptTemplate string  `json:"subagentPromptTemplate"`
	MainWarningTemplate    string  `json:"mainWarningTemplate"`
}
type Config struct {
	Enabled            bool                         `json:"enabled"`
	WindDown           WindDownConfig               `json:"windDown"`
	ModelCardOverrides map[string]ModelCardOverride `json:"modelCardOverrides"`
	SchemaVersion      int                          `json:"schemaVersion"`
	GlobalMode         GlobalMode                   `json:"globalMode"`
	MaxConcurrent      int                          `json:"maxConcurrent"`
	AllowRecursive     bool                         `json:"allowRecursive"`
	Quota              QuotaConfig                  `json:"quota"`
	Roles              []RoleDef                    `json:"roles"`
	ProviderRules      map[string]ProviderRule      `json:"providerRules"`
	ModelRules         map[string]ModelRule         `json:"modelRules"`
	Extensions         map[string]any               `json:"extensions,omitempty"`
}

func ModelKey(providerInstanceID, model string) string {
	return providerInstanceID + "::" + model
}

func DefaultConfig() *Config {
	return &Config{
		Enabled:            true,
		SchemaVersion:      CurrentSchemaVersion,
		ModelCardOverrides: map[string]ModelCardOverride{},
		WindDown: WindDownConfig{FiveHourThresholdPct: 10, WeeklyThresholdPct: 2, SubagentMode: "auto", MainWarnEnabled: true,
			SubagentPromptTemplate: "【利用枠アラート】{{provider}}（5h: {{5h}}% / 1w: {{1w}}%、リセット {{resetAt}}）。新規実装・探索を中止し、変更ファイル・完了内容・未完了タスク・引き継ぎ手順を簡潔にまとめてこのターンで完了してください。",
			MainWarningTemplate:    "{{provider}} の利用枠が残りわずかです（5h: {{5h}}% / 1w: {{1w}}%、リセット {{resetAt}}）。進捗の保存を推奨します。"},
		GlobalMode:     ModeAuto,
		MaxConcurrent:  3,
		AllowRecursive: false,
		Quota: QuotaConfig{
			Enabled:       true,
			AvoidBelowPct: 20,
			HardSkipPct:   5,
		},
		Roles: []RoleDef{
			{
				ID:                "worker",
				Name:              "ワーカー",
				Description:       "コード実装・修正・ビルド実行を担当する実装役",
				Enabled:           true,
				ShowInQuick:       true,
				SelectionMode:     SelectAuto,
				AutoPolicy:        PolicyCoding,
				PreferCrossFamily: false,
				Priority:          []ModelRef{},
				Effort:            "medium",
				Isolation:         "worktree",
				ReadOnly:          false,
				Guidance:          "担当範囲の実装と検証に集中し、変更ファイルとテスト結果を簡潔に報告してください。",
			},
			{
				ID:                "auditor",
				Name:              "監査役",
				Description:       "設計レビュー・バグ・セキュリティ・要件漏れを独立視点で監査",
				Enabled:           true,
				ShowInQuick:       true,
				SelectionMode:     SelectAuto,
				AutoPolicy:        PolicyReasoning,
				PreferCrossFamily: true,
				Priority:          []ModelRef{},
				Effort:            "high",
				Isolation:         "shared",
				ReadOnly:          true,
				Guidance:          "ファイルは編集せず、重大度付きで問題点・見落とし・改善案を具体的に指摘してください。",
			},
			{
				ID:                "researcher",
				Name:              "調査役",
				Description:       "コードベース探索・仕様調査・要約を高速に実行",
				Enabled:           true,
				ShowInQuick:       true,
				SelectionMode:     SelectAuto,
				AutoPolicy:        PolicyFast,
				PreferCrossFamily: false,
				Priority:          []ModelRef{},
				Effort:            "low",
				Isolation:         "shared",
				ReadOnly:          true,
				Guidance:          "ファイル編集は行わず、根拠となるファイルパス・行番号とともに要点だけを簡潔にまとめてください。",
			},
			{
				ID:                "architect",
				Name:              "設計役",
				Description:       "要件分解・アーキテクチャ設計・トレードオフ整理",
				Enabled:           true,
				ShowInQuick:       false,
				SelectionMode:     SelectAuto,
				AutoPolicy:        PolicyReasoning,
				PreferCrossFamily: false,
				Priority:          []ModelRef{},
				Effort:            "high",
				Isolation:         "shared",
				ReadOnly:          true,
				Guidance:          "実装には入らず、設計案・ファイル分割・リスクと代替案を構造化して提案してください。",
			},
			{
				ID:                "tester",
				Name:              "検証役",
				Description:       "テスト作成・再現確認・エッジケース検証",
				Enabled:           true,
				ShowInQuick:       false,
				SelectionMode:     SelectAuto,
				AutoPolicy:        PolicyBalanced,
				PreferCrossFamily: false,
				Priority:          []ModelRef{},
				Effort:            "medium",
				Isolation:         "shared",
				ReadOnly:          false,
				Guidance:          "境界値や失敗ケースを網羅して検証し、実行コマンドと結果を報告してください。",
			},
		},
		ProviderRules: map[string]ProviderRule{},
		ModelRules:    map[string]ModelRule{},
		Extensions:    map[string]any{},
	}
}

func (c *Config) Normalize() {
	if c.SchemaVersion <= 0 {
		c.SchemaVersion = CurrentSchemaVersion
	}
	switch c.GlobalMode {
	case ModeAuto, ModeEco, ModeSwarm, ModeOff:
	default:
		c.GlobalMode = ModeAuto
	}
	if c.MaxConcurrent < 1 {
		c.MaxConcurrent = 1
	}
	if c.MaxConcurrent > 12 {
		c.MaxConcurrent = 12
	}
	if c.ModelCardOverrides == nil {
		c.ModelCardOverrides = map[string]ModelCardOverride{}
	}
	w := &c.WindDown
	if w.SubagentMode != "confirm" {
		w.SubagentMode = "auto"
	}
	defaults := DefaultConfig().WindDown
	if w.SubagentPromptTemplate == "" {
		w.SubagentPromptTemplate = defaults.SubagentPromptTemplate
	}
	if w.MainWarningTemplate == "" {
		w.MainWarningTemplate = defaults.MainWarningTemplate
	}
	for _, v := range []*float64{&w.FiveHourThresholdPct, &w.WeeklyThresholdPct, &c.Quota.AvoidBelowPct, &c.Quota.HardSkipPct} {
		*v = max(0, min(100, *v))
	}
	if c.ProviderRules == nil {
		c.ProviderRules = map[string]ProviderRule{}
	}
	if c.ModelRules == nil {
		c.ModelRules = map[string]ModelRule{}
	}
	if c.Extensions == nil {
		c.Extensions = map[string]any{}
	}
	if len(c.Roles) == 0 {
		c.Roles = DefaultConfig().Roles
	}
	for i := range c.Roles {
		r := &c.Roles[i]
		if r.Priority == nil {
			r.Priority = []ModelRef{}
		}
		if r.Isolation != "worktree" && r.Isolation != "shared" {
			r.Isolation = "shared"
		}
		switch r.SelectionMode {
		case SelectAuto, SelectPriority, SelectPinned:
		default:
			r.SelectionMode = SelectAuto
		}
		switch r.AutoPolicy {
		case PolicyCoding, PolicyReasoning, PolicyFast, PolicyBalanced:
		default:
			r.AutoPolicy = PolicyBalanced
		}
	}
	for k, mr := range c.ModelRules {
		if mr.DisabledRoles == nil {
			mr.DisabledRoles = []string{}
			c.ModelRules[k] = mr
		}
	}
}

func (c *Config) EffectiveProviderRule(providerID string) ProviderRule {
	if pr, ok := c.ProviderRules[providerID]; ok {
		return pr
	}
	return DefaultProviderRule()
}

func (c *Config) EffectiveModelRule(providerID, model string) ModelRule {
	pr := c.EffectiveProviderRule(providerID)
	mr, ok := c.ModelRules[ModelKey(providerID, model)]
	if !ok {
		mr = DefaultModelRule()
	}
	if !pr.Visible {
		mr.Visible = false
		mr.AllowSubagent = false
	}
	if !pr.AllowSubagent {
		mr.AllowSubagent = false
	}
	return mr
}

type Store struct {
	mu   sync.RWMutex
	path string
	cfg  *Config
}

func NewStore(path string) (*Store, error) {
	s := &Store{path: path}
	if err := s.Reload(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Path() string {
	return s.path
}

func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg := DefaultConfig()
			cfg.Normalize()
			s.cfg = cfg
			return s.saveLocked(cfg)
		}
		return err
	}
	cfg := DefaultConfig()
	cfg.Roles = nil
	if err := json.Unmarshal(data, cfg); err != nil {
		return err
	}
	cfg.Normalize()
	s.cfg = cfg
	return nil
}

func (s *Store) Get() *Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	raw, _ := json.Marshal(s.cfg)
	var cp Config
	_ = json.Unmarshal(raw, &cp)
	cp.Normalize()
	return &cp
}

func (s *Store) Update(fn func(c *Config) error) (*Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, _ := json.Marshal(s.cfg)
	var next Config
	_ = json.Unmarshal(raw, &next)
	next.Normalize()

	if err := fn(&next); err != nil {
		return nil, err
	}
	next.Normalize()
	if err := s.saveLocked(&next); err != nil {
		return nil, err
	}
	s.cfg = &next

	outRaw, _ := json.Marshal(&next)
	var out Config
	_ = json.Unmarshal(outRaw, &out)
	return &out, nil
}

func (s *Store) Replace(next *Config) (*Config, error) {
	return s.Update(func(c *Config) error {
		*c = *next
		return nil
	})
}

func (s *Store) saveLocked(cfg *Config) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	f, err := os.CreateTemp(filepath.Dir(s.path), ".config-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, err = f.Write(data)
	if closeErr := f.Close(); err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return os.Rename(tmp, s.path)
}
