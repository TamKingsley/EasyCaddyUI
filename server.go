package main

import (
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"strings"
)

const sessionCookieName = "ecu_session"

type Server struct {
	app   *App
	login *loginLimiter
}

func NewServer(app *App) *Server {
	return &Server{app: app, login: newLoginLimiter()}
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
	mux.HandleFunc("GET /api/export/caddyfile", s.handleExportCaddyfile)
	mux.HandleFunc("GET /api/export/bundle", s.handleExportBundle)
	mux.HandleFunc("POST /api/import/caddyfile", s.handleImportCaddyfile)
	mux.HandleFunc("POST /api/import/bundle", s.handleImportBundle)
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
		// 前端脚本全部为外部静态文件并采用事件委托，无需内联脚本；
		// style 仍允许内联属性（模板里有少量布局用 style=""）。
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data:; font-src 'self'; connect-src 'self'; "+
				"object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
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

func (s *Server) allowAnyHost() bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(s.app.cfg.ListenAddr))
	if err != nil {
		return false
	}
	h := strings.ToLower(strings.Trim(strings.TrimSpace(host), "[]"))
	return h != "127.0.0.1" && h != "localhost" && h != "::1"
}

// hostAllowed 判断请求 Host（或 Origin 主机名）是否允许访问面板。
// 回环监听默认只放行本机地址 + 监听地址主机名 + --allowed-hosts 配置；
// 非回环监听（如 0.0.0.0 / :8090 的远程或反代部署）不再一律拒绝局域网 IP 与域名。
func (s *Server) hostAllowed(rawHost string) bool {
	h := hostOnly(rawHost)
	if h == "" {
		return false
	}
	if h == "127.0.0.1" || h == "localhost" || h == "::1" {
		return true
	}
	cfgHost := hostOnly(s.app.cfg.ListenAddr)
	if cfgHost != "" && cfgHost != "0.0.0.0" && cfgHost != "::" && cfgHost != ":" && h == cfgHost {
		return true
	}
	for _, pat := range s.app.cfg.AllowedHosts {
		pat = strings.ToLower(strings.TrimSpace(pat))
		pat = strings.TrimSuffix(strings.TrimPrefix(pat, "["), "]")
		if pat == "*" {
			return true
		}
		if strings.HasPrefix(pat, "*.") {
			suffix := pat[1:] // ".example.com"
			if strings.HasSuffix(h, suffix) && len(h) > len(suffix) {
				return true
			}
			continue
		}
		if h == pat {
			return true
		}
	}
	return s.allowAnyHost()
}

// hostOriginGuard 防 DNS rebinding 与跨站表单提交。
func (s *Server) hostOriginGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hostAllowed(r.Host) {
			http.Error(w, "Host not allowed", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			origin := r.Header.Get("Origin")
			if origin != "" {
				validScheme := strings.HasPrefix(origin, "http://") || strings.HasPrefix(origin, "https://")
				oh := hostOnly(strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://"))
				// 状态变更请求必须同源：即使非回环监听放行了任意 Host，
				// 也不能让第三方站点通过浏览器发起跨站请求。
				if !validScheme || oh == "" || !strings.EqualFold(oh, hostOnly(r.Host)) {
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
