package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreDefaultsAndGates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"windDown":{"enabled":true,"weeklyThresholdPct":0}}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	c := s.Get()
	if len(c.Roles) != 5 || !c.WindDown.Enabled || !c.WindDown.MainWarnEnabled || c.WindDown.WeeklyThresholdPct != 0 || c.WindDown.FiveHourThresholdPct != 10 || c.Quota.HardSkipPct != 5 {
		t.Fatal(c)
	}
	m := DefaultModelRule()
	m.DisabledRoles = []string{"worker"}
	c.ModelRules["p::m"] = m
	c.Roles = append(c.Roles, RoleDef{ID: "custom", Enabled: true})
	if _, err = s.Replace(c); err != nil {
		t.Fatal(err)
	}
	if err = s.Reload(); err != nil {
		t.Fatal(err)
	}
	c = s.Get()
	r := c.EffectiveModelRule("p", "m")
	if r.IsRoleAllowed("worker") || !r.IsRoleAllowed("custom") || len(c.Roles) != 6 {
		t.Fatal(r)
	}
	c.ProviderRules["p"] = ProviderRule{Visible: true}
	if c.EffectiveModelRule("p", "m").IsRoleAllowed("custom") {
		t.Fatal("provider gate bypassed")
	}
}

func TestPartialRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"modelRules":{"p::m":{"disabledRoles":["auditor"]}},"providerRules":{"p":{"visible":true}},"roles":[{"id":"custom","enabled":true}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	c := s.Get()
	r := c.EffectiveModelRule("p", "m")
	if !r.IsRoleAllowed("worker") || r.IsRoleAllowed("auditor") || c.Roles[0].Guidance != "" {
		t.Fatal(c)
	}
}
