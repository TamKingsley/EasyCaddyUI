package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// fakeCaddyAdmin 模拟 Caddy Admin API，供 applyCaddyfile / 回滚 / 重命名等处理器测试使用。
type fakeCaddyAdmin struct {
	mu          sync.Mutex
	config      json.RawMessage
	adaptResult json.RawMessage
	adaptErr    error
	adaptCalls  int
	loadCalls   int
	lastLoad    json.RawMessage
	stopErr     bool
}

func (f *fakeCaddyAdmin) start(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/config/", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Method == http.MethodGet {
			if len(f.config) == 0 {
				_, _ = w.Write([]byte(`{}`))
				return
			}
			_, _ = w.Write(f.config)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/adapt", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.adaptCalls++
		if f.adaptErr != nil {
			http.Error(w, f.adaptErr.Error(), http.StatusBadRequest)
			return
		}
		res := f.adaptResult
		if len(res) == 0 {
			res = json.RawMessage(`{}`)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"result": res})
	})
	mux.HandleFunc("/load", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.loadCalls++
		f.lastLoad = append(json.RawMessage(nil), body...)
		if json.Valid(body) {
			f.config = append(json.RawMessage(nil), body...)
		}
		f.mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/stop", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.stopErr {
			http.Error(w, "stop failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func newTestAppServer(t *testing.T, adminURL string) (*Server, *App) {
	t.Helper()
	cfg := &Config{
		DataDir:    t.TempDir(),
		AdminURL:   adminURL,
		ListenAddr: "127.0.0.1:8090",
		Mode:       "local",
		Executable: "easycaddyui.exe",
		ExeDir:     t.TempDir(),
	}
	store, err := NewStore(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{cfg: cfg, store: store, caddy: NewCaddyManager(cfg, store), publicCSRF: "test-csrf"}
	app.srv = NewServer(app)
	return app.srv, app
}

func proxyJSON(domain, upstream string) json.RawMessage {
	return json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[{"match":[{"host":["` + domain + `"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"` + upstream + `"}]}]}]}}}}}`)
}
