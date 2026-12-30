package server

import (
	"encoding/json"
	"fmt"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/winddown"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Parumezatizu/t3code-subagent-roster/internal/catalog"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/injector"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/router"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/subagents"
)

type HiddenModelEntry struct {
	ProviderInstanceID string `json:"providerInstanceId"`
	Slug               string `json:"slug"`
	Name               string `json:"name"`
}

type PublicState struct {
	ResolvedByComplexity map[string]map[string]router.ResolveResult `json:"resolvedByComplexity"`
	WindDown             winddown.State                             `json:"windDown"`
	Version              int                                        `json:"version"`
	APIPort              int                                        `json:"apiPort"`
	UpdatedAt            int64                                      `json:"updatedAt"`
	Config               *config.Config                             `json:"config"`
	Catalog              *catalog.Snapshot                          `json:"catalog"`
	Resolved             map[string]router.ResolveResult            `json:"resolved"`
	HiddenModels         []HiddenModelEntry                         `json:"hiddenModels"`
	Subagents            subagents.Snapshot                         `json:"subagents"`
}

type Server struct {
	acks       *winddown.Acks
	ackErr     error
	syncMu     sync.Mutex
	t3Home     string
	pluginDir  string
	bindHost   string
	bindPort   int
	store      *config.Store
	embeddedJS []byte

	mu          sync.RWMutex
	lastCatalog *catalog.Snapshot

	subMu      sync.Mutex
	subCache   subagents.Snapshot
	subCacheAt time.Time
}

func New(t3Home, pluginDir, bindHost string, bindPort int, store *config.Store, embeddedJS []byte) *Server {
	s := &Server{
		t3Home:     t3Home,
		pluginDir:  pluginDir,
		bindHost:   bindHost,
		bindPort:   bindPort,
		store:      store,
		embeddedJS: embeddedJS,
	}
	s.acks, s.ackErr = winddown.Load(t3Home)
	if s.ackErr != nil {
		log.Printf("winddown ack: %v", s.ackErr)
	}
	s.refreshCatalog()
	return s
}

func (s *Server) loadJS() []byte {
	extPath := filepath.Join(s.pluginDir, injector.ScriptFilename)
	if data, err := os.ReadFile(extPath); err == nil && len(data) > 0 {
		return data
	}
	if data, err := os.ReadFile(filepath.Join("web", injector.ScriptFilename)); err == nil && len(data) > 0 {
		return data
	}
	return s.embeddedJS
}

func (s *Server) refreshCatalog() *catalog.Snapshot {
	snap, err := catalog.Load(s.t3Home)
	if err != nil {
		snap = &catalog.Snapshot{Providers: []catalog.ProviderInfo{}}
	}
	s.mu.Lock()
	s.lastCatalog = snap
	s.mu.Unlock()
	return snap
}

func (s *Server) getCatalog() *catalog.Snapshot {
	s.mu.RLock()
	snap := s.lastCatalog
	s.mu.RUnlock()
	if snap == nil {
		return s.refreshCatalog()
	}
	return snap
}

func (s *Server) BuildPublicState(parentProvider, parentModel string) PublicState {
	cfg := s.store.Get()
	snap := s.getCatalog().WithOverrides(cfg)
	all := router.ResolveAllByComplexity(cfg, snap, parentProvider, parentModel)
	wd := winddown.Evaluate(cfg, snap, s.acks.Keys())
	if s.ackErr != nil {
		wd.SubagentMode = "confirm"
	}

	hidden := make([]HiddenModelEntry, 0)
	if cfg.Enabled {
		for _, p := range snap.Providers {
			for _, m := range p.Models {
				rule := cfg.EffectiveModelRule(m.ProviderInstanceID, m.Slug)
				if !rule.Visible {
					hidden = append(hidden, HiddenModelEntry{
						ProviderInstanceID: m.ProviderInstanceID,
						Slug:               m.Slug,
						Name:               m.Name,
					})
				}
			}
		}
	}

	return PublicState{
		Version:   1,
		APIPort:   s.bindPort,
		UpdatedAt: time.Now().UnixMilli(),
		Config:    cfg,
		Catalog:   snap,
		Resolved:  all["standard"], ResolvedByComplexity: all, WindDown: wd,
		HiddenModels: hidden,
		Subagents:    s.getSubagents(false, subagents.DefaultLimit).Compact(subagents.SnapshotLimit),
	}
}

