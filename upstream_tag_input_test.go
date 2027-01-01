package main

import (
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// 上游地址与 IP 白名单/黑名单共用多值标签输入组件（同一份前端代码，按 kind 区分校验规则）。
func TestUpstreamTagInputWiring(t *testing.T) {
	idx, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(idx)
	for _, want := range []string{
		`<div class="chips-field" id="fUpstreams"></div>`,
		`<div class="chips-field" id="abUpstreams"></div>`,
		`data-i18n="上游地址（可填多个）"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("web/index.html missing upstream tag input markup %q", want)
		}
	}
	for _, gone := range []string{
		`<input class="input mono" id="fUpstreams"`,
		`<input class="input mono" id="abUpstreams"`,
	} {
		if strings.Contains(html, gone) {
			t.Fatalf("web/index.html still has plain input for upstreams: %q", gone)
		}
	}

	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := string(appJS)
	for _, want := range []string{
		"function normalizeUpstreamToken(",
		"function validUpstreamToken(",
		"function checkChipFields(",
		"bindChipField('fUpstreams', { kind: 'upstream'",
		"bindChipField('abUpstreams', { kind: 'upstream'",
		"getChipValues('fUpstreams')",
		"getChipValues('abUpstreams')",
		`"上游地址（可填多个）": "Upstreams (one or more)"`,
		`"{label}格式不正确：": "Invalid {label}: "`,
	} {
		if !strings.Contains(app, want) {
			t.Fatalf("web/app.js missing upstream tag input logic %q", want)
		}
	}
	for _, gone := range []string{
		"document.getElementById('fUpstreams').value",
		"document.getElementById('abUpstreams').value",
	} {
		if strings.Contains(app, gone) {
			t.Fatalf("web/app.js still reads upstreams from plain input: %q", gone)
		}
	}
}

// 用 node 直接执行前端纯校验函数，确保标签输入的合法/非法判定与后端规则一致。
// 环境没有 node 时跳过，不影响 CI 的 Go 检查。
func TestChipValidatorsMatchBackend(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skip JS validator execution test")
	}
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(appJS)
	start := strings.Index(src, "// chip-validators:start")
	end := strings.Index(src, "// chip-validators:end")
	if start < 0 || end < 0 || end <= start {
		t.Fatal("web/app.js missing chip-validators markers")
	}
	validators := src[start:end]

	script := validators + `
const assert = (cond, msg) => { if (!cond) { console.error('FAIL: ' + msg); process.exitCode = 1; } };
const upOk = ['127.0.0.1:8080', 'localhost:3000', 'backend:9000', '[::1]:8080', '[::1]', '192.168.1.10', 'my_host:8080', 'http://127.0.0.1:8080/', 'https://app.local:8443///'];
for (const t of upOk) assert(validUpstreamToken(t), 'expected valid upstream: ' + t);
const upBad = ['127.0.0.1:99999', '127.0.0.1:0', '127.0.0.1:080', '[::1', '[::1]:99999', '::1:8080', '2001:db8::1', '127.0.0.1:8080/path', '192.168.001.1:80', 'a..b:80', ':8080', 'backend:', '-bad:80', 'bad-:80', 'http://', 'http://127.0.0.1:8080/api'];
for (const t of upBad) assert(!validUpstreamToken(t), 'expected invalid upstream: ' + t);
assert(normalizeUpstreamToken('  https://127.0.0.1:8080/// ') === '127.0.0.1:8080', 'normalize upstream URL');
const ipOk = ['192.168.3.0/24', '203.0.113.10', '10.0.0.0/8', '::1', '2001:db8::1', '[::1]', '::ffff:192.168.1.1', 'fe80::'];
for (const t of ipOk) assert(validIPToken(t), 'expected valid IP: ' + t);
const ipBad = ['192.168.001.1', ':::1', '1.2.3.4/33', '1.2.3.4/024', ':::', '1::2::3', '256.1.1.1', '10.0.0.0/8/9', '1.2.3.4/', '1:2:3:4:5:6:7:8:9', '1:2:3:4:5:6:7::8', '1.2.3', 'fe80::1%eth0', '999.1.1.1'];
for (const t of ipBad) assert(!validIPToken(t), 'expected invalid IP: ' + t);
`
	cmd := exec.Command(node, "-")
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("frontend validator checks failed: %v\n%s", err, out)
	}
}

// 后端接收标签式多值输入时同样按逗号/分号/空白拆分；完整 URL 仍应被拒绝（不在后端做静默改写）。
func TestNormalizeSiteUpstreamsSeparators(t *testing.T) {
	s := Site{
		Domain:    "app.example.com",
		Upstreams: []string{"127.0.0.1:8080, 127.0.0.1:8081;backend:9000", "[::1]:8080"},
	}
	normalizeSite(&s)
	want := []string{"127.0.0.1:8080", "127.0.0.1:8081", "backend:9000", "[::1]:8080"}
	if !reflect.DeepEqual(s.Upstreams, want) {
		t.Fatalf("Upstreams = %#v, want %#v", s.Upstreams, want)
	}
	if err := ValidateSite(s); err != nil {
		t.Fatalf("ValidateSite() error = %v", err)
	}

	bad := Site{Domain: "app.example.com", Upstreams: []string{"http://127.0.0.1:8080"}}
	normalizeSite(&bad)
	if err := ValidateSite(bad); err == nil {
		t.Fatal("ValidateSite() should reject raw URL upstream")
	}
}
