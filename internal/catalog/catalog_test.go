package catalog

import (
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	home := t.TempDir()
	for path, body := range map[string]string{
		"userdata/settings.json":     `{"providerInstances":{"antigravity":{"enabled":true,"label":"AG"}}}`,
		"caches/p.json":              `{"instanceId":"antigravity","installed":true,"status":"ready","models":[{"slug":"gemini-4-neon"},{"slug":"claude-opus"}]}`,
		"quota-plugin/snapshot.json": `{"providers":{"antigravity":{"status":"ok","windows":[{"tier":"five_hour","pool":"gemini","remainingPercent":9,"resetAt":123},{"tier":"weekly","pool":"gemini","remainingPercent":10},{"tier":"weekly","pool":"claude_gpt","remainingPercent":0}]},"codex":{"status":"ok","windows":[{"tier":"weekly","remainingPercent":42}]},"opencode-go":{"status":"ok","windows":[{"tier":"monthly","remainingPercent":1}]}}}`,
	} {
		p := filepath.Join(home, path)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Load(home)
	if err != nil {
		t.Fatal(err)
	}
	p := s.Providers[0]
	m := p.Models[0]
	if !p.Ready || p.DisplayName != "AG" || m.Profile.Tier != "S" || m.QuotaSource != "antigravity:gemini" || *m.QuotaRemainingPct != 9 || *m.QuotaWeeklyPct != 10 || *m.QuotaFiveHourPct != 9 || s.QuotaPools[m.QuotaSource].ResetAt != 123 || *p.Models[1].QuotaRemainingPct != 0 || *s.QuotaPools["codex"].MinPct != 42 || *s.QuotaPools["opencode-go"].MonthlyPct != 1 {
		t.Fatal(s)
	}
	c := config.DefaultConfig()
	c.ModelCardOverrides[m.Key] = config.ModelCardOverride{Tier: "B", BestFor: "test"}
	profile := s.WithOverrides(c).Providers[0].Models[0].Profile
	if !profile.IsOverridden || profile.Tier != "B" || profile.BestFor != "test" || s.Providers[0].Models[0].Profile.Tier != "S" {
		t.Fatal(profile)
	}
}
