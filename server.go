package main

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
)

const sessionCookieName = "ecu_session"

type Server struct {
	app *App
}

func NewServer(app *App) *Server {
	return &Server{app: app}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/auth/status", s.handleAuthStatus)
	mux.HandleFunc("POST /api/login", s.handleLogin)
	mux.HandleFunc("POST /api/logout", s.handleLogout)
	mux.HandleFunc("GET /api/status", s.handleStatus)
	mux.HandleFunc("POST /api/caddy/start", s.handleCaddyStart)
	mux.HandleFunc("POST /api/caddy/stop", s.handleCaddyStop)
	mux.HandleFunc("POST /api/caddy/detect", s.handleCaddyDetect)
	mux.HandleFunc("POST /api/caddy/path", s.handleCaddyPath)
	mux.HandleFunc("GET /api/sites", s.handleGetSites)
	mux.HandleFunc("POST /api/sites", s.handleAddSite)
	mux.HandleFunc("POST /api/sites/preview", s.handlePreviewSite)
	mux.HandleFunc("DELETE /api/sites/{domain}", s.handleDeleteSite)
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/stats", s.handleStats)
	mux.HandleFunc("GET /api/config", s.handleGetConfig)
	mux.HandleFunc("POST /api/config", s.handlePostConfig)
	mux.HandleFunc("POST /api/config/check", s.handleCheckConfig)
	mux.HandleFunc("GET /api/reference", s.handleReference)
	mux.HandleFunc("GET /api/snapshots", s.handleListSnapshots)
	mux.HandleFunc("POST /api/snapshots", s.handleCreateSnapshot)
	mux.HandleFunc("POST /api/snapshots/{id}/restore", s.handleRestoreSnapshot)
	mux.HandleFunc("GET /api/logs", s.handleGetLogs)
	mux.HandleFunc("GET /api/logs/export", s.handleExportLogs)
	mux.HandleFunc("GET /api/access-logs", s.handleAccessLogs)
	mux.HandleFunc("GET /api/certs", s.handleGetCerts)
	mux.HandleFunc("GET /api/certs/export", s.handleExportCert)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("POST /api/settings", s.handleUpdateSettings)
	mux.HandleFunc("POST /api/app/quit", s.handleAppQuit)

	webSub, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	fileSrv := http.FileServer(http.FS(webSub))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			b, err := webFS.ReadFile("web/index.html")
			if err != nil {
				http.Error(w, "index.html missing", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(b)
			return
		}
		fileSrv.ServeHTTP(w, r)
	})

	return s.securityHeaders(s.hostOriginGuard(s.authGuard(mux)))
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func hostOnly(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	h = strings.TrimPrefix(h, "[")
	if i := strings.IndexByte(h, ']'); i >= 0 {
		return h[:i]
	}
	if i := strings.IndexByte(h, ':'); i >= 0 {
		return h[:i]
	}
	return h
}

func (s *Server) allowedHosts() map[string]bool {
	allowed := map[string]bool{"127.0.0.1": true, "localhost": true, "::1": true}
	cfgHost := hostOnly(s.app.cfg.ListenAddr)
	if cfgHost != "" && cfgHost != "0.0.0.0" && cfgHost != ":" {
		allowed[cfgHost] = true
	}
	return allowed
}

// hostOriginGuard 防 DNS rebinding 与跨站表单提交。
func (s *Server) hostOriginGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed := s.allowedHosts()
		if !allowed[hostOnly(r.Host)] {
			http.Error(w, "Host not allowed", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			origin := r.Header.Get("Origin")
			if origin != "" {
				oh := hostOnly(strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://"))
				if !allowed[oh] {
					http.Error(w, "Origin not allowed", http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) sessionFrom(r *http.Request) (*Session, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, false
	}
	return s.app.store.GetSession(c.Value)
}

// authGuard 保护所有非公开 API；写操作额外校验 CSRF Token。
// 本机桌面模式不要求登录，但仍校验 CSRF，防止恶意网页跨站调用本机接口。
func (s *Server) authGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") ||
			r.URL.Path == "/api/auth/status" || r.URL.Path == "/api/login" {
			next.ServeHTTP(w, r)
			return
		}
		csrfToken := s.app.publicCSRF
		if s.app.cfg.AuthRequired {
			sess, ok := s.sessionFrom(r)
			if !ok {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "需要登录"})
				return
			}
			csrfToken = sess.CSRF
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			if r.Header.Get("X-CSRF-Token") != csrfToken {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "CSRF 校验失败"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
