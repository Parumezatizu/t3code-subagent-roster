package router

import (
	"github.com/Parumezatizu/t3code-subagent-roster/internal/catalog"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"strings"
	"testing"
)

func TestRouting(t *testing.T) {
	c := config.DefaultConfig()
	p := catalog.ProviderInfo{Ready: true, InstanceID: "p"}
	for _, slug := range []string{"gpt-6.3-astra", "claude-opus", "claude-sonnet", "deepseek-flash"} {
		p.Models = append(p.Models, catalog.ModelInfo{ProviderInstanceID: "p", Slug: slug, Profile: catalog.InferProfile("p", slug, "", "")})
	}
	s := &catalog.Snapshot{Providers: []catalog.ProviderInfo{p}}
	all := ResolveAllByComplexity(c, s, "p", "gpt-6.3-astra")
	for level, tier := range map[string]string{"light": "B", "standard": "A", "heavy": "S"} {
		r := all[level]["worker"]
		if r.Tier != tier || len(r.TierRepresentatives) != 3 {
			t.Fatal(r)
		}
	}
	if all["heavy"]["auditor"].Target.Model != "claude-opus" {
		t.Fatal("cross-family")
	}
	c.WindDown.Enabled = true
	c.Roles[0].SelectionMode = config.SelectPinned
	c.Roles[0].Pinned = &config.ModelRef{ProviderInstanceID: "p", Model: p.Models[0].Slug}
	low := 9.0
	p.Models[0].QuotaFiveHourPct = &low
	p.Models[0].QuotaRemainingPct = &low
	resolve := func() ResolveResult { return Resolve(c, s, ResolveRequest{Role: "worker"}) }
	if resolve().Target.Model == p.Models[0].Slug {
		t.Fatal("guard bypassed")
	}
	c.ModelRules["p::claude-opus"] = config.ModelRule{AllowSubagent: true}
	c.ModelRules["p::claude-sonnet"] = config.ModelRule{Visible: true}
	c.ModelRules["p::deepseek-flash"] = config.ModelRule{Visible: true, AllowSubagent: true, DisabledRoles: []string{"worker"}}
	r := resolve()
	if len(r.TierRepresentatives) != 1 || !strings.Contains(r.Guidance, "途中で") || r.WindDownWarning == "" {
		t.Fatal(r)
	}
	c.ProviderRules["p"] = config.ProviderRule{}
	if resolve().Allowed {
		t.Fatal("gate bypassed")
	}
}

func TestHardSkipPriorityAndOverride(t *testing.T) {
	c := config.DefaultConfig()
	c.Roles[0].SelectionMode = config.SelectPriority
	c.Roles[0].Priority = []config.ModelRef{{ProviderInstanceID: "p", Model: "m1"}, {ProviderInstanceID: "p", Model: "m2"}}
	c.ModelCardOverrides["p::m2"] = config.ModelCardOverride{Tier: "B", BestFor: "bulk"}
	remaining := 4.99
	s := &catalog.Snapshot{Providers: []catalog.ProviderInfo{{Ready: true, Models: []catalog.ModelInfo{
		{ProviderInstanceID: "p", Slug: "m1", QuotaRemainingPct: &remaining, Profile: catalog.ModelProfile{Tier: "A"}},
		{ProviderInstanceID: "p", Slug: "m2", Profile: catalog.ModelProfile{Tier: "A"}},
	}}}}
	resolve := func() ResolveResult { return Resolve(c, s, ResolveRequest{Role: "worker"}) }
	if r := resolve(); r.Target.Model != "m2" || r.BestFor != "bulk" || r.Tier != "B" || len(r.Alternatives) != 0 {
		t.Fatal(r)
	}
	remaining = 5
	if r := resolve(); r.Target.Model != "m1" || !strings.Contains(r.Guidance, "途中で") {
		t.Fatal(r)
	}
}
