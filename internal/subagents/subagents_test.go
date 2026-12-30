package subagents

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func createTestDB(t *testing.T, t3Home string) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	userData := filepath.Join(t3Home, "userdata")
	if err := os.MkdirAll(userData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(userData, "environment-id"), []byte("env-test-123\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(userData, "statev2.sqlite")
	script := `
import json, sqlite3, sys
conn = sqlite3.connect(sys.argv[1])
cur = conn.cursor()
cur.execute("CREATE TABLE projection_threads (thread_id TEXT PRIMARY KEY, title TEXT)")
cur.execute("CREATE TABLE orchestration_v2_projection_threads (thread_id TEXT PRIMARY KEY, title TEXT)")
cur.execute("""
CREATE TABLE orchestration_v2_projection_subagents (
    subagent_id TEXT PRIMARY KEY,
    thread_id TEXT,
    child_thread_id TEXT,
    provider TEXT,
    provider_instance_id TEXT,
    origin TEXT,
    status TEXT,
    started_at TEXT,
    completed_at TEXT,
    updated_at TEXT,
    payload_json TEXT
)
""")
cur.execute("INSERT INTO projection_threads VALUES (?, ?)", ("parent-1", "Main Feature Work"))
cur.execute("INSERT INTO orchestration_v2_projection_threads VALUES (?, ?)", ("parent-2", "Fallback OV Title"))

rows = [
    ("sub-1", "parent-1", "child-1", "pi", "pi", "app_owned", "running",
     "2026-12-21T10:00:00Z", "", "2026-12-21T10:05:00Z",
     json.dumps({"title": "Implement API", "model": "gemini-web-local/gemini-helium-task", "result": None})),
    ("sub-2", "parent-1", "child-2", "pi", "pi", "app_owned", "completed",
     "2026-12-21T09:00:00Z", "2026-12-21T09:10:00Z", "2026-12-21T09:10:00Z",
     json.dumps({"title": "Write Tests", "modelSelection": {"model": "gemini-web-local/gemini-carbon-task"}, "result": "All tests passed\nwith zero errors."})),
    ("sub-3", "parent-2", "child-3", "codex", "codex", "app_owned", "failed",
     "2026-12-21T08:00:00Z", "2026-12-21T08:02:00Z", "2026-12-21T08:02:00Z",
     json.dumps({"title": "Audit PR", "model": "gpt-5", "error": "timeout reached"})),
]
cur.executemany("INSERT INTO orchestration_v2_projection_subagents VALUES (?,?,?,?,?,?,?,?,?,?,?)", rows)
conn.commit()
conn.close()
`
	cmd := exec.Command("python3", "-c", script, dbPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("createTestDB failed: %v: %s", err, string(out))
	}
}

func TestLoadNormalAndGrouping(t *testing.T) {
	h := t.TempDir()
	createTestDB(t, h)

	snap := Load(h, DefaultLimit)
	if snap.Error != "" {
		t.Fatalf("unexpected error: %s", snap.Error)
	}
	if snap.EnvironmentID != "env-test-123" {
		t.Fatalf("got environmentId %q, want %q", snap.EnvironmentID, "env-test-123")
	}
	if snap.TotalCount != 3 {
		t.Fatalf("got totalCount %d, want 3", snap.TotalCount)
	}
	if snap.RunningCount != 1 {
		t.Fatalf("got runningCount %d, want 1", snap.RunningCount)
	}
	if len(snap.Items) != 3 {
		t.Fatalf("got %d items, want 3", len(snap.Items))
	}
	// Running item must come first.
	if snap.Items[0].SubagentID != "sub-1" || snap.Items[0].Status != "running" {
		t.Fatalf("expected running sub-1 first, got %+v", snap.Items[0])
	}
	if snap.Items[0].ParentTitle != "Main Feature Work" {
		t.Fatalf("unexpected parent title: %q", snap.Items[0].ParentTitle)
	}
	if snap.Items[1].Model != "gemini-web-local/gemini-carbon-task" {
		t.Fatalf("expected modelSelection fallback, got %q", snap.Items[1].Model)
	}
	if !strings.Contains(snap.Items[1].ResultPreview, "All tests passed with zero errors.") {
		t.Fatalf("unexpected resultPreview: %q", snap.Items[1].ResultPreview)
	}
	if snap.Items[2].ParentTitle != "Fallback OV Title" {
		t.Fatalf("expected orchestration_v2_projection_threads title fallback, got %q", snap.Items[2].ParentTitle)
	}
	if snap.Items[2].ResultPreview != "timeout reached" {
		t.Fatalf("expected error preview fallback, got %q", snap.Items[2].ResultPreview)
	}

	if len(snap.Groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(snap.Groups))
	}
	if snap.Groups[0].ThreadID != "parent-1" || snap.Groups[0].RunningCount != 1 || len(snap.Groups[0].Items) != 2 {
		t.Fatalf("unexpected first group: %+v", snap.Groups[0])
	}
	if snap.Groups[1].ThreadID != "parent-2" || snap.Groups[1].RunningCount != 0 || len(snap.Groups[1].Items) != 1 {
		t.Fatalf("unexpected second group: %+v", snap.Groups[1])
	}

	compact := snap.Compact(1)
	if len(compact.Items) != 1 || len(compact.Groups) != 0 {
		t.Fatalf("unexpected compact snapshot: items=%d groups=%d", len(compact.Items), len(compact.Groups))
	}
	if compact.TotalCount != 3 || compact.RunningCount != 1 {
		t.Fatalf("compact should preserve counts: %+v", compact)
	}
}

func TestLoadMissingDB(t *testing.T) {
	h := t.TempDir()
	snap := Load(h, DefaultLimit)
	if snap.Error == "" {
		t.Fatal("expected error for missing db")
	}
	if len(snap.Items) != 0 || snap.TotalCount != 0 || snap.RunningCount != 0 {
		t.Fatalf("expected empty snapshot on missing db, got %+v", snap)
	}
	if snap.EnvironmentID != "" {
		t.Fatalf("expected empty environmentId, got %q", snap.EnvironmentID)
	}
}

func TestLoadMissingTable(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	dbPath := filepath.Join(t.TempDir(), "empty.sqlite")
	cmd := exec.Command("python3", "-c", "import sqlite3,sys; c=sqlite3.connect(sys.argv[1]); c.execute('CREATE TABLE other (id TEXT)'); c.close()", dbPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("setup failed: %v: %s", err, string(out))
	}
	snap := LoadFromPath(dbPath, "env-empty", 10, 3*time.Second)
	if snap.Error == "" {
		t.Fatal("expected error for missing table")
	}
	if len(snap.Items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(snap.Items))
	}
}
