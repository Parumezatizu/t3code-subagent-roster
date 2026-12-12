package winddown

import (
	"encoding/json"
	"fmt"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/catalog"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/injector"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type TriggeredPool struct {
	catalog.QuotaPoolInfo
	Pool           string `json:"pool"`
	SubagentPrompt string `json:"subagentPrompt"`
	MainWarning    string `json:"mainWarning"`
}
type State struct {
	Enabled          bool            `json:"enabled"`
	SubagentMode     string          `json:"subagentMode"`
	TriggeredPools   []TriggeredPool `json:"triggeredPools"`
	MainWarning      string          `json:"mainWarning"`
	AckedKeys        map[string]bool `json:"ackedKeys"`
	SteerInstruction string          `json:"steerInstruction,omitempty"`
}

func Below(p *float64, limit float64) bool { return p != nil && *p < limit }
func Triggered(w config.WindDownConfig, five, week *float64) bool {
	return w.Enabled && (Below(five, w.FiveHourThresholdPct) || Below(week, w.WeeklyThresholdPct))
}
func pct(v *float64) string {
	if v == nil {
		return "不明"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}
func Evaluate(c *config.Config, s *catalog.Snapshot, acked map[string]bool) State {
	w := c.WindDown
	if !c.Enabled {
		return State{Enabled: false, SubagentMode: w.SubagentMode, TriggeredPools: []TriggeredPool{}, AckedKeys: acked}
	}
	out := State{Enabled: w.Enabled, SubagentMode: w.SubagentMode, TriggeredPools: []TriggeredPool{}, AckedKeys: acked}
	for k, p := range s.QuotaPools {
		if !Triggered(w, p.FiveHourPct, p.WeeklyPct) {
			continue
		}
		// A low weekly window remains limiting across five-hour resets.
		if p.FiveHourResetAt != 0 || p.WeeklyResetAt != 0 || p.MonthlyPct != nil {
			p.ResetAt = p.FiveHourResetAt
			if Below(p.WeeklyPct, w.WeeklyThresholdPct) {
				p.ResetAt = p.WeeklyResetAt
			}
		}
		reset := "不明"
		if p.ResetAt > 0 {
			reset = time.UnixMilli(p.ResetAt).Format(time.RFC3339)
		}
		r := strings.NewReplacer("{{provider}}", k, "{{5h}}", pct(p.FiveHourPct), "{{1w}}", pct(p.WeeklyPct), "{{resetAt}}", reset)
		t := TriggeredPool{QuotaPoolInfo: p, Pool: k, SubagentPrompt: r.Replace(w.SubagentPromptTemplate)}
		if w.MainWarnEnabled {
			t.MainWarning = r.Replace(w.MainWarningTemplate)
		}
		out.TriggeredPools = append(out.TriggeredPools, t)
	}
	sort.Slice(out.TriggeredPools, func(i, j int) bool { return out.TriggeredPools[i].Pool < out.TriggeredPools[j].Pool })
	var warnings []string
	for _, p := range out.TriggeredPools {
		if p.MainWarning != "" {
			warnings = append(warnings, p.MainWarning)
		}
	}
	out.MainWarning = strings.Join(warnings, "\n")
	if len(out.TriggeredPools) > 0 {
		out.SteerInstruction = "対象プールの稼働中の子スレッドのみ、ackedKeys に threadId:pool:resetAt がなければ subagentPrompt を steer し、成功後に /api/winddown/ack へ記録。メインは警告のみ。"
		if w.SubagentMode == "confirm" {
			out.SteerInstruction = "送信前にユーザーの確認が必要です。" + out.SteerInstruction
		}
	}
	return out
}

type Acks struct {
	mu   sync.Mutex
	path string
	keys map[string]bool
}

func Load(home string) (*Acks, error) {
	a := &Acks{path: filepath.Join(home, "subagent-roster", "winddown-ack.json"), keys: map[string]bool{}}
	b, err := os.ReadFile(a.path)
	if os.IsNotExist(err) {
		return a, nil
	}
	if err != nil {
		return a, err
	}
	err = json.Unmarshal(b, &a.keys)
	if a.keys == nil {
		a.keys = map[string]bool{}
	}
	return a, err
}
func (a *Acks) Keys() map[string]bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := map[string]bool{}
	for k, v := range a.keys {
		if v {
			out[k] = true
		}
	}
	return out
}
func (a *Acks) Ack(thread, pool string, reset int64) (bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	key := fmt.Sprintf("%s:%s:%d", thread, pool, reset)
	if a.keys[key] {
		return false, nil
	}
	a.keys[key] = true
	data, err := json.Marshal(a.keys)
	if err == nil {
		err = injector.WriteAtomic(a.path, data, 0600)
	}
	if err != nil {
		delete(a.keys, key)
		return false, err
	}
	return true, nil
}