const subagentsCacheTTL = 2500 * time.Millisecond

func (s *Server) getSubagents(force bool, limit int) subagents.Snapshot {
	if limit <= 0 {
		limit = subagents.DefaultLimit
	}
	s.subMu.Lock()
	defer s.subMu.Unlock()
	if !force && !s.subCacheAt.IsZero() && time.Since(s.subCacheAt) < subagentsCacheTTL && limit <= subagents.DefaultLimit {
		return s.subCache
	}
	fetchLimit := limit
	if fetchLimit < subagents.DefaultLimit {
		fetchLimit = subagents.DefaultLimit
	}
	snap := subagents.Load(s.t3Home, fetchLimit)
	s.subCache = snap
	s.subCacheAt = time.Now()
	return snap
}

func (s *Server) SyncClients(includeJS bool) error {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	st := s.BuildPublicState("", "")
	stateBytes, err := json.Marshal(st)
	if err != nil {
		return err
	}
	if includeJS {
		_, err = injector.SyncAll(s.t3Home, s.loadJS(), stateBytes)
		return err
	}
	return injector.SyncStateOnly(s.t3Home, stateBytes)
}

func (s *Server) StartBackgroundSync(interval time.Duration, stopCh <-chan struct{}) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				s.refreshCatalog()
				if err := s.SyncClients(true); err != nil {
					log.Printf("sync clients warning: %v", err)
				}
			}
		}
	}()
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("PATCH /api/model-card", s.handleCard)
	mux.HandleFunc("POST /api/model-card", s.handleCard)
	mux.HandleFunc("POST /api/winddown/ack", s.handleAck)
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/quick", s.handleQuick)
	mux.HandleFunc("/api/model-rule", s.handleModelRule)
	mux.HandleFunc("/api/provider-rule", s.handleProviderRule)
	mux.HandleFunc("GET /api/subagents", s.handleSubagents)
	mux.HandleFunc("/api/resolve", s.handleResolve)
	mux.HandleFunc("/api/reset", s.handleReset)
	return s.withGuardAndCORS(mux)
}

func (s *Server) ListenAndServe() error {
	if err := s.SyncClients(true); err != nil {
		log.Printf("initial client sync warning: %v", err)
	}
	stopCh := make(chan struct{})
	defer close(stopCh)
	s.StartBackgroundSync(15*time.Second, stopCh)

	addr := net.JoinHostPort(s.bindHost, fmt.Sprint(s.bindPort))
	log.Printf("t3-subagent-roster listening on http://%s (t3Home=%s)", addr, s.t3Home)
	return (&http.Server{Addr: addr, Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second}).ListenAndServe()
}

func isPrivateOrLocal(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || (ip.To4() != nil && ip.IsPrivate()) {
		return true
	}
	// Tailscale CGNAT 100.64.0.0/10
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
		return true
	}
	return false
}

