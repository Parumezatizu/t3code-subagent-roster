package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTools(t *testing.T) {
	h := t.TempDir()
	path := filepath.Join(h, "config.json")
	if err := os.Mkdir(filepath.Join(h, "caches"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h, "caches/p.json"), []byte(`{"instanceId":"p","enabled":true,"installed":true,"status":"ready","models":[{"slug":"claude-opus"},{"slug":"deepseek-flash"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if len(toolDefinitions()) != 4 {
		t.Fatal("tool count")
	}
	for name, want := range map[string]string{"roster_get_policy": `"windDown"`, "roster_resolve": `"tier":"B"`, "roster_list_models": `"count":1`, "roster_check_winddown": `"quotaPools"`} {
		res, err := executeTool(h, path, name, map[string]any{"role": "worker", "tier": "S", "complexity": "light"})
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(res)
		if err != nil || !strings.Contains(string(data), want) {
			t.Fatal(name, string(data), err)
		}
	}
	resp := handleRPC(h, path, rpcRequest{Method: "tools/call", ID: json.RawMessage("1"), Params: json.RawMessage(`{"name":"roster_resolve","arguments":{}}`)})
	if resp.Result.(map[string]any)["isError"] != true {
		t.Fatal(resp)
	}
}
