package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// PR9 #12：重命名站点时旧域名替换为新域名，并校验冲突与原站点存在。
func TestApplySiteChangeRename(t *testing.T) {
	sites := []Site{
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}},
		{Domain: "A.EXAMPLE.COM", Upstreams: []string{"127.0.0.1:8081"}},
		{Domain: "b.example.com", Upstreams: []string{"127.0.0.1:8082"}},
	}
	next, renamed, err := applySiteChange(sites, Site{Domain: "c.example.com", Upstreams: []string{"127.0.0.1:8080"}}, "a.example.com")
	if err != nil || !renamed {
		t.Fatalf("rename: renamed=%v err=%v", renamed, err)
	}
	for _, s := range next {
		if strings.EqualFold(s.Domain, "a.example.com") {
			t.Fatalf("old domain should be removed: %+v", next)
		}
	}
	found := false
	for _, s := range next {
		if s.Domain == "c.example.com" {
			found = true
		}
	}
	if !found || len(next) != 2 {
		t.Fatalf("rename result wrong: %+v", next)
	}
	if _, _, err := applySiteChange(sites, Site{Domain: "b.example.com"}, "a.example.com"); err == nil {
		t.Fatal("rename to existing domain must fail")
	}
	if _, _, err := applySiteChange(sites, Site{Domain: "c.example.com"}, "missing.example.com"); err == nil {
		t.Fatal("rename missing original must fail")
	}
}

func TestHandleAddSiteRename(t *testing.T) {
	fake := &fakeCaddyAdmin{config: proxyJSON("a.example.com", "127.0.0.1:8080"), adaptResult: proxyJSON("a.example.com", "127.0.0.1:8080")}
	ts := fake.start(t)
	srv, app := newTestAppServer(t, ts.URL)
	srv.writeMirrorSites([]Site{{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true}})

	body := `{"domain":"b.example.com","upstreams":["127.0.0.1:8080"],"https":true,"original_domain":"a.example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/sites", strings.NewReader(body))
	req.Host = "127.0.0.1:8090"
	req.Header.Set("X-CSRF-Token", app.publicCSRF)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("rename status=%d body=%s", rec.Code, rec.Body.String())
	}
	mirror := srv.readMirrorSites()
	if len(mirror) != 1 || mirror[0].Domain != "b.example.com" {
		t.Fatalf("mirror after rename = %+v", mirror)
	}
}

// PR9：前端 settings 正确赋值，重命名站点携带 original_domain。
func TestFrontendSettingsAndRenameGuard(t *testing.T) {
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := string(appJS)
	for _, want := range []string{
		"settings = s;",
		"s.original_domain = editingSite.domain;",
		"o.original_domain = orig;",
	} {
		if !strings.Contains(app, want) {
			t.Fatalf("web/app.js missing expected fix %q", want)
		}
	}
}
