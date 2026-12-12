package router

import (
	"fmt"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/winddown"
	"math"
	"sort"
	"strings"

	"github.com/Parumezatizu/t3code-subagent-roster/internal/catalog"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
)

type ResolveRequest struct {
	Complexity     string `json:"complexity"`
	Role           string `json:"role"`
	ParentProvider string `json:"parentProvider,omitempty"`
	ParentModel    string `json:"parentModel,omitempty"`
	TaskHint       string `json:"taskHint,omitempty"`
}

type DelegateTarget struct {
	ProviderInstanceID string         `json:"providerInstanceId"`
	Model              string         `json:"model"`
	ModelName          string         `json:"modelName"`
	ProviderName       string         `json:"providerName"`
	Options            map[string]any `json:"options,omitempty"`
}

type CandidateScore struct {
	ProviderInstanceID string   `json:"providerInstanceId"`
	ProviderName       string   `json:"providerName"`
	Model              string   `json:"model"`
	ModelName          string   `json:"modelName"`
	Score              float64  `json:"score"`
	QuotaRemainingPct  *float64 `json:"quotaRemainingPct,omitempty"`
	Note               string   `json:"note,omitempty"`
}

type TierRep struct {
	CandidateScore
	Tier             string   `json:"tier"`
	BestFor          string   `json:"bestFor"`
	AvoidFor         string   `json:"avoidFor"`
	QuotaFiveHourPct *float64 `json:"quotaFiveHourPct"`
	QuotaWeeklyPct   *float64 `json:"quotaWeeklyPct"`
}
type ResolveResult struct {
	PluginEnabled       bool             `json:"pluginEnabled"`
	Bypass              bool             `json:"bypass,omitempty"`
	SelectionFreedom    string           `json:"selectionFreedom,omitempty"`
	EligibleCount       int              `json:"eligibleCount"`
	CandidatePool       []TierRep        `json:"candidatePool,omitempty"`
	PoolGuidance        string           `json:"poolGuidance,omitempty"`
	Complexity          string           `json:"complexity"`
	Tier                string           `json:"tier"`
	BestFor             string           `json:"bestFor"`
	AvoidFor            string           `json:"avoidFor"`
	QuotaFiveHourPct    *float64         `json:"quotaFiveHourPct"`
	QuotaWeeklyPct      *float64         `json:"quotaWeeklyPct"`
	TierRepresentatives []TierRep        `json:"tierRepresentatives"`
	WindDownWarning     string           `json:"windDownWarning"`
	Allowed             bool             `json:"allowed"`
	GlobalMode          string           `json:"globalMode"`
	RoleID              string           `json:"roleId"`
	RoleName            string           `json:"roleName"`
	SelectionMode       string           `json:"selectionMode"`
	Target              *DelegateTarget  `json:"target,omitempty"`
	Isolation           string           `json:"isolation"`
	ReadOnly            bool             `json:"readOnly"`
	MaxConcurrent       int              `json:"maxConcurrent"`
	AllowRecursive      bool             `json:"allowRecursive"`
	Guidance            string           `json:"guidance"`
	Reason              string           `json:"reason"`
	QuotaRemainingPct   *float64         `json:"quotaRemainingPct,omitempty"`
	Alternatives        []CandidateScore `json:"alternatives,omitempty"`
}

func FindRole(cfg *config.Config, query string) *config.RoleDef {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return nil
	}
	for i := range cfg.Roles {
		if strings.ToLower(cfg.Roles[i].ID) == q || strings.ToLower(cfg.Roles[i].Name) == q {
			return &cfg.Roles[i]
		}
	}
	// Alias matching for convenience
	aliases := map[string]string{
		"implementation": "worker",
		"implement":      "worker",
		"code":           "worker",
		"coder":          "worker",
		"review":         "auditor",
		"reviewer":       "auditor",
		"audit":          "auditor",
		"research":       "researcher",
		"explore":        "researcher",
		"design":         "architect",
		"plan":           "architect",
		"planner":        "architect",
		"test":           "tester",
		"verify":         "tester",
		"qa":             "tester",
	}
	if mapped, ok := aliases[q]; ok {
		for i := range cfg.Roles {
			if strings.ToLower(cfg.Roles[i].ID) == mapped {
				return &cfg.Roles[i]
			}
		}
	}
	return nil
}

