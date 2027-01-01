package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// PR1 #1：以 # 注释开头的正常 Caddyfile 不能被当成空配置 {}；纯注释才清空。
func TestCommentLeadingCaddyfileNotTreatedAsEmpty(t *testing.T) {
	if !isCommentOnlyCaddyfile("") || !isCommentOnlyCaddyfile("\n# 暂无站点\n# 第二行\n") {
		t.Fatal("pure comment / blank content should be comment-only")
	}
	if isCommentOnlyCaddyfile("# 站点配置\napp.example.com {\n    reverse_proxy 127.0.0.1:8080\n}\n") {
		t.Fatal("comment leading config with site must not be treated as empty")
	}
	fake := &fakeCaddyAdmin{config: json.RawMessage(`{}`), adaptResult: proxyJSON("app.example.com", "127.0.0.1:8080")}
	ts := fake.start(t)
	srv, _ := newTestAppServer(t, ts.URL)

	src := "# 主站配置\napp.example.com {\n    reverse_proxy 127.0.0.1:8080\n}\n"
	if err := srv.applyCaddyfile(src, "test", "advanced", "caddyfile"); err != nil {
		t.Fatalf("applyCaddyfile: %v", err)
	}
	fake.mu.Lock()
	adaptCalls, lastLoad := fake.adaptCalls, string(fake.lastLoad)
	fake.mu.Unlock()
	if adaptCalls != 1 {
		t.Fatalf("comment-leading config must go through /adapt, adapt calls=%d", adaptCalls)
	}
	if strings.TrimSpace(lastLoad) == "{}" || !strings.Contains(lastLoad, "app.example.com") {
		t.Fatalf("loaded config should contain site, got %s", lastLoad)
	}
	if got, _ := srv.app.store.ReadCaddyfile(); got != src {
		t.Fatalf("caddyfile cache overwritten: %q", got)
	}
	if sites := srv.readMirrorSites(); len(sites) != 1 || sites[0].Domain != "app.example.com" {
		t.Fatalf("mirror sites should be app.example.com, got %+v", sites)
	}

	// 纯注释内容才应等价于空配置
	before := fake.adaptCalls
	if err := srv.applyCaddyfile("# 暂无站点\n", "clear", "advanced", "caddyfile"); err != nil {
		t.Fatalf("apply empty: %v", err)
	}
	fake.mu.Lock()
	lastLoad = string(fake.lastLoad)
	afterAdapt := fake.adaptCalls
	fake.mu.Unlock()
	if afterAdapt != before {
		t.Fatalf("comment-only config should not call /adapt")
	}
	if strings.TrimSpace(lastLoad) != "{}" {
		t.Fatalf("comment-only config should load {}, got %s", lastLoad)
	}
	if sites := srv.readMirrorSites(); len(sites) != 0 {
		t.Fatalf("comment-only config should clear mirror, got %+v", sites)
	}
}

func TestHandleCheckConfigAdaptsCommentLeadingConfig(t *testing.T) {
	fake := &fakeCaddyAdmin{config: json.RawMessage(`{}`), adaptResult: proxyJSON("app.example.com", "127.0.0.1:8080")}
	ts := fake.start(t)
	srv, _ := newTestAppServer(t, ts.URL)
	body := `{"content":"# 注释开头\napp.example.com {\n    reverse_proxy 127.0.0.1:8080\n}\n"}`
	req := httptest.NewRequest(http.MethodPost, "/api/config/check", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.handleCheckConfig(rec, req)
	var resp CheckResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.AdaptChecked || !resp.AdaptOK || !resp.OK {
		t.Fatalf("comment-leading config should be adapt-checked: %+v", resp)
	}
	fake.mu.Lock()
	calls := fake.adaptCalls
	fake.mu.Unlock()
	if calls != 1 {
		t.Fatalf("expected one /adapt call, got %d", calls)
	}
}

// PR1：前端需要对空/纯注释内容二次确认。
func TestFrontendCommentConfigGuard(t *testing.T) {
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := string(appJS)
	for _, want := range []string{
		"function isCommentOnlyCaddyfile(",
		"isCommentOnlyCaddyfile(content)",
		"当前内容为空或仅有注释，保存将清空所有站点，确认继续？",
	} {
		if !strings.Contains(app, want) {
			t.Fatalf("web/app.js missing expected fix %q", want)
		}
	}
}
