package main

import (
	"bytes"
	"compress/gzip"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func findRealCaddy(t *testing.T) string {
	t.Helper()
	if p := os.Getenv("ECU_CADDY"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	for _, pat := range []string{
		filepath.Join("dist", "*", "caddy.exe"),
		filepath.Join("dist", "*", "caddy"),
	} {
		if ms, _ := filepath.Glob(pat); len(ms) > 0 {
			return ms[len(ms)-1]
		}
	}
	if p, err := exec.LookPath("caddy"); err == nil {
		return p
	}
	return ""
}

func TestAdvancedSiteCaddyfileAdaptsWithRealCaddy(t *testing.T) {
	caddyBin := findRealCaddy(t)
	if caddyBin == "" {
		t.Skip("real caddy binary not found; set ECU_CADDY to run adapt validation")
	}
	staticDir := t.TempDir()
	sites := []Site{
		{
			Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080", "127.0.0.1:8081"},
			LBPolicy: "least_conn", HTTPS: true, Compress: true,
			HealthURI: "/healthz", HealthIntv: "10s", HealthPort: 8080,
			FailDuration: "30s", MaxFails: 3,
			HeaderUp: []string{"X-Real-IP {remote_host}"}, HeaderDown: []string{"X-Frame-Options DENY"},
			TrustedProxies: []string{"192.168.1.0/24", "10.0.0.0/8"},
			LBRetries:      2, LBTryDuration: "5s",
			ACMEEmail: "ops@example.com", Metrics: true,
			LogIPMask: true, LogRollAt: "00:00", LogKeepFor: "90d", LogUncompressed: true,
		},
		{
			Domain: "api.example.com", Upstreams: []string{"127.0.0.1:9000"},
			HTTPS: true, Compress: true, StripPrefix: "/api", StickyCookie: "session",
		},
		{
			Domain: "static.example.com", StaticRoot: staticDir,
			HTTPS: true, Compress: true, TryFiles: "/index.html",
		},
		{
			Domain: "old.example.com", HTTPS: true, RedirTo: "https://new.example.com{uri}", RedirCode: 308,
			Header:        []string{"X-Frame-Options DENY"},
			BasicAuthUser: "admin", BasicAuthHash: "$2a$14$" + strings.Repeat("a", 53),
		},
		{
			Domain: "auth.example.com", Upstreams: []string{"127.0.0.1:7000"}, HTTPS: true,
			ForwardAuthURL: "https://auth.local", ForwardAuthURI: "/oauth2/auth",
		},
	}
	src, err := GenerateCaddyfileWithOptions(sites, t.TempDir(), GlobalOptions{MetricsPerHost: true})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, want := range []string{
		"metrics {\n        per_host\n    }", "handle_path /api/* {", "lb_policy cookie session",
		"health_port 8080", "fail_duration 30s", "max_fails 3", "header_up X-Real-IP {remote_host}",
		"trusted_proxies 192.168.1.0/24 10.0.0.0/8", "lb_retries 2", "lb_try_duration 5s",
		"redir * https://new.example.com{uri} 308", "basic_auth {", "forward_auth https://auth.local {",
		"root * ", "try_files {path} /index.html", "tls ops@example.com", "metrics\n",
		"roll_at 00:00", "roll_keep_for 90d", "roll_uncompressed", "ip_mask 16 32",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("generated Caddyfile missing %q:\n%s", want, src)
		}
	}
	// 用官方二进制真实 /adapt 校验全部字段
	cfFile := filepath.Join(t.TempDir(), "Caddyfile")
	if err := os.WriteFile(cfFile, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(caddyBin, "adapt", "--config", cfFile, "--adapter", "caddyfile")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("caddy adapt rejected generated Caddyfile: %v\n%s\n---\n%s", err, out, src)
	}
	var adapted json.RawMessage = out
	parsed, err := SitesFromConfig(adapted)
	if err != nil {
		t.Fatalf("SitesFromConfig(adapted) err: %v", err)
	}
	// 未合并镜像前先校验嵌套 subroute（handle_path）下的 compress 与粘性会话回读
	for _, s := range parsed {
		if s.Domain == "api.example.com" {
			if !s.Compress {
				t.Fatalf("compress lost when handle_path nested subroute present: %+v", s)
			}
			if s.StickyCookie != "session" || s.LBPolicy != "cookie" {
				t.Fatalf("sticky cookie not parsed back: %+v", s)
			}
		}
	}
	// 运行时 currentSites() 会用本地镜像补齐无法从 JSON 还原的字段（metrics / 日志脱敏 / 压缩等）
	parsed = MergeSitesWithMirror(parsed, sites)
	byDomain := map[string]Site{}
	for _, s := range parsed {
		byDomain[s.Domain] = s
	}
	app, ok := byDomain["app.example.com"]
	if !ok {
		t.Fatalf("app.example.com not parsed back: %+v", parsed)
	}
	if app.HealthURI != "/healthz" || app.HealthPort != 8080 || app.HealthIntv != "10s" ||
		app.FailDuration != "30s" || app.MaxFails != 3 || app.LBRetries != 2 || app.LBTryDuration != "5s" ||
		len(app.HeaderUp) != 1 || len(app.TrustedProxies) != 2 || !app.Metrics || !app.LogIPMask {
		t.Fatalf("round-trip lost advanced fields: %+v", app)
	}
	old, ok := byDomain["old.example.com"]
	if !ok || old.RedirCode != 308 || !strings.Contains(old.RedirTo, "new.example.com") {
		t.Fatalf("redirect site not parsed back: %+v", old)
	}
	st, ok := byDomain["static.example.com"]
	if !ok || st.StaticRoot == "" {
		t.Fatalf("static site not parsed back: %+v", st)
	}
}

func TestGenerateACMECertificateBlocks(t *testing.T) {
	sites := []Site{
		{Domain: "dns.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true, ACMEEmail: "me@example.com", ACMEDNS: "alidns", TLSResolvers: "223.5.5.5 1.1.1.1"},
	}
	src, err := GenerateCaddyfile(sites, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tls me@example.com {", "dns alidns", "resolvers 223.5.5.5 1.1.1.1"} {
		if !strings.Contains(src, want) {
			t.Fatalf("missing %q in:\n%s", want, src)
		}
	}
	// 解析器缺少 DNS-01 时必须拒绝
	bad := []Site{{Domain: "x.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true, TLSResolvers: "223.5.5.5"}}
	if err := ValidateSite(bad[0]); err == nil {
		t.Fatal("resolvers without dns must be rejected")
	}
}

func TestValidateAdvancedSite(t *testing.T) {
	base := Site{Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true}
	cases := []struct {
		name string
		mod  func(*Site)
		ok   bool
	}{
		{"base", func(s *Site) {}, true},
		{"bad header line", func(s *Site) { s.HeaderUp = []string{"X-Evil value; rm -rf"} }, false},
		{"bad header brace", func(s *Site) { s.HeaderUp = []string{"X-Evil } site { "} }, false},
		{"bad header injection", func(s *Site) { s.HeaderDown = []string{"X-A \"quoted\""} }, false},
		{"bad prefix", func(s *Site) { s.StripPrefix = "api/" }, false},
		{"bad prefix space", func(s *Site) { s.StripPrefix = "/a b" }, false},
		{"bad trusted proxy", func(s *Site) { s.TrustedProxies = []string{"not-an-ip"} }, false},
		{"bad cookie name", func(s *Site) { s.StickyCookie = "bad name;" }, false},
		{"bad duration", func(s *Site) { s.FailDuration = "30" }, false},
		{"bad redir code", func(s *Site) { s.RedirCode = 200 }, false},
		{"bad redir target", func(s *Site) { s.RedirTo = "javascript:alert(1)" }, false},
		{"static without upstreams", func(s *Site) { s.Upstreams = nil; s.StaticRoot = t.TempDir() }, true},
		{"empty no upstreams", func(s *Site) { s.Upstreams = nil }, false},
		{"bad acme email", func(s *Site) { s.ACMEEmail = "not-an-email" }, false},
		{"bad acme dns", func(s *Site) { s.ACMEDNS = "Bad Provider" }, false},
		{"bad roll at", func(s *Site) { s.LogRollAt = "25:00" }, false},
		{"basic auth without password", func(s *Site) { s.BasicAuthUser = "admin" }, false},
		{"basic auth valid hash", func(s *Site) {
			s.BasicAuthUser = "admin"
			s.BasicAuthHash = "$2a$14$" + strings.Repeat("a", 53)
		}, true},
		{"forward auth bad url", func(s *Site) { s.ForwardAuthURL = "auth.local" }, false},
	}
	for _, c := range cases {
		s := base
		s.Upstreams = append([]string(nil), base.Upstreams...)
		c.mod(&s)
		err := ValidateSite(s)
		if c.ok && err != nil {
			t.Fatalf("%s: expected valid, got %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Fatalf("%s: expected error", c.name)
		}
	}
}

func TestCheckCaddyfileSyntax(t *testing.T) {
	good := "app.example.com {\n    reverse_proxy 127.0.0.1:8080 {\n        lb_policy least_conn\n    }\n    encode zstd gzip\n}\n"
	r := CheckCaddyfileSyntax(good)
	if !r.OK || len(r.Errors) != 0 {
		t.Fatalf("valid config reported errors: %+v", r)
	}
	if r.Directives != 3 {
		t.Fatalf("expected 3 directives, got %d", r.Directives)
	}
	r = CheckCaddyfileSyntax("app.example.com {\n    reverse_proxy 127.0.0.1:8080\n")
	if r.OK || len(r.Errors) == 0 {
		t.Fatalf("missing brace must fail: %+v", r)
	}
	r = CheckCaddyfileSyntax("app.example.com {\n    respond \"hi\n}\n")
	if r.OK {
		t.Fatalf("unterminated quote must fail: %+v", r)
	}
	r = CheckCaddyfileSyntax("app.example.com {\n    frobnicate on\n}\n")
	if !r.OK || len(r.Warnings) != 1 {
		t.Fatalf("unknown directive should warn only: %+v", r)
	}
	r = CheckCaddyfileSyntax(`{"apps":{}}`)
	if !r.OK || r.Format != "json" {
		t.Fatalf("valid json not accepted: %+v", r)
	}
	r = CheckCaddyfileSyntax("}\n")
	if r.OK {
		t.Fatalf("stray closing brace must fail")
	}
}

func writeAccessLog(t *testing.T, dir string, lines []string) {
	t.Helper()
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "access.log"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestComputeStats(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	mk := func(ts time.Time, host, uri string, status int, dur float64, size int) string {
		b, _ := json.Marshal(map[string]any{
			"level": "info", "ts": float64(ts.UnixNano()) / 1e9, "msg": "handled request",
			"status": status, "duration": dur, "size": size,
			"request": map[string]any{"host": host, "uri": uri, "method": "GET", "client_ip": "127.0.0.1"},
		})
		return string(b)
	}
	var lines []string
	// 24h 内：api 4 条（1 个 500），静态 2 条 200；另有 10 天前 1 条（只应出现在 30d）
	for i := 0; i < 4; i++ {
		st := 200
		if i == 3 {
			st = 500
		}
		lines = append(lines, mk(now.Add(-time.Duration(i+1)*time.Minute), "api.example.com", "/v1/items", st, float64(i+1)*0.01, 100))
	}
	lines = append(lines, mk(now.Add(-2*time.Hour), "static.example.com", "/index.html", 200, 0.005, 50))
	lines = append(lines, mk(now.Add(-3*time.Hour), "static.example.com", "/index.html", 301, 0.001, 0))
	lines = append(lines, mk(now.AddDate(0, 0, -10), "api.example.com", "/old", 404, 0.02, 10))
	writeAccessLog(t, dir, lines)

	s := ComputeStats(dir, "24h", now)
	if s.Total != 6 {
		t.Fatalf("24h total = %d, want 6", s.Total)
	}
	if s.Status2xx != 4 || s.Status3xx != 1 || s.Status5xx != 1 || s.Status4xx != 0 {
		t.Fatalf("status classes wrong: %+v", s)
	}
	if s.ErrorCount != 1 || s.ErrorRate <= 0 {
		t.Fatalf("error metrics wrong: %+v", s)
	}
	if s.P95MS <= 0 || s.AvgMS <= 0 {
		t.Fatalf("latency metrics wrong: %+v", s)
	}
	if len(s.Buckets) != 24 {
		t.Fatalf("24h buckets = %d", len(s.Buckets))
	}
	if len(s.TopPaths) == 0 || s.TopPaths[0].Path != "/v1/items" || s.TopPaths[0].Requests != 4 {
		t.Fatalf("top paths wrong: %+v", s.TopPaths)
	}
	if len(s.Sites) != 2 || s.Sites[0].Host != "api.example.com" || s.Sites[0].Requests != 4 {
		t.Fatalf("sites wrong: %+v", s.Sites)
	}
	s30 := ComputeStats(dir, "30d", now)
	if s30.Total != 7 || len(s30.Buckets) != 30 {
		t.Fatalf("30d aggregation wrong: total=%d buckets=%d", s30.Total, len(s30.Buckets))
	}
	s7 := ComputeStats(dir, "7d", now)
	if s7.Total != 6 || len(s7.Buckets) != 7 {
		t.Fatalf("7d aggregation wrong: total=%d buckets=%d", s7.Total, len(s7.Buckets))
	}
	// 校验 P95 计算：耗时 0.01..0.04 秒 → P95 应接近 0.04s = 40ms（整体 6 条中含 1ms 301）
	if s.P95MS < 35 || s.P95MS > 41 {
		t.Fatalf("p95 = %v, want ~40ms", s.P95MS)
	}
}

func TestReadAccessLogTailAndGzipRotation(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	oldLine := `{"level":"info","ts":` + bigFloat(now.Add(-48*time.Hour)) + `,"msg":"handled request","status":200,"duration":0.02,"request":{"host":"old.example.com","uri":"/a","method":"GET"}}`
	var gzBuf bytes.Buffer
	gz := gzip.NewWriter(&gzBuf)
	_, _ = gz.Write([]byte(oldLine + "\n"))
	_ = gz.Close()
	if err := os.WriteFile(filepath.Join(dir, "access-2026-12-28T00-00-00.000.log.gz"), gzBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	writeAccessLog(t, dir, []string{
		`{"level":"info","ts":` + bigFloat(now.Add(-time.Minute)) + `,"msg":"handled request","status":200,"duration":0.05,"size":12,"request":{"host":"api.example.com","uri":"/x?y=1","method":"POST","client_ip":"1.2.3.4"}}`,
		`{"level":"warn","ts":` + bigFloat(now.Add(-30*time.Second)) + `,"msg":"something odd"}`,
	})
	entries, total := ReadAccessLogTail(dir, 10, "", "")
	if total != 3 || len(entries) != 3 {
		t.Fatalf("tail entries=%d total=%d", len(entries), total)
	}
	if entries[0].Host != "old.example.com" {
		t.Fatalf("rotated log not read in chronological order: %+v", entries[0])
	}
	if entries[1].Status != 200 || entries[1].Host != "api.example.com" || entries[1].URI != "/x?y=1" || entries[1].Method != "POST" || entries[1].ClientIP != "1.2.3.4" {
		t.Fatalf("access entry parse wrong: %+v", entries[1])
	}
	if entries[2].Level != "WARN" {
		t.Fatalf("level filter data wrong: %+v", entries[2])
	}
	filtered, _ := ReadAccessLogTail(dir, 10, "warn", "")
	if len(filtered) != 1 || filtered[0].Msg != "something odd" {
		t.Fatalf("level filter wrong: %+v", filtered)
	}
	q, _ := ReadAccessLogTail(dir, 10, "", "api.example")
	if len(q) != 1 || q[0].Host != "api.example.com" {
		t.Fatalf("query filter wrong: %+v", q)
	}
	// 统计应包含 gz 轮转文件中的旧记录（30d 窗口）
	st := ComputeStats(dir, "30d", now)
	if st.Total != 2 || st.LogFiles != 2 {
		t.Fatalf("stats should include gz rotation: total=%d files=%d", st.Total, st.LogFiles)
	}
}

func bigFloat(t time.Time) string {
	b, _ := json.Marshal(float64(t.UnixNano()) / 1e9)
	return string(b)
}

func TestScanCertsAndExport(t *testing.T) {
	// 隔离用户真实的 Caddy 证书存储（Windows %AppData%\Caddy 等），避免本机已有证书干扰断言。
	t.Setenv("AppData", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	storeDir := t.TempDir()
	certDir := filepath.Join(storeDir, "certificates", "acme-v02.api.letsencrypt.org-directory", "test")
	if err := os.MkdirAll(certDir, 0o700); err != nil {
		t.Fatal(err)
	}
	mkCert := func(file string, dns []string, issuerOrg, issuerCN string, notAfter time.Time) {
		caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		caTpl := &x509.Certificate{
			SerialNumber:          big.NewInt(1),
			Subject:               pkix.Name{Organization: []string{issuerOrg}, CommonName: issuerCN},
			NotBefore:             notAfter.AddDate(-1, 0, 0),
			NotAfter:              notAfter.AddDate(1, 0, 0),
			IsCA:                  true,
			BasicConstraintsValid: true,
			KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		}
		caDER, err := x509.CreateCertificate(rand.Reader, caTpl, caTpl, &caKey.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		caCert, err := x509.ParseCertificate(caDER)
		if err != nil {
			t.Fatal(err)
		}
		key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		tpl := &x509.Certificate{
			SerialNumber: big.NewInt(time.Now().UnixNano()),
			Subject:      pkix.Name{CommonName: dns[0]},
			DNSNames:     dns,
			NotBefore:    notAfter.AddDate(0, 0, -60),
			NotAfter:     notAfter,
			KeyUsage:     x509.KeyUsageDigitalSignature,
			ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		}
		der, err := x509.CreateCertificate(rand.Reader, tpl, caCert, &key.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
		if err := os.WriteFile(filepath.Join(certDir, file), pemBytes, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	mkCert("app.example.com.crt", []string{"app.example.com", "www.app.example.com"}, "Let's Encrypt", "R11", now.AddDate(0, 0, 20))
	mkCert("wild.example.com.crt", []string{"*.wild.example.com"}, "Caddy Local Authority", "Caddy Local CA", now.AddDate(0, 0, 200))

	cfg := &Config{DataDir: t.TempDir()}
	res := ScanCerts(cfg, Settings{StorageDir: storeDir}, now)
	if len(res.Items) != 2 {
		t.Fatalf("expected 2 certs, got %+v", res.Items)
	}
	if res.Items[0].Primary != "app.example.com" || res.Items[0].Issuer != "Let's Encrypt R11" || res.Items[0].LocalCA || res.Items[0].DaysLeft < 19 || res.Items[0].DaysLeft > 20 {
		t.Fatalf("unexpected first cert: %+v", res.Items[0])
	}
	if !res.Items[1].LocalCA || res.Items[1].Issuer != "Caddy Local CA" || !certMatchesDomain(res.Items[1], "api.wild.example.com") || certMatchesDomain(res.Items[1], "a.b.wild.example.com") {
		t.Fatalf("wildcard matching wrong: %+v", res.Items[1])
	}
	pemOut, err := ExportCertPEM(cfg, Settings{StorageDir: storeDir}, "www.app.example.com", now)
	if err != nil || !strings.Contains(string(pemOut), "BEGIN CERTIFICATE") {
		t.Fatalf("export failed: %v", err)
	}
	if _, err := ExportCertPEM(cfg, Settings{StorageDir: storeDir}, "nope.example.com", now); err == nil {
		t.Fatal("expected error for missing cert")
	}
}
