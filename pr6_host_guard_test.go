package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// PR6 #9：非回环监听不再一律 403；回环监听支持额外 Host 白名单。
func TestHostAllowed(t *testing.T) {
	srv := &Server{app: &App{cfg: &Config{ListenAddr: "127.0.0.1:8090"}}}
	if !srv.hostAllowed("127.0.0.1:8090") || !srv.hostAllowed("localhost:8090") || !srv.hostAllowed("[::1]:8090") {
		t.Fatal("loopback hosts should be allowed")
	}
	if srv.hostAllowed("192.168.1.8:8090") || srv.hostAllowed("panel.example.com") {
		t.Fatal("unknown host on loopback should be rejected")
	}
	srv.app.cfg.AllowedHosts = []string{"panel.example.com", "*.corp.example.com", "192.168.1.10"}
	if !srv.hostAllowed("panel.example.com:8443") || !srv.hostAllowed("a.corp.example.com") || !srv.hostAllowed("192.168.1.10") {
		t.Fatal("configured allowed hosts should pass")
	}
	if srv.hostAllowed("evil.com") {
		t.Fatal("unlisted host must still be rejected")
	}

	for _, addr := range []string{"0.0.0.0:8090", ":8090", "[::]:8090"} {
		s := &Server{app: &App{cfg: &Config{ListenAddr: addr}}}
		if !s.hostAllowed("192.168.1.8:8090") || !s.hostAllowed("panel.example.com") || !s.hostAllowed("localhost") {
			t.Fatalf("non-loopback listen %s should accept LAN/domain hosts", addr)
		}
	}
	// 监听地址解析失败时按最严格策略处理（不放行任意 Host）
	bad := &Server{app: &App{cfg: &Config{ListenAddr: "not-an-addr"}}}
	if bad.hostAllowed("panel.example.com") {
		t.Fatal("malformed listen address must not fail open")
	}
}

func TestHostOriginGuardRejectsCrossOrigin(t *testing.T) {
	fake := &fakeCaddyAdmin{config: json.RawMessage(`{}`)}
	ts := fake.start(t)
	srv, app := newTestAppServer(t, ts.URL)
	app.cfg.AuthMode = "off"
	app.cfg.AuthRequired = false
	h := srv.Handler()
	// Host 不合法
	req := httptest.NewRequest(http.MethodGet, "/api/auth/status", nil)
	req.Host = "evil.example.com"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("bad Host status=%d", rec.Code)
	}
	// Origin 跨站
	req = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"x"}`))
	req.Host = "127.0.0.1:8090"
	req.Header.Set("Origin", "https://evil.example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross Origin status=%d", rec.Code)
	}
	// 非回环监听放行任意 Host 时，跨站 Origin 仍必须被拒绝
	app.cfg.ListenAddr = "0.0.0.0:8090"
	req = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"x"}`))
	req.Host = "panel.example.com"
	req.Header.Set("Origin", "https://evil.example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback cross Origin status=%d", rec.Code)
	}
	// 同源 Origin 应允许进入后续处理（密码错误返回 401，而不是 403）
	req = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"x"}`))
	req.Host = "panel.example.com"
	req.Header.Set("Origin", "https://panel.example.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusForbidden {
		t.Fatalf("same-origin request was rejected: %s", rec.Body.String())
	}
}
