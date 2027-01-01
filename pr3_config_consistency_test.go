package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// PR3 #4/#7：高级模式删除 ACL/BasicAuth 不被镜像复活；ACL 与 basic_auth 可从 JSON 回读；
// 快照回滚不混入当前镜像，且源码缓存不会继续显示旧内容。
func TestAdvancedSaveDoesNotReviveDeletedFields(t *testing.T) {
	fake := &fakeCaddyAdmin{config: json.RawMessage(`{}`), adaptResult: proxyJSON("app.example.com", "127.0.0.1:8080")}
	ts := fake.start(t)
	srv, _ := newTestAppServer(t, ts.URL)
	stale := []Site{{
		Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true,
		IPAllow: []string{"10.0.0.0/8"}, IPDeny: []string{"192.168.1.9"},
		BasicAuthUser: "admin", BasicAuthHash: "$2a$14$" + strings.Repeat("a", 53),
		Metrics: true,
	}}
	srv.writeMirrorSites(stale)

	src := "app.example.com {\n    reverse_proxy 127.0.0.1:8080\n}\n"
	if err := srv.applyCaddyfile(src, "advanced save", "advanced", "caddyfile"); err != nil {
		t.Fatalf("apply advanced: %v", err)
	}
	got := srv.readMirrorSites()
	if len(got) != 1 {
		t.Fatalf("mirror = %+v", got)
	}
	if len(got[0].IPAllow) != 0 || len(got[0].IPDeny) != 0 || got[0].BasicAuthUser != "" || got[0].Metrics {
		t.Fatalf("deleted advanced fields revived by mirror: %+v", got[0])
	}

	// 表单入口仍应保留无法由 JSON 还原的字段
	srv.writeMirrorSites(stale)
	if err := srv.applyCaddyfile(src, "form save", "form", "caddyfile"); err != nil {
		t.Fatalf("apply form: %v", err)
	}
	got = srv.readMirrorSites()
	if len(got) != 1 || len(got[0].IPAllow) == 0 || got[0].BasicAuthUser != "admin" {
		t.Fatalf("form save lost mirror fields: %+v", got)
	}
}