func (s *Server) withGuardAndCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isPrivateOrLocal(r.RemoteAddr) {
			http.Error(w, "forbidden: private network only", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if origin != "" {
			u, err := url.Parse(origin)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || (u.Hostname() != "localhost" && !isPrivateOrLocal(u.Hostname())) {
				http.Error(w, "forbidden origin", 403)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "port": s.bindPort})
}

func (s *Server) handleSubagents(w http.ResponseWriter, r *http.Request) {
	force := r.URL.Query().Get("refresh") == "1" || r.URL.Query().Get("refresh") == "true"
	writeJSON(w, http.StatusOK, s.getSubagents(force, subagents.DefaultLimit))
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Query().Get("refresh") == "1" || r.URL.Query().Get("refresh") == "true" {
		s.refreshCatalog()
	}
	parentProvider := r.URL.Query().Get("parentProvider")
	parentModel := r.URL.Query().Get("parentModel")
	st := s.BuildPublicState(parentProvider, parentModel)
	st.Resolved = st.ResolvedByComplexity[router.Complexity(r.URL.Query().Get("complexity"))]
	writeJSON(w, 200, st)
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, s.store.Get())
		return
	}
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	next := *config.DefaultConfig()
	next.Roles = nil
	if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if _, err := s.store.Replace(&next); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.syncState()
	writeJSON(w, http.StatusOK, s.BuildPublicState(r.URL.Query().Get("parentProvider"), r.URL.Query().Get("parentModel")))
}

type quickPatchRequest struct {
	Enabled        *bool                 `json:"enabled,omitempty"`
	GlobalMode     *config.GlobalMode    `json:"globalMode,omitempty"`
	RoleID         string                `json:"roleId,omitempty"`
	RoleEnabled    *bool                 `json:"roleEnabled,omitempty"`
	SelectionMode  *config.SelectionMode `json:"selectionMode,omitempty"`
	Pinned         *config.ModelRef      `json:"pinned,omitempty"`
	ParentProvider string                `json:"parentProvider,omitempty"`
	ParentModel    string                `json:"parentModel,omitempty"`
}