func ResolveAllByComplexity(cfg *config.Config, snap *catalog.Snapshot, pp, pm string) map[string]map[string]ResolveResult {
	out := map[string]map[string]ResolveResult{}
	for _, level := range []string{"light", "standard", "heavy"} {
		out[level] = ResolveAll(cfg, snap, pp, pm, level)
	}
	return out
}
func Complexity(level string) string {
	if level == "light" || level == "heavy" {
		return level
	}
	return "standard"
}
func ResolveAll(cfg *config.Config, snap *catalog.Snapshot, parentProvider, parentModel string, levels ...string) map[string]ResolveResult {
	level := "standard"
	if len(levels) > 0 {
		level = levels[0]
	}
	out := make(map[string]ResolveResult, len(cfg.Roles))
	for _, r := range cfg.Roles {
		out[r.ID] = Resolve(cfg, snap, ResolveRequest{
			Role: r.ID, Complexity: level,
			ParentProvider: parentProvider,
			ParentModel:    parentModel,
		})
	}
	return out
}

func Resolve(cfg *config.Config, snap *catalog.Snapshot, req ResolveRequest) ResolveResult {
	role := FindRole(cfg, req.Role)
	if role == nil {
		return ResolveResult{
			Allowed:    false,
			GlobalMode: string(cfg.GlobalMode),
			RoleID:     req.Role,
			Reason:     fmt.Sprintf("指定された役割 %q が Roster に存在しません。", req.Role),
		}
	}

	isolation := role.Isolation
	if cfg.GlobalMode == config.ModeSwarm && !role.ReadOnly {
		isolation = "worktree"
	}

	base := ResolveResult{
		PluginEnabled:  cfg.Enabled,
		Complexity:     Complexity(req.Complexity),
		GlobalMode:     string(cfg.GlobalMode),
		RoleID:         role.ID,
		RoleName:       role.Name,
		SelectionMode:  string(role.SelectionMode),
		Isolation:      isolation,
		ReadOnly:       role.ReadOnly,
		MaxConcurrent:  cfg.MaxConcurrent,
		AllowRecursive: cfg.AllowRecursive,
		Guidance:       role.Guidance,
	}

	if !cfg.Enabled {
		base.Bypass = true
		base.Allowed = true
		base.Reason = "t3code-subagent-roster プラグインは無効化されているため、T3 Code 標準挙動で実行してください。"
		return base
	}

	if cfg.GlobalMode == config.ModeOff {
		base.Allowed = false
		base.Reason = "全体モードが Off（サブエージェント禁止）のため、親エージェント自身で作業してください。"
		return base
	}
	if !role.Enabled {
		base.Allowed = false
		base.Reason = fmt.Sprintf("役割「%s」が現在無効化されています。", role.Name)
		return base
	}

	// Collect all ready models that pass the 3-stage gate
	var eligible []catalog.ModelInfo

	for _, p := range snap.Providers {
		if !p.Ready {
			continue
		}
		for _, m := range p.Models {
			rule := cfg.EffectiveModelRule(m.ProviderInstanceID, m.Slug)
			if !rule.IsRoleAllowed(role.ID) {
				continue
			}
			m.Key = config.ModelKey(m.ProviderInstanceID, m.Slug)
			eligible = append(eligible, catalog.ApplyOverride(m, cfg))
		}
	}

	if len(eligible) == 0 {
		base.Allowed = false
		base.Reason = fmt.Sprintf("役割「%s」に利用可能なモデルがありません（3段階ゲートまたはプロバイダ状態を確認してください）。", role.Name)
		return base
	}

	parentFamily := ""
	if req.ParentModel != "" {
		parentFamily = catalog.InferFamily(req.ParentModel, req.ParentModel)
	}

	filtered := make([]catalog.ModelInfo, 0, len(eligible))
	for _, m := range eligible {
		if (cfg.Quota.Enabled && winddown.Below(m.QuotaRemainingPct, cfg.Quota.HardSkipPct)) || winddown.Triggered(cfg.WindDown, m.QuotaFiveHourPct, m.QuotaWeeklyPct) {
			continue
		}
		filtered = append(filtered, m)
	}
	quotaFallback := false
	if len(filtered) == 0 {
		filtered = eligible
		quotaFallback = true
	}

	desired := desiredTier(cfg, role, base.Complexity)
	scored := make([]CandidateScore, 0, len(filtered))
	modelLookup := make(map[string]catalog.ModelInfo, len(filtered))
	for _, m := range filtered {
		s, note := scoreModel(cfg, role, m, req.ParentProvider, parentFamily)
		if m.Profile.Tier == desired {
			s += 35
		}
		scored = append(scored, CandidateScore{
			ProviderInstanceID: m.ProviderInstanceID,
			ProviderName:       m.ProviderName,
			Model:              m.Slug,
			ModelName:          m.Name,
			Score:              math.Round(s*10) / 10,
			QuotaRemainingPct:  m.QuotaRemainingPct,
			Note:               note,
		})
		modelLookup[m.Key] = m
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score != scored[j].Score {
			return scored[i].Score > scored[j].Score
		}
		return scored[i].ModelName < scored[j].ModelName
	})

	base.EligibleCount = len(filtered)
	base.CandidatePool = buildCandidatePool(scored, modelLookup)

	reps := map[string]TierRep{}
	for _, a := range scored {
		m := modelLookup[config.ModelKey(a.ProviderInstanceID, a.Model)]
		p := m.Profile
		if _, ok := reps[p.Tier]; !ok {
			reps[p.Tier] = TierRep{a, p.Tier, p.BestFor, p.AvoidFor, m.QuotaFiveHourPct, m.QuotaWeeklyPct}
		}
	}
	for _, tier := range []string{"S", "A", "B"} {
		if rep, ok := reps[tier]; ok {
			base.TierRepresentatives = append(base.TierRepresentatives, rep)
		}
	}
	var refs []config.ModelRef
	switch role.SelectionMode {
	case config.SelectPinned:
		if role.Pinned != nil {
			refs = []config.ModelRef{*role.Pinned}
		}
	case config.SelectPriority:
		refs = role.Priority
	}
	preference := ""
	for rank, r := range refs {
		if _, ok := modelLookup[config.ModelKey(r.ProviderInstanceID, r.Model)]; !ok {
			continue
		}
		for i, a := range scored {
			if a.ProviderInstanceID == r.ProviderInstanceID && a.Model == r.Model {
				copy(scored[1:i+1], scored[:i])
				scored[0] = a
				preference = fmt.Sprintf("優先順位 #%d", rank+1)
				if role.SelectionMode == config.SelectPinned {
					preference = "固定モデル"
				}
				break
			}
		}
		break
	}
	best := scored[0]
	bestModel := modelLookup[config.ModelKey(best.ProviderInstanceID, best.Model)]

	base.Allowed = true
	base.Target = buildTarget(bestModel, role.Effort)
	base.QuotaRemainingPct = bestModel.QuotaRemainingPct
	base.Tier, base.BestFor, base.AvoidFor = bestModel.Profile.Tier, bestModel.Profile.BestFor, bestModel.Profile.AvoidFor
	base.QuotaFiveHourPct, base.QuotaWeeklyPct = bestModel.QuotaFiveHourPct, bestModel.QuotaWeeklyPct
	switch {
	case role.SelectionMode == config.SelectPinned && preference != "":
		base.SelectionFreedom = "strict_pinned"
	case role.SelectionMode == config.SelectPriority && preference != "":
		base.SelectionFreedom = "priority_fallback"
		base.PoolGuidance = "優先順位リスト順を基本としつつ、障害や枠不足時は candidatePool の次候補へフォールバックしてください。"
	default:
		base.SelectionFreedom = "flexible_pool"
		base.PoolGuidance = "Auto モードです。target は推奨 1 位ですが単一固定ではありません。タスクの性質・難しさ・並列負荷分散・残量に応じて candidatePool（S/A/B 複数候補）から最適なモデルを柔軟に選択・フォールバックして構いません。"
	}
	if cfg.Quota.Enabled && winddown.Below(base.QuotaRemainingPct, cfg.Quota.AvoidBelowPct) {
		base.Guidance += "\n途中で枠切れしても親が拾い直さずに済むよう小さく区切って進捗・変更ファイルを報告せよ。"
	}
	if winddown.Triggered(cfg.WindDown, base.QuotaFiveHourPct, base.QuotaWeeklyPct) {
		base.WindDownWarning = bestModel.QuotaSource + " の残量が切り上げ基準未満です。"
	}

	if len(scored) > 1 {
		limit := len(scored)
		if limit > 4 {
			limit = 4
		}
		base.Alternatives = scored[1:limit]
	}

	reasonParts := []string{fmt.Sprintf("Auto(%s) により %s / %s を選定", role.AutoPolicy, bestModel.ProviderName, bestModel.Name)}
	if preference != "" {
		reasonParts[0] = preference + "を採用"
	}
	if best.Note != "" {
		reasonParts = append(reasonParts, best.Note)
	}
	if quotaFallback {
		reasonParts = append(reasonParts, "残量下限未満のためフォールバック適用")
	}
	if role.SelectionMode == config.SelectPinned && preference == "" {
		reasonParts = append(reasonParts, "固定モデルが利用不可/除外のためAutoへフォールバック")
	}
	base.Reason = strings.Join(reasonParts, " / ")
	return base
}

