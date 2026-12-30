package server

import (
	"encoding/json"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	h := t.TempDir()
	dir := filepath.Join(h, "subagent-roster")
	store, err := config.NewStore(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	handler := New(h, dir, "", 18794, store, nil).Handler()
	call := func(method, path, body string, code int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "100.64.0.1:80"
		req.Header.Set("Origin", "http://localhost:3000")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != code || w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
			t.Fatal(path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	var state map[string]json.RawMessage
	if err := json.Unmarshal([]byte(call("GET", "/api/state?refresh=1&complexity=heavy", "", 200)), &state); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"version", "apiPort", "updatedAt", "config", "catalog", "resolved", "resolvedByComplexity", "hiddenModels", "windDown", "subagents"} {
		if state[key] == nil {
			t.Error(key)
		}
	}
	var subs map[string]json.RawMessage
	if err := json.Unmarshal([]byte(call("GET", "/api/subagents", "", 200)), &subs); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"items", "runningCount", "totalCount", "updatedAt"} {
		if subs[key] == nil {
			t.Error("subagents missing", key)
		}
	}
	if err := json.Unmarshal([]byte(call("GET", "/api/subagents?refresh=1", "", 200)), &subs); err != nil {
		t.Fatal(err)
	}
	call("PATCH", "/api/model-card", `{"providerInstanceId":"p","model":"m","tier":"S","bestFor":"audit"}`, 200)
	if store.Get().ModelCardOverrides["p::m"].BestFor != "audit" {
		t.Fatal("missing override")
	}
	call("POST", "/api/model-card", `{"providerInstanceId":"p","model":"m","tier":"X"}`, 400)
	call("POST", "/api/model-card", `{"providerInstanceId":"p","model":"m","reset":true}`, 200)
	if len(store.Get().ModelCardOverrides) != 0 {
		t.Fatal("reset")
	}
	call("PATCH", "/api/model-rule", `{"providerInstanceId":"p","model":"m","visible":false,"allowSubagent":true}`, 200)
	if store.Get().EffectiveModelRule("p", "m").IsRoleAllowed("worker") {
		t.Fatal("gate")
	}
	call("PATCH", "/api/quick", `{"roleId":"worker","roleEnabled":false}`, 200)
	if store.Get().Roles[0].Enabled {
		t.Fatal("quick")
	}
	for _, want := range []string{`"new":true`, `"new":false`} {
		if !strings.Contains(call("POST", "/api/winddown/ack", `{"threadId":"a","pool":"p","resetAt":3}`, 200), want) {
			t.Fatal(want)
		}
	}
	for _, ip := range []string{"8.8.8.8", "100.63.255.255", "100.128.0.1", "169.254.1.1"} {
		if isPrivateOrLocal(ip) {
			t.Error(ip)
		}
	}
	for _, ip := range []string{"::1", "127.0.0.1", "192.168.1.1", "100.127.255.255"} {
		if !isPrivateOrLocal(ip) {
			t.Error(ip)
		}
	}
}