func (s *Server) handleQuick(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req quickPatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	_, err := s.store.Update(func(c *config.Config) error {
		if req.Enabled != nil {
			c.Enabled = *req.Enabled
		}
		if req.GlobalMode != nil {
			c.GlobalMode = *req.GlobalMode
		}
		if req.RoleID != "" {
			for i := range c.Roles {
				if c.Roles[i].ID == req.RoleID {
					if req.RoleEnabled != nil {
						c.Roles[i].Enabled = *req.RoleEnabled
					}
					if req.SelectionMode != nil {
						c.Roles[i].SelectionMode = *req.SelectionMode
					}
					if req.Pinned != nil {
						if req.Pinned.Model == "" {
							c.Roles[i].Pinned = nil
						} else {
							cp := *req.Pinned
							c.Roles[i].Pinned = &cp
						}
					}
					break
				}
			}
		}
		return nil
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.syncState()
	writeJSON(w, http.StatusOK, s.BuildPublicState(req.ParentProvider, req.ParentModel))
}

type modelRulePatchRequest struct {
	ProviderInstanceID string    `json:"providerInstanceId"`
	Model              string    `json:"model"`
	Visible            *bool     `json:"visible,omitempty"`
	AllowSubagent      *bool     `json:"allowSubagent,omitempty"`
	DisabledRoles      *[]string `json:"disabledRoles,omitempty"`
	ToggleRoleID       string    `json:"toggleRoleId,omitempty"`
	ToggleRoleAllowed  *bool     `json:"toggleRoleAllowed,omitempty"`
}

func (s *Server) handleModelRule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req modelRulePatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.ProviderInstanceID == "" || req.Model == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "providerInstanceId and model are required"})
		return
	}
	key := config.ModelKey(req.ProviderInstanceID, req.Model)
	_, err := s.store.Update(func(c *config.Config) error {
		cur, ok := c.ModelRules[key]
		if !ok {
			cur = config.DefaultModelRule()
		}
		if req.Visible != nil {
			cur.Visible = *req.Visible
			if !cur.Visible {
				cur.AllowSubagent = false
			}
		}
		if req.AllowSubagent != nil {

			cur.AllowSubagent = *req.AllowSubagent
		}
		if req.DisabledRoles != nil {
			cur.DisabledRoles = append([]string{}, (*req.DisabledRoles)...)
		}
		if req.ToggleRoleID != "" && req.ToggleRoleAllowed != nil {
			nextDisabled := make([]string, 0, len(cur.DisabledRoles)+1)
			for _, id := range cur.DisabledRoles {
				if id != req.ToggleRoleID {
					nextDisabled = append(nextDisabled, id)
				}
			}
			if !*req.ToggleRoleAllowed {
				nextDisabled = append(nextDisabled, req.ToggleRoleID)
			}
			cur.DisabledRoles = nextDisabled
		}
		c.ModelRules[key] = cur
		return nil
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.syncState()
	writeJSON(w, http.StatusOK, s.BuildPublicState("", ""))
}

type providerRulePatchRequest struct {
	ProviderInstanceID string `json:"providerInstanceId"`
	Visible            *bool  `json:"visible,omitempty"`
	AllowSubagent      *bool  `json:"allowSubagent,omitempty"`
}

func (s *Server) handleProviderRule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req providerRulePatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.ProviderInstanceID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "providerInstanceId is required"})
		return
	}
	_, err := s.store.Update(func(c *config.Config) error {
		cur := c.EffectiveProviderRule(req.ProviderInstanceID)
		if req.Visible != nil {
			cur.Visible = *req.Visible
			if !cur.Visible {
				cur.AllowSubagent = false
			}
		}
		if req.AllowSubagent != nil {

			cur.AllowSubagent = *req.AllowSubagent
		}
		c.ProviderRules[req.ProviderInstanceID] = cur
		return nil
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.syncState()
	writeJSON(w, http.StatusOK, s.BuildPublicState("", ""))
}

func (s *Server) handleResolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req router.ResolveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cfg := s.store.Get()
	snap := s.refreshCatalog()
	if req.Role == "" {
		writeJSON(w, http.StatusOK, router.ResolveAll(cfg, snap, req.ParentProvider, req.ParentModel, req.Complexity))
		return
	}
	writeJSON(w, http.StatusOK, router.Resolve(cfg, snap, req))
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, err := s.store.Replace(config.DefaultConfig()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.syncState()
	writeJSON(w, http.StatusOK, s.BuildPublicState("", ""))
}

func (s *Server) syncState() {
	if err := s.SyncClients(false); err != nil {
		log.Printf("state sync: %v", err)
	}
}
func (s *Server) handleCard(w http.ResponseWriter, r *http.Request) {
	var req struct {
		config.ModelRef
		Tier, BestFor, AvoidFor *string
		Reset                   bool
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.ProviderInstanceID == "" || req.Model == "" {
		http.Error(w, "invalid card", 400)
		return
	}
	if !req.Reset && req.Tier != nil && *req.Tier != "" && *req.Tier != "S" && *req.Tier != "A" && *req.Tier != "B" {
		http.Error(w, "invalid tier", 400)
		return
	}
	key := config.ModelKey(req.ProviderInstanceID, req.Model)
	_, err := s.store.Update(func(c *config.Config) error {
		if req.Reset {
			delete(c.ModelCardOverrides, key)
			return nil
		}
		o := c.ModelCardOverrides[key]
		if req.Tier != nil {
			o.Tier = *req.Tier
		}
		if req.BestFor != nil {
			o.BestFor = *req.BestFor
		}
		if req.AvoidFor != nil {
			o.AvoidFor = *req.AvoidFor
		}
		c.ModelCardOverrides[key] = o
		return nil
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.syncState()
	writeJSON(w, 200, s.BuildPublicState("", ""))
}
func (s *Server) handleAck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ThreadID string `json:"threadId"`
		Pool     string
		ResetAt  int64
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.ThreadID == "" || req.Pool == "" || req.ResetAt < 0 {
		http.Error(w, "invalid ack", 400)
		return
	}
	if s.ackErr != nil {
		http.Error(w, "ack store unavailable", 503)
		return
	}
	fresh, err := s.acks.Ack(req.ThreadID, req.Pool, req.ResetAt)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if fresh {
		s.syncState()
	}
	writeJSON(w, 200, map[string]any{"ok": true, "new": fresh, "ackedKeys": s.acks.Keys()})
}
