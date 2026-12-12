package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/winddown"
	"io"
	"os"
	"strings"

	"github.com/Parumezatizu/t3code-subagent-roster/internal/catalog"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/router"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// ServeStdio runs a lightweight JSON-RPC 2.0 MCP server over stdin/stdout.
// Every call reloads config + catalog + quota snapshot directly from disk so it always reflects UI changes immediately.
func ServeStdio(t3Home, configPath string) error {
	reader := bufio.NewReaderSize(os.Stdin, 1024*1024)
	enc := json.NewEncoder(os.Stdout)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				return err
			}
			if len(line) == 0 {
				return nil
			}
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			if err := enc.Encode(rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "parse error"}}); err != nil {
				return err
			}
			continue
		}
		// Notifications have no id
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}

		resp := handleRPC(t3Home, configPath, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
}

func handleRPC(t3Home, configPath string, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "t3-subagent-roster",
					"version": "0.1.0",
				},
			},
		}
	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": toolDefinitions(),
			},
		}
	case "tools/call":
		var params toolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "invalid params: " + err.Error()},
			}
		}
		res, err := executeTool(t3Home, configPath, params.Name, params.Arguments)
		if err != nil {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"isError": true,
					"content": []map[string]any{{"type": "text", "text": err.Error()}},
				},
			}
		}
		pretty, _ := json.MarshalIndent(res, "", "  ")
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(pretty)}},
			},
		}
	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)},
		}
	}
}

func toolDefinitions() []map[string]any {
	level := map[string]any{"type": "string", "enum": []string{"light", "standard", "heavy"}}
	return []map[string]any{
		{"name": "roster_check_winddown", "description": "Check quota pools and wind-down prompts for active child threads. Main threads receive warnings only.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{}}},
		{
			"name":        "roster_get_policy",
			"description": "Get the user's current Subagent Roster policy (global mode, concurrency limit, enabled roles, and currently auto-resolved model for each role). Call before delegating subagents to follow user preferences without guessing models.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"complexity":      level,
					"parent_provider": map[string]any{"type": "string", "description": "Optional current parent providerInstanceId (e.g. antigravity, codex)"},
					"parent_model":    map[string]any{"type": "string", "description": "Optional current parent model slug (used for cross-family auditor routing)"},
				},
			},
		},
		{
			"name":        "roster_resolve",
			"description": "Resolve delegate_task model guidance for a subagent role. In Auto mode (selectionFreedom='flexible_pool'), returns both the top recommended target AND a diverse multi-tier candidatePool (with bestFor/avoidFor cards & live quota) so you can flexibly pick or fall back across candidates based on task needs and parallel load.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"role":            map[string]any{"type": "string", "description": "Role ID or Japanese name (e.g. worker, auditor, researcher, architect, tester, ワーカー, 監査役, 調査役)"},
					"complexity":      level,
					"parent_provider": map[string]any{"type": "string", "description": "Current parent providerInstanceId"},
					"parent_model":    map[string]any{"type": "string", "description": "Current parent model slug (enables cross-family selection for roles like auditor)"},
					"task_hint":       map[string]any{"type": "string", "description": "Optional short description of the delegated task"},
				},
				"required": []string{"role"},
			},
		},
		{
			"name":        "roster_list_models",
			"description": "List models permitted for subagent execution after applying the user's 3-stage model gate (T3 visible -> allowSubagent -> role allowed).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tier": map[string]any{"type": "string", "enum": []string{"S", "A", "B"}},
					"role": map[string]any{"type": "string", "description": "Optional role ID to filter permitted models for that specific role"},
				},
			},
		},
	}
}

func strArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	if v, ok := args[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func executeTool(t3Home, configPath, name string, args map[string]any) (any, error) {
	store, err := config.NewStore(configPath)
	if err != nil {
		return nil, err
	}
	cfg := store.Get()
	snap, err := catalog.Load(t3Home)
	if err != nil {
		return nil, err
	}

	level := strArg(args, "complexity")
	if level != "" && router.Complexity(level) != level {
		return nil, fmt.Errorf("invalid complexity")
	}
	switch name {
	case "roster_check_winddown", "roster_get_policy":
		a, err := winddown.Load(t3Home)
		if err != nil {
			return nil, err
		}
		wd := winddown.Evaluate(cfg, snap, a.Keys())
		if name == "roster_check_winddown" {
			return struct {
				PluginEnabled bool `json:"pluginEnabled"`
				winddown.State
				QuotaPools map[string]catalog.QuotaPoolInfo `json:"quotaPools"`
			}{cfg.Enabled, wd, snap.QuotaPools}, nil
		}
		pp := strArg(args, "parent_provider")
		pm := strArg(args, "parent_model")
		return map[string]any{
			"pluginEnabled":  cfg.Enabled,
			"globalMode":     cfg.GlobalMode,
			"maxConcurrent":  cfg.MaxConcurrent,
			"allowRecursive": cfg.AllowRecursive,
			"quotaConnected": snap.QuotaOK,
			"roles":          router.ResolveAll(cfg, snap, pp, pm, level),
			"windDown":       wd,
		}, nil

	case "roster_resolve":
		role := strArg(args, "role")
		if role == "" {
			return nil, fmt.Errorf("role is required")
		}
		res := router.Resolve(cfg, snap, router.ResolveRequest{
			Role: role, Complexity: level,
			ParentProvider: strArg(args, "parent_provider"),
			ParentModel:    strArg(args, "parent_model"),
			TaskHint:       strArg(args, "task_hint"),
		})
		return res, nil

	case "roster_list_models":
		roleFilter := strArg(args, "role")
		tier := strArg(args, "tier")
		if roleFilter != "" {
			role := router.FindRole(cfg, roleFilter)
			if role == nil {
				return nil, fmt.Errorf("unknown role")
			}
			roleFilter = role.ID
		}
		type modelRow struct {
			catalog.ModelProfile
			QuotaSource        string   `json:"quotaSource"`
			QuotaFiveHourPct   *float64 `json:"quotaFiveHourPct"`
			QuotaWeeklyPct     *float64 `json:"quotaWeeklyPct"`
			ProviderInstanceID string   `json:"providerInstanceId"`
			ProviderName       string   `json:"providerName"`
			Model              string   `json:"model"`
			ModelName          string   `json:"modelName"`
			QuotaRemainingPct  *float64 `json:"quotaRemainingPct,omitempty"`
		}
		rows := []modelRow{}
		for _, p := range snap.Providers {
			if !p.Ready {
				continue
			}
			for _, m := range p.Models {
				rule := cfg.EffectiveModelRule(m.ProviderInstanceID, m.Slug)
				if !rule.Visible || !rule.AllowSubagent {
					continue
				}
				allowed := false
				for _, role := range cfg.Roles {
					if (roleFilter == "" || roleFilter == role.ID) && role.Enabled && rule.IsRoleAllowed(role.ID) {
						allowed = true
						break
					}
				}
				if !allowed {
					continue
				}
				m = catalog.ApplyOverride(m, cfg)
				if tier != "" && m.Profile.Tier != tier {
					continue
				}
				rows = append(rows, modelRow{
					ModelProfile:       m.Profile,
					QuotaSource:        m.QuotaSource,
					QuotaFiveHourPct:   m.QuotaFiveHourPct,
					QuotaWeeklyPct:     m.QuotaWeeklyPct,
					ProviderInstanceID: m.ProviderInstanceID,
					ProviderName:       m.ProviderName,
					Model:              m.Slug,
					ModelName:          m.Name,
					QuotaRemainingPct:  m.QuotaRemainingPct,
				})
			}
		}
		return map[string]any{"count": len(rows), "models": rows}, nil

	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}
