package subagents

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultLimit   = 100
	SnapshotLimit  = 40
	DefaultTimeout = 3 * time.Second
)

type Item struct {
	SubagentID         string `json:"subagentId"`
	ThreadID           string `json:"threadId"`
	ParentTitle        string `json:"parentTitle"`
	ChildThreadID      string `json:"childThreadId"`
	Title              string `json:"title"`
	Provider           string `json:"provider"`
	ProviderInstanceID string `json:"providerInstanceId"`
	Model              string `json:"model"`
	Origin             string `json:"origin"`
	Status             string `json:"status"`
	StartedAt          string `json:"startedAt,omitempty"`
	CompletedAt        string `json:"completedAt,omitempty"`
	UpdatedAt          string `json:"updatedAt,omitempty"`
	ResultPreview      string `json:"resultPreview,omitempty"`
}

type Group struct {
	ThreadID     string `json:"threadId"`
	ParentTitle  string `json:"parentTitle"`
	RunningCount int    `json:"runningCount"`
	Items        []Item `json:"items"`
}

type Snapshot struct {
	EnvironmentID string  `json:"environmentId"`
	UpdatedAt     int64   `json:"updatedAt"`
	RunningCount  int     `json:"runningCount"`
	TotalCount    int     `json:"totalCount"`
	Items         []Item  `json:"items"`
	Groups        []Group `json:"groups,omitempty"`
	Error         string  `json:"error,omitempty"`
}

type queryResult struct {
	TotalCount   int    `json:"totalCount"`
	RunningCount int    `json:"runningCount"`
	Items        []Item `json:"items"`
	Error        string `json:"error"`
}

const pyQueryScript = `
import json, os, re, sqlite3, sys
from urllib.parse import quote

db_path = sys.argv[1]
limit = int(sys.argv[2]) if len(sys.argv) > 2 else 100
max_preview = 240

def clean_preview(val):
    if val is None:
        return ""
    if isinstance(val, dict):
        for k in ("message", "summary", "text", "error"):
            if isinstance(val.get(k), str) and val[k].strip():
                val = val[k]
                break
        else:
            val = json.dumps(val, ensure_ascii=False)
    elif not isinstance(val, str):
        val = str(val)
    text = re.sub(r"\s+", " ", val).strip()
    if len(text) > max_preview:
        return text[:max_preview - 1] + "…"
    return text

conn = None
try:
    uri = f"file:{quote(db_path, safe='/')}?mode=ro"
    conn = sqlite3.connect(uri, uri=True, timeout=1.0)
    conn.execute("PRAGMA busy_timeout=1000")
    cur = conn.cursor()

    cur.execute("SELECT name FROM sqlite_master WHERE type='table'")
    tables = {r[0] for r in cur.fetchall()}
    if "orchestration_v2_projection_subagents" not in tables:
        print(json.dumps({"totalCount": 0, "runningCount": 0, "items": [], "error": "subagents table not found"}))
        sys.exit(0)

    has_pt = "projection_threads" in tables
    has_ovt = "orchestration_v2_projection_threads" in tables

    cur.execute("SELECT status, COUNT(*) FROM orchestration_v2_projection_subagents GROUP BY status")
    total_count = 0
    running_count = 0
    for st, cnt in cur.fetchall():
        total_count += int(cnt or 0)
        if str(st or "").strip().lower() in ("running", "starting", "queued", "preparing"):
            running_count += int(cnt or 0)

    joins = []
    title_exprs = []
    if has_pt:
        joins.append("LEFT JOIN projection_threads pt ON pt.thread_id = s.thread_id")
        title_exprs.append("NULLIF(TRIM(pt.title), '')")
    if has_ovt:
        joins.append("LEFT JOIN orchestration_v2_projection_threads ovt ON ovt.thread_id = s.thread_id")
        title_exprs.append("NULLIF(TRIM(ovt.title), '')")

    parent_title_sql = f"COALESCE({', '.join(title_exprs)}, '')" if title_exprs else "''"
    join_sql = " ".join(joins)

    sql = f"""
        SELECT
            s.subagent_id,
            s.thread_id,
            {parent_title_sql} AS parent_title,
            COALESCE(s.child_thread_id, ''),
            COALESCE(s.provider, ''),
            COALESCE(s.provider_instance_id, ''),
            COALESCE(s.origin, ''),
            COALESCE(s.status, ''),
            COALESCE(s.started_at, ''),
            COALESCE(s.completed_at, ''),
            COALESCE(s.updated_at, ''),
            COALESCE(s.payload_json, '')
        FROM orchestration_v2_projection_subagents s
        {join_sql}
        ORDER BY
            CASE WHEN LOWER(COALESCE(s.status, '')) IN ('running', 'starting', 'queued', 'preparing') THEN 0 ELSE 1 END,
            COALESCE(NULLIF(s.updated_at, ''), NULLIF(s.completed_at, ''), NULLIF(s.started_at, ''), '') DESC
        LIMIT ?
    """
    cur.execute(sql, (limit,))
    items = []
    for row in cur.fetchall():
        (subagent_id, thread_id, parent_title, child_thread_id, provider,
         provider_instance_id, origin, status, started_at, completed_at,
         updated_at, payload_raw) = row
        title = ""
        model = ""
        result_preview = ""
        if payload_raw:
            try:
                payload = json.loads(payload_raw)
                if isinstance(payload, dict):
                    t = payload.get("title")
                    if isinstance(t, str) and t.strip():
                        title = t.strip()
                    m = payload.get("model")
                    if isinstance(m, str) and m.strip():
                        model = m.strip()
                    elif isinstance(payload.get("modelSelection"), dict):
                        ms = payload["modelSelection"].get("model")
                        if isinstance(ms, str) and ms.strip():
                            model = ms.strip()
                    if not provider_instance_id and isinstance(payload.get("providerInstanceId"), str):
                        provider_instance_id = payload["providerInstanceId"].strip()
                    if not provider and isinstance(payload.get("driver"), str):
                        provider = payload["driver"].strip()
                    res = payload.get("result")
                    if res is None:
                        res = payload.get("error")
                    result_preview = clean_preview(res)
            except Exception:
                pass
        items.append({
            "subagentId": subagent_id or "",
            "threadId": thread_id or "",
            "parentTitle": parent_title or "",
            "childThreadId": child_thread_id or "",
            "title": title,
            "provider": provider or "",
            "providerInstanceId": provider_instance_id or "",
            "model": model,
            "origin": origin or "",
            "status": (status or "").strip().lower(),
            "startedAt": started_at or "",
            "completedAt": completed_at or "",
            "updatedAt": updated_at or "",
            "resultPreview": result_preview,
        })

    print(json.dumps({
        "totalCount": total_count,
        "runningCount": running_count,
        "items": items,
        "error": "",
    }, ensure_ascii=False))
except Exception as e:
    print(json.dumps({
        "totalCount": 0,
        "runningCount": 0,
        "items": [],
        "error": str(e),
    }, ensure_ascii=False))
finally:
    if conn is not None:
        try:
            conn.close()
        except Exception:
            pass
`

