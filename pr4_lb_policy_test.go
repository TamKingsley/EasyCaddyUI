package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// PR4 #2/#5：加权轮询输出权重；关闭粘性不残留裸 cookie 策略；header/query 参数可回读。
func TestLBPolicyRoundTripAndStickyCleanup(t *testing.T) {
	// 关闭粘性后 normalize 清掉裸 cookie 策略
	s := Site{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080", "127.0.0.1:8081"}, LBPolicy: "cookie", HTTPS: true}
	normalizeSite(&s)
	if s.LBPolicy != "" {
		t.Fatalf("sticky off should clear lb_policy=cookie: %+v", s)
	}
	cf, err := GenerateCaddyfile([]Site{s}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(cf, "lb_policy cookie") {
		t.Fatalf("bare lb_policy cookie must not be generated:\n%s", cf)
	}

	// LBKey 只对 header/query 有效
	k := Site{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, LBPolicy: "least_conn", LBKey: "X-Test"}
	normalizeSite(&k)
	if k.LBKey != "" {
		t.Fatalf("LBKey should be cleared for least_conn: %+v", k)
	}
	h := Site{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, LBPolicy: "header", LBKey: "X-Custom", HTTPS: true}
	if err := ValidateSite(h); err != nil {
		t.Fatalf("valid header policy rejected: %v", err)
	}
	cf, err = GenerateCaddyfile([]Site{h}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cf, "lb_policy header X-Custom") {
		t.Fatalf("header policy missing key:\n%s", cf)
	}
	q := Site{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, LBPolicy: "query", HTTPS: true}
	if err := ValidateSite(q); err == nil {
		t.Fatal("query policy without key must be rejected")
	}
	q.LBKey = "token"
	cf, err = GenerateCaddyfile([]Site{q}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cf, "lb_policy query token") {
		t.Fatalf("query policy missing key:\n%s", cf)
	}

	// 加权轮询：权重个数必须与上游一致，输出权重参数
	w := Site{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080", "127.0.0.1:8081"}, LBPolicy: "weighted_round_robin", LBWeights: []int{5}, HTTPS: true}
	if err := ValidateSite(w); err == nil {
		t.Fatal("weights count mismatch must be rejected")
	}
	w.LBWeights = []int{5, 1}
	cf, err = GenerateCaddyfile([]Site{w}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cf, "lb_policy weighted_round_robin 5 1") {
		t.Fatalf("WRR weights missing:\n%s", cf)
	}
	w.LBWeights = nil
	cf, err = GenerateCaddyfile([]Site{w}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cf, "lb_policy weighted_round_robin 1 1") {
		t.Fatalf("WRR default weights missing:\n%s", cf)
	}

	// 回读 selection_policy 的 field/key/weights
	cases := []struct {
		sp     string
		policy string
		key    string
		weight int
	}{
		{`{"policy":"header","field":"X-Custom"}`, "header", "X-Custom", 0},
		{`{"policy":"query","key":"token"}`, "query", "token", 0},
		{`{"policy":"weighted_round_robin","weights":[5,1]}`, "weighted_round_robin", "", 2},
	}
	for _, tc := range cases {
		raw := json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[{"match":[{"host":["a.example.com"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8080"},{"dial":"127.0.0.1:8081"}],"load_balancing":{"selection_policy":` + tc.sp + `}}]}]}}}}}`)
		got, err := SitesFromConfig(raw)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].LBPolicy != tc.policy || got[0].LBKey != tc.key || len(got[0].LBWeights) != tc.weight {
			t.Fatalf("selection_policy %s parsed wrong: %+v", tc.sp, got)
		}
	}
	// cookie 策略默认名 lb 应回读为 StickyCookie，避免回写生成裸 lb_policy cookie
	raw := json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[{"match":[{"host":["a.example.com"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8080"}],"load_balancing":{"selection_policy":{"policy":"cookie"}}}]}]}}}}}`)
	got, _ := SitesFromConfig(raw)
	if len(got) != 1 || got[0].StickyCookie != "lb" || got[0].LBPolicy != "cookie" {
		t.Fatalf("default cookie name not parsed back: %+v", got)
	}

	// 用真实 Caddy /adapt 校验 WRR / header / query 的生成语法与 JSON 回读
	if caddyBin := findRealCaddy(t); caddyBin != "" {
		sites := []Site{
			{Domain: "wrr.example.com", Upstreams: []string{"127.0.0.1:8080", "127.0.0.1:8081"}, LBPolicy: "weighted_round_robin", LBWeights: []int{5, 1}, HTTPS: true},
			{Domain: "hdr.example.com", Upstreams: []string{"127.0.0.1:8080"}, LBPolicy: "header", LBKey: "X-Custom", HTTPS: true},
			{Domain: "qry.example.com", Upstreams: []string{"127.0.0.1:8081"}, LBPolicy: "query", LBKey: "token", HTTPS: true},
		}
		src, err := GenerateCaddyfile(sites, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		cfFile := dir + "/Caddyfile"
		if err := os.WriteFile(cfFile, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(caddyBin, "adapt", "--config", cfFile, "--adapter", "caddyfile").Output()
		if err != nil {
			t.Fatalf("caddy adapt rejected LB policies: %v\n%s\n%s", err, out, src)
		}
		parsed, err := SitesFromConfig(json.RawMessage(out))
		if err != nil {
			t.Fatalf("SitesFromConfig(adapted LB): %v", err)
		}
		byDomain := map[string]Site{}
		for _, s := range parsed {
			byDomain[s.Domain] = s
		}
		if w := byDomain["wrr.example.com"]; w.LBPolicy != "weighted_round_robin" || len(w.LBWeights) != 2 || w.LBWeights[0] != 5 || w.LBWeights[1] != 1 {
			t.Fatalf("WRR not round-tripped through real caddy: %+v", w)
		}
		if h := byDomain["hdr.example.com"]; h.LBPolicy != "header" || h.LBKey != "X-Custom" {
			t.Fatalf("header policy not round-tripped: %+v", h)
		}
		if qr := byDomain["qry.example.com"]; qr.LBPolicy != "query" || qr.LBKey != "token" {
			t.Fatalf("query policy not round-tripped: %+v", qr)
		}
	}
}

// PR4：前端移除无权重无法工作的加权轮询选项，并保留外部 LB 策略。
func TestFrontendLbPolicyGuard(t *testing.T) {
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := string(appJS)
	for _, want := range []string{
		"advOptObj.lb_policy = '';",
		"function syncPolicySelect(",
	} {
		if !strings.Contains(app, want) {
			t.Fatalf("web/app.js missing expected fix %q", want)
		}
	}
	idx, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(idx), `<option value="weighted_round_robin"`) {
		t.Fatal("weighted_round_robin option without weights still offered in form UI")
	}
}
