package winddown

import (
	"github.com/Parumezatizu/t3code-subagent-roster/internal/catalog"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"strings"
	"testing"
)

func TestEvaluateAndAck(t *testing.T) {
	c := config.DefaultConfig()
	f, w := 10., 2.
	s := &catalog.Snapshot{QuotaPools: map[string]catalog.QuotaPoolInfo{"codex": {FiveHourPct: &f, WeeklyPct: &w, FiveHourResetAt: 12, WeeklyResetAt: 34}}}
	c.WindDown.Enabled = true
	eval := func() State { return Evaluate(c, s, nil) }
	if len(eval().TriggeredPools) != 0 {
		t.Fatal("equal threshold")
	}
	f = 9
	p := eval().TriggeredPools[0]
	if p.ResetAt != 12 || !strings.Contains(p.SubagentPrompt, "codex") || strings.Contains(p.SubagentPrompt, "{{") || p.MainWarning == "" {
		t.Fatal(p)
	}
	w = 1
	c.WindDown.MainWarnEnabled = false
	if eval().TriggeredPools[0].ResetAt != 34 || eval().MainWarning != "" {
		t.Fatal(eval())
	}
	h := t.TempDir()
	for _, tc := range []struct {
		id    string
		reset int64
		fresh bool
	}{{"a", 12, true}, {"a", 12, false}, {"b", 12, true}, {"a", 34, true}} {
		a, err := Load(h)
		if err != nil {
			t.Fatal(err)
		}
		fresh, err := a.Ack(tc.id, "codex", tc.reset)
		if err != nil || fresh != tc.fresh {
			t.Fatal(tc, err)
		}
	}
}