// ReadEnvironmentID reads <t3Home>/userdata/environment-id if available.
func ReadEnvironmentID(t3Home string) string {
	p := filepath.Join(t3Home, "userdata", "environment-id")
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// GroupByParent groups items by their parent threadId while preserving order.
func GroupByParent(items []Item) []Group {
	if len(items) == 0 {
		return []Group{}
	}
	index := make(map[string]int)
	groups := make([]Group, 0)
	for _, item := range items {
		tid := item.ThreadID
		idx, ok := index[tid]
		if !ok {
			idx = len(groups)
			index[tid] = idx
			groups = append(groups, Group{
				ThreadID:    tid,
				ParentTitle: item.ParentTitle,
				Items:       []Item{},
			})
		}
		if groups[idx].ParentTitle == "" && item.ParentTitle != "" {
			groups[idx].ParentTitle = item.ParentTitle
		}
		if isRunningStatus(item.Status) {
			groups[idx].RunningCount++
		}
		groups[idx].Items = append(groups[idx].Items, item)
	}
	return groups
}

func isRunningStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "running", "starting", "queued", "preparing":
		return true
	default:
		return false
	}
}

// Compact returns a lightweight copy suitable for PublicState snapshots.
func (s Snapshot) Compact(limit int) Snapshot {
	items := s.Items
	if items == nil {
		items = []Item{}
	}
	if limit > 0 && len(items) > limit {
		cp := make([]Item, limit)
		copy(cp, items[:limit])
		items = cp
	}
	return Snapshot{
		EnvironmentID: s.EnvironmentID,
		UpdatedAt:     s.UpdatedAt,
		RunningCount:  s.RunningCount,
		TotalCount:    s.TotalCount,
		Items:         items,
		Error:         s.Error,
	}
}

// Load queries <t3Home>/userdata/statev2.sqlite read-only via python3 sqlite3.
// It never returns a fatal error for missing DB, locked DB, or missing python3;
// instead it populates Snapshot.Error and returns an empty Items slice.
func Load(t3Home string, limit int) Snapshot {
	if limit <= 0 {
		limit = DefaultLimit
	}
	dbPath := filepath.Join(t3Home, "userdata", "statev2.sqlite")
	return LoadFromPath(dbPath, ReadEnvironmentID(t3Home), limit, DefaultTimeout)
}

// LoadFromPath queries the given SQLite DB path read-only via python3 sqlite3.
func LoadFromPath(dbPath, environmentID string, limit int, timeout time.Duration) Snapshot {
	if limit <= 0 {
		limit = DefaultLimit
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	snap := Snapshot{
		EnvironmentID: environmentID,
		UpdatedAt:     time.Now().UnixMilli(),
		Items:         []Item{},
		Groups:        []Group{},
	}

	if _, err := os.Stat(dbPath); err != nil {
		if os.IsNotExist(err) {
			snap.Error = "statev2.sqlite not found"
		} else {
			snap.Error = fmt.Sprintf("stat statev2.sqlite: %v", err)
		}
		return snap
	}

	pyPath, err := exec.LookPath("python3")
	if err != nil {
		snap.Error = "python3 not found"
		return snap
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, pyPath, "-c", pyQueryScript, dbPath, fmt.Sprint(limit))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		snap.Error = "sqlite query timed out"
		return snap
	}
	if stdout.Len() == 0 {
		if runErr != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = runErr.Error()
			}
			snap.Error = msg
		} else {
			snap.Error = "empty query response"
		}
		return snap
	}

	var qr queryResult
	if err := json.Unmarshal(stdout.Bytes(), &qr); err != nil {
		snap.Error = fmt.Sprintf("decode query output: %v", err)
		return snap
	}
	if qr.Items == nil {
		qr.Items = []Item{}
	}
	snap.TotalCount = qr.TotalCount
	snap.RunningCount = qr.RunningCount
	snap.Items = qr.Items
	snap.Groups = GroupByParent(qr.Items)
	snap.Error = qr.Error
	return snap
}
