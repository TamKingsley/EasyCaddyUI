package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// PR2 #3：重定向 / 静态托管 / 反向代理三种模式严格互斥，反解析按域名去重。
func TestSiteModesMutuallyExclusive(t *testing.T) {
	base := Site{Domain: "a.example.com", HTTPS: true}
	cases := []struct {
		name string
		mod  func(*Site)
		ok   bool
	}{
		{"static only", func(s *Site) { s.StaticRoot = t.TempDir() }, true},
		{"redir only", func(s *Site) { s.RedirTo = "https://b.example.com{uri}"; s.RedirCode = 308 }, true},
		{"proxy only", func(s *Site) { s.Upstreams = []string{"127.0.0.1:8080"} }, true},
		{"static+redir", func(s *Site) { s.StaticRoot = t.TempDir(); s.RedirTo = "https://b.example.com{uri}" }, false},
		{"static+proxy", func(s *Site) { s.StaticRoot = t.TempDir(); s.Upstreams = []string{"127.0.0.1:8080"} }, false},
		{"redir+proxy", func(s *Site) { s.RedirTo = "https://b.example.com{uri}"; s.Upstreams = []string{"127.0.0.1:8080"} }, false},
	}
	for _, tc := range cases {
		s := base
		tc.mod(&s)
		err := ValidateSite(s)
		if tc.ok && err != nil {
			t.Fatalf("%s: expected valid, got %v", tc.name, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
	}
	// 生成阶段也必须拒绝互斥组合
	if _, err := GenerateCaddyfile([]Site{{Domain: "a.example.com", HTTPS: true, RedirTo: "https://b.example.com{uri}", Upstreams: []string{"127.0.0.1:8080"}}}, t.TempDir()); err == nil {
		t.Fatal("GenerateCaddyfile must reject redir + reverse_proxy")
	}
}

func TestSitesFromConfigDeduplicatesDomain(t *testing.T) {
	raw := json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[{
		"match":[{"host":["dup.example.com"]}],"terminal":true,
		"handle":[{"handler":"subroute","routes":[{"handle":[
			{"handler":"static_response","status_code":308,"headers":{"Location":["https://new.example.com{http.request.uri}"]}},
			{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8080"}]}
		]}]}]
	}]}}}}}`)
	got, err := SitesFromConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Domain != "dup.example.com" {
		t.Fatalf("same-domain handlers must be deduped, got %+v", got)
	}
}

func TestSitesFromConfigKeepsHTTPAndHTTPSForSameDomain(t *testing.T) {
	raw := json.RawMessage(`{"apps":{"http":{"servers":{
		"srv1":{"listen":[":443"],"routes":[{"match":[{"host":["example.com"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8443"}]}]}]},
		"srv0":{"listen":[":80"],"automatic_https":{"skip":["example.com"]},"routes":[{"match":[{"host":["example.com"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8080"}]}]}]}
	}}}}`)
	got, err := SitesFromConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("HTTP+HTTPS same domain should yield two sites, got %+v", got)
	}
	seenHTTP, seenHTTPS := false, false
	for _, s := range got {
		if s.Domain != "example.com" {
			t.Fatalf("unexpected domain: %+v", s)
		}
		if s.HTTPS {
			seenHTTPS = true
		} else {
			seenHTTP = true
		}
	}
	if !seenHTTP || !seenHTTPS {
		t.Fatalf("one scheme lost: %+v", got)
	}
}

// PR2 #3：保存同名站点时替换全部重复项（历史残留的重复站点一并收敛）。
func TestApplySiteChangeReplaceAll(t *testing.T) {
	sites := []Site{
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}},
		{Domain: "A.EXAMPLE.COM", Upstreams: []string{"127.0.0.1:8081"}},
		{Domain: "b.example.com", Upstreams: []string{"127.0.0.1:8082"}},
	}
	next, renamed, err := applySiteChange(sites, Site{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:9090"}}, "")
	if err != nil || renamed {
		t.Fatalf("replace: renamed=%v err=%v", renamed, err)
	}
	if len(next) != 2 {
		t.Fatalf("duplicates should collapse, got %+v", next)
	}
	for _, s := range next {
		if strings.EqualFold(s.Domain, "a.example.com") && s.Upstreams[0] != "127.0.0.1:9090" {
			t.Fatalf("site not replaced: %+v", s)
		}
	}
}

// PR2：前端高级选项开启重定向/静态托管时需清理冲突字段并保留可还原状态。
func TestFrontendSiteModeGuard(t *testing.T) {
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := string(appJS)
	for _, want := range []string{
		"advCleared[item.id] = {};",
		"advCleared[item.id][k] = clone(advOptObj[k]);",
	} {
		if !strings.Contains(app, want) {
			t.Fatalf("web/app.js missing expected fix %q", want)
		}
	}
}