// buildCandidatePool constructs a diverse, redundant pool (up to 2 per tier, max 6 total)
// preferring distinct providers/families within each tier so Auto mode has real flexibility & fallback.
func buildCandidatePool(scored []CandidateScore, modelLookup map[string]catalog.ModelInfo) []TierRep {
	byTier := map[string][]TierRep{"S": {}, "A": {}, "B": {}}
	seenFamilyPerTier := map[string]map[string]bool{"S": {}, "A": {}, "B": {}}
	seenKey := map[string]bool{}

	// First pass: pick top candidate per tier, and a second candidate from a different family/provider
	for _, a := range scored {
		k := config.ModelKey(a.ProviderInstanceID, a.Model)
		m := modelLookup[k]
		tier := m.Profile.Tier
		if tier != "S" && tier != "A" && tier != "B" {
			continue
		}
		list := byTier[tier]
		if len(list) >= 2 {
			continue
		}
		famKey := m.ProviderInstanceID + ":" + m.Profile.Family
		if len(list) == 1 && seenFamilyPerTier[tier][famKey] {
			continue
		}
		byTier[tier] = append(list, TierRep{a, tier, m.Profile.BestFor, m.Profile.AvoidFor, m.QuotaFiveHourPct, m.QuotaWeeklyPct})
		seenFamilyPerTier[tier][famKey] = true
		seenKey[k] = true
	}

	// Second pass: fill up to 2 per tier even if same family when no other family is available
	for _, a := range scored {
		k := config.ModelKey(a.ProviderInstanceID, a.Model)
		if seenKey[k] {
			continue
		}
		m := modelLookup[k]
		tier := m.Profile.Tier
		if tier != "S" && tier != "A" && tier != "B" {
			continue
		}
		if len(byTier[tier]) >= 2 {
			continue
		}
		byTier[tier] = append(byTier[tier], TierRep{a, tier, m.Profile.BestFor, m.Profile.AvoidFor, m.QuotaFiveHourPct, m.QuotaWeeklyPct})
		seenKey[k] = true
	}

	out := make([]TierRep, 0, 6)
	for _, tier := range []string{"S", "A", "B"} {
		out = append(out, byTier[tier]...)
	}
	return out
}

