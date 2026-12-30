package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateSite(t *testing.T) {
	ok := Site{Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true}
	if err := ValidateSite(ok); err != nil {
		t.Fatalf("valid site rejected: %v", err)
	}
	bad := []Site{
		{Domain: "bad domain.com", Upstreams: []string{"127.0.0.1:8080"}},
		{Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080; rm -rf /"}},
		{Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080"}, LBPolicy: "evil"},
	}
	for _, s := range bad {
		if err := ValidateSite(s); err == nil {
			t.Fatalf("expected validation error for %+v", s)
		}
	}
}

func TestValidateSiteAcceptsIPAndPort(t *testing.T) {
	good := []string{
		"192.168.1.10", "127.0.0.1:8080", "192.168.1.10:8443",
		"[::1]", "[::1]:8080", "::1", "localhost", "localhost:8081",
		"app.example.com:8443", "*.example.com",
	}
	for _, d := range good {
		site := Site{Domain: d, Upstreams: []string{"127.0.0.1:9000"}, HTTPS: true}
		if err := ValidateSite(site); err != nil {
			t.Errorf("domain %q rejected: %v", d, err)
		}
	}
	bad := []string{"", "http://192.168.1.10", "192.168.1.10:0", "192.168.1.10:70000", "[::1", "bad domain", "a;b"}
	for _, d := range bad {
		site := Site{Domain: d, Upstreams: []string{"127.0.0.1:9000"}, HTTPS: true}
		if err := ValidateSite(site); err == nil {
			t.Errorf("domain %q should be rejected", d)
		}
	}
	// 裸 IPv6 在生成 Caddyfile 时需补方括号
	cf, err := GenerateCaddyfile([]Site{{Domain: "::1", Upstreams: []string{"127.0.0.1:9000"}, HTTPS: false}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cf, "http://[::1] {") {
		t.Fatalf("unexpected Caddyfile for IPv6:\n%s", cf)
	}
}

func TestGenerateAndParseSites(t *testing.T) {
	sites := []Site{{
		Domain: "api.example.com", Upstreams: []string{"127.0.0.1:8080", "127.0.0.1:8081"},
		LBPolicy: "least_conn", HTTPS: true, HealthURI: "/healthz", Compress: true,
	}}
	cf, err := GenerateCaddyfile(sites, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cf, "lb_policy least_conn") || !strings.Contains(cf, "health_uri /healthz") {
		t.Fatalf("unexpected Caddyfile:\n%s", cf)
	}
	parsed := json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[
		{"match":[{"host":["api.example.com"]}],"handle":[{"handler":"reverse_proxy",
		"upstreams":[{"dial":"127.0.0.1:8080"},{"dial":"127.0.0.1:8081"}],
		"lb_policy":"least_conn","health_checks":{"path":"/healthz","interval":"10s"}}]}
	]}}}}}`)
	got, err := SitesFromConfig(parsed)
	if err != nil || len(got) != 1 || got[0].Domain != "api.example.com" || len(got[0].Upstreams) != 2 {
		t.Fatalf("SitesFromConfig = %+v, err=%v", got, err)
	}
}

// Caddy 会把 encode / log 与 reverse_proxy 一起包进 subroute，并改写负载均衡字段名。
func TestSitesFromNestedSubroute(t *testing.T) {
	raw := json.RawMessage(`{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],"routes":[{
		"match":[{"host":["app.example.com"]}],"terminal":true,
		"handle":[{"handler":"subroute","routes":[{"handle":[
			{"handler":"encode"},
			{"handler":"reverse_proxy","load_balancing":{"selection_policy":{"policy":"round_robin"}},
			 "upstreams":[{"dial":"127.0.0.1:8080"},{"dial":"127.0.0.1:8081"}],
			 "health_checks":{"active":{"uri":"/healthz","interval":10000000000}}}
		]}]}]
	}]}}}}}`)
	got, err := SitesFromConfig(raw)
	if err != nil || len(got) != 1 {
		t.Fatalf("SitesFromConfig = %+v, err=%v", got, err)
	}
	s := got[0]
	if s.Domain != "app.example.com" || len(s.Upstreams) != 2 || s.LBPolicy != "round_robin" || s.HealthURI != "/healthz" || s.HealthIntv != "10s" || !s.HTTPS {
		t.Fatalf("unexpected site: %+v", s)
	}
}

func TestSitesFromConfigKeepsCustomPortAndScheme(t *testing.T) {
	cases := []struct {
		name   string
		raw    string
		domain string
		https  bool
	}{
		{
			name: "http ipv4 custom port with subroute",
			raw: `{"apps":{"http":{"servers":{"srv0":{"listen":[":8080"],"automatic_https":{"skip":["127.0.0.1"]},
				"routes":[{"match":[{"host":["127.0.0.1"]}],"handle":[{"handler":"subroute","routes":[{"handle":[
				{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:3000"}]}]}]}]}]}}}}}`,
			domain: "127.0.0.1:8080", https: false,
		},
		{
			name: "http ipv6 custom port",
			raw: `{"apps":{"http":{"servers":{"srv0":{"listen":[":8081"],"automatic_https":{"skip":["::1"]},
				"routes":[{"match":[{"host":["::1"]}],"handle":[
				{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:3001"}]}]}]}}}}}`,
			domain: "[::1]:8081", https: false,
		},
		{
			name: "https custom port",
			raw: `{"apps":{"http":{"servers":{"srv0":{"listen":[":8443"],
				"routes":[{"match":[{"host":["app.example.com"]}],"handle":[
				{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:3002"}]}]}]}}}}}`,
			domain: "app.example.com:8443", https: true,
		},
		{
			name: "https default port",
			raw: `{"apps":{"http":{"servers":{"srv0":{"listen":[":443"],
				"routes":[{"match":[{"host":["plain.example.com"]}],"handle":[
				{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:3003"}]}]}]}}}}}`,
			domain: "plain.example.com", https: true,
		},
	}
	for _, tc := range cases {
		got, err := SitesFromConfig(json.RawMessage(tc.raw))
		if err != nil || len(got) != 1 {
			t.Fatalf("%s: SitesFromConfig = %+v, err=%v", tc.name, got, err)
		}
		s := got[0]
		if s.Domain != tc.domain || s.HTTPS != tc.https || len(s.Upstreams) != 1 {
			t.Fatalf("%s: got domain=%q https=%v upstreams=%v, want domain=%q https=%v",
				tc.name, s.Domain, s.HTTPS, s.Upstreams, tc.domain, tc.https)
		}
	}
}

func TestParseUpstreamHealth(t *testing.T) {
	m := "# HELP caddy_reverse_proxy_upstreams_healthy\n" +
		`caddy_reverse_proxy_upstreams_healthy{upstream="127.0.0.1:8080"} 1` + "\n" +
		`caddy_reverse_proxy_upstreams_healthy{upstream="127.0.0.1:8081"} 0` + "\n"
	got := ParseUpstreamHealth(m)
	if len(got) != 2 || got[0].Upstream != "127.0.0.1:8080" || !got[0].Healthy || got[1].Healthy {
		t.Fatalf("unexpected health: %+v", got)
	}
}

// 状态接口会被频繁轮询：探测结果必须按二进制指纹缓存，
// 否则每次轮询都会启动子进程（GUI 构建下还会弹出控制台黑窗）。
func TestVersionCacheAndInvalidation(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "caddy-fake")
	if err := os.WriteFile(bin, []byte("not-a-binary"), 0o700); err != nil {
		t.Fatal(err)
	}
	m := &CaddyManager{cfg: &Config{DataDir: dir, CaddyPath: bin}, admin: NewAdminClient("http://127.0.0.1:2019")}

	first := m.Version()
	if first.BinaryPath != bin || first.DetectedAt == "" {
		t.Fatalf("probe should always be timestamped: %+v", first)
	}
	// 命中缓存时不得重新探测：用哨兵值验证
	m.verMu.Lock()
	m.verCache.Version = "v9.9.9"
	m.verMu.Unlock()
	if cached := m.Version(); cached.Version != "v9.9.9" {
		t.Fatalf("expected cached value, got %+v", cached)
	}
	// 强制刷新（设置页「替换并检测」）必须绕过缓存
	if fresh := m.RefreshVersion(); fresh.Version == "v9.9.9" {
		t.Fatalf("RefreshVersion must bypass cache")
	}
	// 二进制被替换后，指纹变化应使缓存失效
	m.verMu.Lock()
	m.verCache.Version = "v8.8.8"
	m.verMu.Unlock()
	if err := os.WriteFile(bin, []byte("replaced-binary-content"), 0o700); err != nil {
		t.Fatal(err)
	}
	if changed := m.Version(); changed.Version == "v8.8.8" {
		t.Fatalf("cache should invalidate after binary change")
	}
}

func TestSiteIPAccessControl(t *testing.T) {
	// 合法：单个 IP、IPv4/IPv6 CIDR、逗号分隔
	ok := Site{
		Domain:    "app.example.com",
		Upstreams: []string{"127.0.0.1:8080"},
		HTTPS:     true,
		IPAllow:   []string{"192.168.3.0/24,10.0.0.0/8", "fd00::/8"},
		IPDeny:    []string{"192.168.3.99", "2001:db8::1"},
	}
	if err := ValidateSite(ok); err != nil {
		t.Fatalf("valid ACL rejected: %v", err)
	}
	out, err := GenerateCaddyfile([]Site{ok}, "/tmp/data")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, want := range []string{
		"@acl_deny remote_ip 192.168.3.99 2001:db8::1",
		"handle @acl_deny {",
		`respond "Forbidden" 403`,
		"@acl_not_allowed not remote_ip 192.168.3.0/24 10.0.0.0/8 fd00::/8",
		"handle @acl_not_allowed {",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("generated Caddyfile missing %q:/n%s", want, out)
		}
	}
	// ACL 必须出现在反代之前，避免被剥离前缀的 handle_path 抢先处理
	if strings.Index(out, "@acl_deny") > strings.Index(out, "reverse_proxy") {
		t.Fatalf("ACL must be generated before reverse_proxy:/n%s", out)
	}

	// 仅白名单时不生成黑名单规则
	allowOnly := Site{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true, IPAllow: []string{"192.168.3.0/24"}}
	out, err = GenerateCaddyfile([]Site{allowOnly}, "/tmp/data")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "@acl_deny") || !strings.Contains(out, "@acl_not_allowed") {
		t.Fatalf("unexpected ACL output:/n%s", out)
	}

	// 非法网段与 IP 必须被拒绝
	for _, bad := range []Site{
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, IPAllow: []string{"192.168.3.0/33"}},
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, IPDeny: []string{"not-an-ip"}},
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, IPAllow: []string{"192.168.3.1; rm -rf /"}},
	} {
		if err := ValidateSite(bad); err == nil {
			t.Fatalf("invalid ACL accepted: %+v", bad)
		}
	}

	// 镜像合并必须保留 ACL（它无法从 Caddy JSON 还原）
	dst := Site{Domain: "app.example.com"}
	mergeAdvanced(&dst, ok)
	if len(dst.IPAllow) != 2 || len(dst.IPDeny) != 2 {
		t.Fatalf("ACL not merged from mirror: %+v", dst)
	}
}

func TestSiteTLSSettings(t *testing.T) {
	base := Site{Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true}
	gen := func(s Site) string {
		t.Helper()
		out, err := GenerateCaddyfile([]Site{s}, "/tmp/data")
		if err != nil {
			t.Fatalf("generate failed for %+v: %v", s, err)
		}
		return out
	}
	// 内部自签 + 最低 TLS 1.2 + HSTS
	s := base
	s.TLSMode, s.TLSMinVersion, s.HSTS = "internal", "1.2", true
	out := gen(s)
	for _, want := range []string{
		"tls internal {", "protocols tls1.2 tls1.3",
		`header Strict-Transport-Security "max-age=31536000; includeSubDomains"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("internal TLS Caddyfile missing %q:\n%s", want, out)
		}
	}
	// 自定义证书 + TLS 1.3
	s = base
	s.TLSMode, s.TLSCertFile, s.TLSKeyFile, s.TLSMinVersion = "custom", "C:/certs/full.pem", "C:/certs/key.pem", "1.3"
	out = gen(s)
	if !strings.Contains(out, `tls "C:/certs/full.pem" "C:/certs/key.pem" {`) || !strings.Contains(out, "protocols tls1.3") {
		t.Fatalf("custom TLS Caddyfile unexpected:\n%s", out)
	}
	// 自动 ACME 邮箱 + 协议版本
	s = base
	s.ACMEEmail, s.TLSMinVersion = "me@example.com", "1.3"
	out = gen(s)
	if !strings.Contains(out, "tls me@example.com {") || !strings.Contains(out, "protocols tls1.3") {
		t.Fatalf("auto TLS with protocols unexpected:\n%s", out)
	}
	// DNS-01 + 解析器 + 协议版本合并进同一个 tls 块
	s = base
	s.ACMEDNS, s.TLSResolvers, s.TLSMinVersion = "alidns", "223.5.5.5", "1.2"
	out = gen(s)
	for _, want := range []string{"tls {", "dns alidns", "resolvers 223.5.5.5", "protocols tls1.2 tls1.3"} {
		if !strings.Contains(out, want) {
			t.Fatalf("DNS TLS Caddyfile missing %q:\n%s", want, out)
		}
	}
	// HTTP 站点不生成 tls / HSTS
	s = base
	s.HTTPS, s.TLSMode, s.TLSMinVersion, s.HSTS, s.ACMEEmail = false, "internal", "1.3", true, "me@example.com"
	out = gen(s)
	if strings.Contains(out, "tls ") || strings.Contains(out, "Strict-Transport-Security") {
		t.Fatalf("HTTP site must not emit TLS/HSTS:\n%s", out)
	}
	// 非法配置拒绝
	for _, bad := range []Site{
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true, TLSMode: "evil"},
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true, TLSMinVersion: "1.0"},
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true, TLSMode: "custom", TLSCertFile: "C:/a.pem"},
		{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true, TLSMode: "custom", TLSCertFile: "C:/a.pem\n", TLSKeyFile: "C:/k.pem"},
	} {
		if err := ValidateSite(bad); err == nil {
			t.Fatalf("invalid TLS site accepted: %+v", bad)
		}
	}
	// 镜像合并：补齐 TLS 字段，并去掉解析回响应头里的重复 HSTS
	dst := Site{Domain: "app.example.com", HeaderDown: []string{"Strict-Transport-Security max-age=31536000; includeSubDomains", "X-Frame-Options DENY"}}
	src := base
	src.TLSMode, src.TLSMinVersion, src.HSTS = "internal", "1.2", true
	mergeAdvanced(&dst, src)
	if dst.TLSMode != "internal" || dst.TLSMinVersion != "1.2" || !dst.HSTS || len(dst.HeaderDown) != 1 {
		t.Fatalf("TLS fields not merged correctly: %+v", dst)
	}
}
