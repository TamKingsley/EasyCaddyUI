package main

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func panelStatusServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/auth/status" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"authenticated":true,"auth_required":false,"uiVersion":"v0.1.0","desktop":false}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func serverAddr(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	return strings.TrimPrefix(srv.URL, "http://")
}

func TestProbePanelAtIdentifiesEasyCaddyUI(t *testing.T) {
	panel := panelStatusServer(t)
	if ver, ok := probePanelAt(serverAddr(t, panel)); !ok || ver != "v0.1.0" {
		t.Fatalf("probe panel: ok=%v ver=%q", ok, ver)
	}

	other := httptest.NewServer(http.NotFoundHandler())
	defer other.Close()
	if _, ok := probePanelAt(serverAddr(t, other)); ok {
		t.Fatal("probe should reject non-panel HTTP server")
	}
}

func TestResolvePanelListenerFreePort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	out, err := resolvePanelListener(addr, false, func(string, string) bool { return false }, probePanelAt)
	if err != nil {
		t.Fatalf("free port: %v", err)
	}
	if out.ln == nil || out.addr != addr {
		t.Fatalf("unexpected outcome: %+v", out)
	}
	_ = out.ln.Close()
}

func TestResolvePanelListenerDetectsExistingPanel(t *testing.T) {
	panel := panelStatusServer(t)
	addr := serverAddr(t, panel)
	out, err := resolvePanelListener(addr, false, func(string, string) bool {
		t.Fatal("confirm must not be called when an existing panel is detected")
		return false
	}, probePanelAt)
	if !errors.Is(err, errPanelAlreadyRunning) {
		t.Fatalf("want errPanelAlreadyRunning, got %v", err)
	}
	if out == nil || out.existingURL != "http://"+addr || out.version != "v0.1.0" {
		t.Fatalf("unexpected outcome: %+v", out)
	}
}

func TestResolvePanelListenerForeignPortNoGUI(t *testing.T) {
	other := httptest.NewServer(http.NotFoundHandler())
	defer other.Close()
	_, err := resolvePanelListener(serverAddr(t, other), true, func(string, string) bool {
		t.Fatal("confirm must not be called in no-gui mode")
		return false
	}, probePanelAt)
	if err == nil || errors.Is(err, errPanelAlreadyRunning) {
		t.Fatalf("want bind conflict error, got %v", err)
	}
}

func TestResolvePanelListenerForeignPortOffersNextPort(t *testing.T) {
	other := httptest.NewServer(http.NotFoundHandler())
	defer other.Close()
	addr := serverAddr(t, other)
	var asked string
	out, err := resolvePanelListener(addr, false, func(_ string, msg string) bool {
		asked = msg
		return true
	}, probePanelAt)
	if err != nil {
		t.Fatalf("confirm accepted should pick next port: %v", err)
	}
	defer out.ln.Close()
	if out.addr == addr {
		t.Fatalf("port should change, still %s", out.addr)
	}
	if !strings.Contains(asked, "已被其它程序占用") {
		t.Fatalf("unexpected confirm message: %q", asked)
	}
}

func TestResolvePanelListenerForeignPortCanceled(t *testing.T) {
	other := httptest.NewServer(http.NotFoundHandler())
	defer other.Close()
	out, err := resolvePanelListener(serverAddr(t, other), false, func(string, string) bool { return false }, probePanelAt)
	if !errors.Is(err, errUserCanceledStartup) || out != nil {
		t.Fatalf("want errUserCanceledStartup, got out=%+v err=%v", out, err)
	}
}