func desiredTier(cfg *config.Config, role *config.RoleDef, complexity string) string {
	switch complexity {
	case "light":
		return "B"
	case "heavy":
		return "S"
	default:
		if cfg.GlobalMode == config.ModeEco || role.AutoPolicy == config.PolicyFast {
			return "B"
		}
		if role.AutoPolicy == config.PolicyReasoning {
			return "S"
		}
		return "A"
	}
}

func scoreModel(cfg *config.Config, role *config.RoleDef, m catalog.ModelInfo, parentProvider, parentFamily string) (float64, string) {
	p := m.Profile
	var score float64
	var notes []string

	policy := role.AutoPolicy
	if cfg.GlobalMode == config.ModeEco {
		// Eco mode shifts all roles toward speed & low cost
		score = float64(p.Speed)*0.45 + float64(100-p.Cost)*0.35 + float64(p.Coding+p.Reasoning)*0.10
		if p.IsFree {
			score += 12
			notes = append(notes, "Eco無料優先")
		}
	} else {
		switch policy {
		case config.PolicyCoding:
			score = float64(p.Coding)*0.55 + float64(p.Reasoning)*0.25 + float64(p.Speed)*0.15 + float64(100-p.Cost)*0.05
		case config.PolicyReasoning:
			score = float64(p.Reasoning)*0.65 + float64(p.Coding)*0.25 + float64(p.Speed)*0.10
		case config.PolicyFast:
			score = float64(p.Speed)*0.50 + float64(100-p.Cost)*0.30 + float64(p.Coding)*0.10 + float64(p.Reasoning)*0.10
		default: // balanced
			score = float64(p.Coding)*0.35 + float64(p.Reasoning)*0.35 + float64(p.Speed)*0.20 + float64(100-p.Cost)*0.10
		}
	}

	// Avoid meta-orchestrators or deep-research wrappers unless manually pinned
	if p.Specialized {
		score -= 45
	}

	// Slightly prefer direct first-class providers over proxy/aggregator duplicates with same model
	if m.ProviderInstanceID == "antigravity" || m.ProviderInstanceID == "codex" {
		score += 4
	}

	// Cross-family preference (critical for Auditor role)
	if role.PreferCrossFamily && parentFamily != "" && parentFamily != "other" {
		if p.Family != parentFamily && p.Family != "other" {
			score += 18
			notes = append(notes, fmt.Sprintf("クロスファミリー(%s≠%s)", p.Family, parentFamily))
		} else if p.Family == parentFamily {
			score -= 10
		}
	} else if role.PreferCrossFamily && parentProvider != "" && m.ProviderInstanceID != parentProvider {
		score += 10
		notes = append(notes, "別プロバイダ優先")
	}

	// Quota-aware bonus/penalty
	if cfg.Quota.Enabled && m.QuotaRemainingPct != nil {
		rem := *m.QuotaRemainingPct
		if rem < cfg.Quota.AvoidBelowPct {
			score -= 28
			notes = append(notes, fmt.Sprintf("残量低下(%.0f%%)", rem))
		} else {
			score += (rem / 100.0) * 8.0
			notes = append(notes, fmt.Sprintf("残量%.0f%%", rem))
		}
	}

	return score, strings.Join(notes, ", ")
}