func TestSitesFromConfigParsesACLAndBasicAuth(t *testing.T) {
	cf, err := GenerateCaddyfile([]Site{{
		Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true,
		IPAllow: []string{"192.168.3.0/24"}, IPDeny: []string{"192.168.3.99"},
		BasicAuthUser: "admin", BasicAuthHash: "$2a$14$" + strings.Repeat("a", 53),
	}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if caddyBin := findRealCaddy(t); caddyBin != "" {
		dir := t.TempDir()
		cfFile := dir + "/Caddyfile"
		if err := os.WriteFile(cfFile, []byte(cf), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(caddyBin, "adapt", "--config", cfFile, "--adapter", "caddyfile").Output()
		if err != nil {
			t.Fatalf("caddy adapt failed: %v\n%s\n%s", err, out, cf)
		}
		got, err := SitesFromConfig(json.RawMessage(out))
		if err != nil {
			t.Fatalf("SitesFromConfig: %v\n%s", err, out)
		}
		if len(got) != 1 {
			t.Fatalf("expected 1 site, got %+v", got)
		}
		s := got[0]
		if len(s.IPAllow) == 0 || len(s.IPDeny) == 0 || s.BasicAuthUser != "admin" || s.BasicAuthHash == "" {
			t.Fatalf("ACL/basic_auth not parsed back: %+v", s)
		}
	}
	// 兼容 accounts 映射写法（新式对象与旧式字符串哈希）与 remote_ip 数组写法
	for _, accounts := range []string{
		`{"admin":{"password":"hash"}}`,
		`{"admin":"hash"}`,
	} {
		raw := json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[{
			"match":[{"host":["legacy.example.com"]}],"handle":[{"handler":"subroute","routes":[{"handle":[
				{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8080"}]},
				{"handler":"authentication","providers":{"http_basic":{"accounts":` + accounts + `}}}
			]}]}]
		}]}}}}}`)
		got, err := SitesFromConfig(raw)
		if err != nil {
			t.Fatalf("accounts %s: %v", accounts, err)
		}
		if len(got) != 1 || got[0].BasicAuthUser != "admin" || got[0].BasicAuthHash != "hash" {
			t.Fatalf("legacy basic_auth %s not parsed: %+v", accounts, got)
		}
	}
}

func TestAdvancedSaveKeepsUnparsedFieldsOnlyWhenStillInSource(t *testing.T) {
	fake := &fakeCaddyAdmin{config: json.RawMessage(`{}`), adaptResult: proxyJSON("app.example.com", "127.0.0.1:8080")}
	ts := fake.start(t)
	srv, _ := newTestAppServer(t, ts.URL)
	old := []Site{{
		Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true,
		StripPrefix: "/api", ForwardAuthURL: "https://auth.local", ForwardAuthURI: "/oauth2/auth",
		LogIPMask: true, LogRollAt: "00:00", LogKeepFor: "90d", HSTS: true, ACMEEmail: "ops@example.com",
		Metrics: true,
	}}
	srv.writeMirrorSites(old)
	srcKeep := "app.example.com {\n" +
		"    handle_path /api/* {\n        reverse_proxy 127.0.0.1:8080\n    }\n" +
		"    forward_auth https://auth.local {\n        uri /oauth2/auth\n    }\n" +
		"    header Strict-Transport-Security \"max-age=31536000\"\n" +
		"    tls ops@example.com\n" +
		"    log {\n        output file \"/tmp/access.log\" {\n            roll_at 00:00\n            roll_keep_for 90d\n        }\n        format filter {\n            wrap json\n            fields {\n                request>remote_ip ip_mask 16 32\n            }\n        }\n    }\n" +
		"}\n"
	if err := srv.applyCaddyfile(srcKeep, "keep", "advanced", "caddyfile"); err != nil {
		t.Fatalf("apply keep: %v", err)
	}
	got := srv.readMirrorSites()
	if len(got) != 1 {
		t.Fatalf("mirror=%+v", got)
	}
	s := got[0]
	if s.StripPrefix != "/api" || s.ForwardAuthURL == "" || !s.LogIPMask || s.LogRollAt != "00:00" || s.LogKeepFor != "90d" || !s.HSTS || s.ACMEEmail != "ops@example.com" {
		t.Fatalf("unparsed fields still present in source should be kept: %+v", s)
	}
	if s.Metrics {
		t.Fatalf("metrics removed from source (but present in mirror) must not be revived: %+v", s)
	}
	// 删除 forward_auth / 脱敏等指令后，镜像不能再补回来
	srcDrop := "app.example.com {\n    reverse_proxy 127.0.0.1:8080\n}\n"
	if err := srv.applyCaddyfile(srcDrop, "drop", "advanced", "caddyfile"); err != nil {
		t.Fatalf("apply drop: %v", err)
	}
	got = srv.readMirrorSites()
	if len(got) != 1 {
		t.Fatalf("mirror=%+v", got)
	}
	s = got[0]
	if s.StripPrefix != "" || s.ForwardAuthURL != "" || s.LogIPMask || s.LogRollAt != "" || s.LogKeepFor != "" || s.HSTS || s.ACMEEmail != "" {
		t.Fatalf("deleted source directives revived: %+v", s)
	}
}

func TestMergeSitesWithSourceIsPerSiteAndFollowsEditedValues(t *testing.T) {
	mirror := []Site{
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, StripPrefix: "/api", LogIPMask: true, ForwardAuthURL: "https://old.local"},
		{Domain: "b.example.com", Upstreams: []string{"127.0.0.1:8080"}, StripPrefix: "/api", LogIPMask: true, ForwardAuthURL: "https://auth.local"},
		{Domain: "c.example.com", Upstreams: []string{"127.0.0.1:8080"}, StripPrefix: "/api", LogIPMask: true},
	}
	live := []Site{
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true},
		{Domain: "b.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true},
		{Domain: "c.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true},
	}
	src := `a.example.com {
    handle_path /newapi/* {
        reverse_proxy 127.0.0.1:8080
    }
    tls ops@example.com
}
b.example.com {
    forward_auth https://auth.local {
        uri /oauth2/auth
    }
    log {
        format filter {
            wrap json
            fields {
                request>remote_ip ip_mask 16 32
            }
        }
    }
    reverse_proxy 127.0.0.1:8080
}
c.example.com {
    reverse_proxy 127.0.0.1:8080
}
`
	got := MergeSitesWithSource(live, mirror, src)
	if len(got) != 3 {
		t.Fatalf("got %+v", got)
	}
	by := map[string]Site{}
	for _, s := range got {
		by[s.Domain] = s
	}
	// A：路径前缀已改为 /newapi，且不能因为 B 站有 ip_mask 而被保留已删除的脱敏字段
	if a := by["a.example.com"]; a.StripPrefix != "/newapi" || a.LogIPMask || a.ForwardAuthURL != "" || a.ACMEEmail != "ops@example.com" || a.TLSMode != "" {
		t.Fatalf("site A source merge wrong: %+v", a)
	}
	// B：已删除 handle_path 但保留 forward_auth 与日志脱敏
	if b := by["b.example.com"]; b.StripPrefix != "" || !b.LogIPMask || b.ForwardAuthURL != "https://auth.local" || b.ForwardAuthURI != "/oauth2/auth" {
		t.Fatalf("site B source merge wrong: %+v", b)
	}
	// C：全部删除，不能被 A/B 的指令污染
	if c := by["c.example.com"]; c.StripPrefix != "" || c.LogIPMask || c.ForwardAuthURL != "" {
		t.Fatalf("site C source merge leaked from other blocks: %+v", c)
	}
}

func TestSitesFromConfigMetricsHandler(t *testing.T) {
	raw := json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[{"match":[{"host":["m.example.com"]}],"handle":[{"handler":"subroute","routes":[{"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8080"}]},{"handler":"metrics"}]}]}]}]}}}}}`)
	got, err := SitesFromConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Metrics {
		t.Fatalf("site-level metrics handler not parsed: %+v", got)
	}
}

func TestRestoreSnapshotDoesNotMergeCurrentMirrorOrShowStaleSource(t *testing.T) {
	snapConfig := proxyJSON("old.example.com", "127.0.0.1:8080")
	fake := &fakeCaddyAdmin{config: proxyJSON("new.example.com", "127.0.0.1:9090"), adaptResult: proxyJSON("new.example.com", "127.0.0.1:9090")}
	ts := fake.start(t)
	srv, app := newTestAppServer(t, ts.URL)
	srv.writeMirrorSites([]Site{{
		Domain: "new.example.com", Upstreams: []string{"127.0.0.1:9090"}, HTTPS: true,
		IPAllow: []string{"10.0.0.0/8"}, BasicAuthUser: "newuser",
	}})
	if err := srv.app.store.WriteCaddyfile("new.example.com {\n    reverse_proxy 127.0.0.1:9090\n}\n"); err != nil {
		t.Fatal(err)
	}
	snap, err := srv.app.store.SaveSnapshotWithSites(snapConfig, "old snapshot", "manual", []Site{{
		Domain: "old.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true,
		IPAllow: []string{"192.168.3.0/24"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/snapshots/"+snap.ID+"/restore", nil)
	req.Host = "127.0.0.1:8090"
	req.Header.Set("X-CSRF-Token", app.publicCSRF)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("restore status=%d body=%s", rec.Code, rec.Body.String())
	}
	mirror := srv.readMirrorSites()
	if len(mirror) != 1 || mirror[0].Domain != "old.example.com" || len(mirror[0].IPAllow) != 1 {
		t.Fatalf("mirror should be restored from snapshot itself: %+v", mirror)
	}
	if mirror[0].BasicAuthUser == "newuser" {
		t.Fatalf("current mirror leaked into restored state: %+v", mirror[0])
	}
	if cf, _ := srv.app.store.ReadCaddyfile(); strings.TrimSpace(cf) != "" {
		t.Fatalf("stale caddyfile cache should be cleared after restore: %q", cf)
	}
	// 重新打开高级源码编辑器时应看到回滚后的配置，而不是回滚前内容
	req = httptest.NewRequest(http.MethodGet, "/api/config", nil)
	req.Host = "127.0.0.1:8090"
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get config status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		Caddyfile string `json:"caddyfile"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Caddyfile, "old.example.com") || strings.Contains(out.Caddyfile, "new.example.com") {
		t.Fatalf("advanced editor should show restored config, got:\n%s", out.Caddyfile)
	}

	// JSON 直接写入后也不应返回过期 Caddyfile 源码
	fake.mu.Lock()
	fake.adaptResult = proxyJSON("json.example.com", "127.0.0.1:7070")
	fake.mu.Unlock()
	byDomain := `{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[{"match":[{"host":["json.example.com"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:7070"}]}]}]}}}}}`
	if err := srv.applyCaddyfile(byDomain, "json write", "advanced", "json"); err != nil {
		t.Fatalf("apply json: %v", err)
	}
	if cf, _ := srv.app.store.ReadCaddyfile(); strings.TrimSpace(cf) != "" {
		t.Fatalf("caddyfile cache should be cleared after JSON write: %q", cf)
	}
}