func buildTarget(m catalog.ModelInfo, desiredEffort string) *DelegateTarget {
	t := &DelegateTarget{
		ProviderInstanceID: m.ProviderInstanceID,
		Model:              m.Slug,
		ModelName:          m.Name,
		ProviderName:       m.ProviderName,
	}
	if desiredEffort != "" && len(m.Options) > 0 {
		opts := map[string]any{}
		for _, od := range m.Options {
			low := strings.ToLower(od.ID)
			if low == "thought_level" || low == "reasoningeffort" || low == "reasoning_effort" {
				if matched := pickClosestOption(od.Values, desiredEffort); matched != "" {
					opts[od.ID] = matched
				}
			}
		}
		if len(opts) > 0 {
			t.Options = opts
		}
	}
	return t
}

func pickClosestOption(values []string, desired string) string {
	d := strings.ToLower(desired)
	for _, v := range values {
		if strings.ToLower(v) == d {
			return v
		}
	}
	fallbackOrder := map[string][]string{
		"low":    {"low", "minimal", "medium", "off"},
		"medium": {"medium", "high", "low"},
		"high":   {"high", "xhigh", "medium"},
		"xhigh":  {"xhigh", "high", "medium"},
	}
	if order, ok := fallbackOrder[d]; ok {
		for _, cand := range order {
			for _, v := range values {
				if strings.ToLower(v) == cand {
					return v
				}
			}
		}
	}
	return ""
}
