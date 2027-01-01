package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// 站点地址规范化：去掉误粘贴的协议/末尾斜杠、全角符号、大小写差异，裸 IPv6 补方括号。
func TestCanonicalSiteDomainNormalization(t *testing.T) {
	cases := map[string]string{
		"":                           "",
		"app.example.com":            "app.example.com",
		"  HTTPS://App.Example.COM/ ": "app.example.com",
		"https://app.example.com///": "app.example.com",
		"app。example。com":           "app.example.com",
		"APP.Example.com：8443":       "app.example.com:8443",
		"localhost:8080":             "localhost:8080",
		"192.168.1.10:8080":          "192.168.1.10:8080",
		"2001:DB8::1":                "[2001:db8::1]",
		"[2001:DB8::1]:8443":         "[2001:db8::1]:8443",
		"[::1]:8080":                 "[::1]:8080",
		"https://":                   "",
		"*.Example.com":              "*.example.com",
	}
	for in, want := range cases {
		if got := canonicalSiteDomain(in); got != want {
			t.Errorf("canonicalSiteDomain(%q) = %q, want %q", in, got, want)
		}
	}
}

// 规范化后的站点地址能直接通过后端白名单校验；明显错误的地址仍被拒绝。
func TestNormalizedSiteDomainPassesValidation(t *testing.T) {
	for _, raw := range []string{
		" HTTPS://App.Example.com/ ", "app。example。com", "2001:DB8::1", "[2001:db8::1]:8443", "*.Example.com",
	} {
		s := Site{Domain: raw, Upstreams: []string{"127.0.0.1:8080"}}
		normalizeSite(&s)
		if err := ValidateSite(s); err != nil {
			t.Errorf("normalize+validate %q -> %q failed: %v", raw, s.Domain, err)
		}
	}
	for _, raw := range []string{"", "bad domain", "app.example.com/path", "256.1.1.1", "app.example.com:99999"} {
		s := Site{Domain: raw, Upstreams: []string{"127.0.0.1:8080"}}
		normalizeSite(&s)
		if err := ValidateSite(s); err == nil {
			t.Errorf("expected %q to be rejected after normalization (got domain %q)", raw, s.Domain)
		}
	}
}

// 前端新交互接线与样式检查：字段级报错、数字范围、hash 路由、未保存保护。
func TestInputUxFixesWiring(t *testing.T) {
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	indexHTML, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	styleCSS, err := os.ReadFile("web/style.css")
	if err != nil {
		t.Fatal(err)
	}
	js := string(appJS)
	for _, want := range []string{
		"function normalizeSiteDomainInput", "function siteDomainError", "function setFieldError",
		"function checkDomainField", "function mapSiteErrorToField",
		"const ADV_NUM_RANGES", "maxlength=\"72\"",
		"function restorePageFromHash", "addEventListener('hashchange'", "beforeunload",
		"function confirmDiscard", "function bindDirtyTracking", "restorePageFromHash();",
		"未保存的更改", "放弃修改",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("web/app.js missing %q", want)
		}
	}
	// 高级选项数字字段必须带 min/max 约束
	for _, want := range []string{`min="${rng.min}"`, `max="${rng.max}"`, `step="1"`} {
		if !strings.Contains(js, want) {
			t.Errorf("web/app.js numeric constraint wiring missing %q", want)
		}
	}
	// 域名输入框必须接入站点地址错误映射
	for _, id := range []string{`'fDomain'`, `'abDomain'`} {
		if !strings.Contains(js, id) {
			t.Errorf("web/app.js missing domain field %s", id)
		}
	}
	if !strings.Contains(string(indexHTML), `data-change="save-settings"`) {
		t.Error("web/index.html missing delegated change handlers for settings")
	}
	css := string(styleCSS)
	for _, want := range []string{".field-err{", ".input.invalid", "--text-3:#667085"} {
		if !strings.Contains(css, want) {
			t.Errorf("web/style.css missing %q", want)
		}
	}
}

// 用 node 执行前端域名规范化与校验函数，确认与后端规则一致（无 node 环境时跳过）。
func TestSiteDomainFrontendValidation(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skip JS validator execution test")
	}
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(appJS)
	extract := func(startMark, endMark string) string {
		s := strings.Index(src, startMark)
		e := strings.Index(src, endMark)
		if s < 0 || e < 0 || e <= s {
			t.Fatalf("web/app.js missing markers %q/%q", startMark, endMark)
		}
		return src[s:e]
	}
	validators := extract("// chip-validators:start", "// chip-validators:end")
	helpers := extract("// site-input-helpers:start", "// site-input-helpers:end")

	script := validators + "\n" + helpers + `
const assert = (cond, msg) => { if (!cond) { console.error('FAIL: ' + msg); process.exitCode = 1; } };
const norm = [
  [' HTTPS://App.Example.com/ ', 'app.example.com'],
  ['app。example。com', 'app.example.com'],
  ['APP.Example.com：8443', 'app.example.com:8443'],
  ['https://app.example.com///', 'app.example.com'],
  ['2001:DB8::1', '[2001:db8::1]'],
  ['[2001:db8::1]:8443', '[2001:db8::1]:8443'],
  ['', '']
];
for (const [inp, want] of norm) assert(normalizeSiteDomainInput(inp) === want, 'normalize ' + JSON.stringify(inp) + ' -> ' + normalizeSiteDomainInput(inp));
const ok = ['app.example.com', 'https://app.example.com/', '*.example.com', 'localhost', 'localhost:8080', '192.168.1.10', '192.168.1.10:8080', '[::1]:8080', '2001:db8::1', 'app.example.com:8443'];
for (const d of ok) assert(siteDomainError(d) === '', 'expected valid: ' + d + ' -> ' + siteDomainError(d));
const bad = ['', 'bad domain', 'app.example.com/path', 'app.example.com:99999', 'app.example.com:0', 'app.example.com:http', '192.168.001.1', '256.1.1.1', '[::1', ':::1', 'app..example.com', 'a"b.example.com'];
for (const d of bad) assert(siteDomainError(d) !== '', 'expected invalid: ' + d);
assert(siteDomainError('bad domain') === '域名不能包含空格、引号或花括号等特殊字符', 'space error key');
assert(siteDomainError('app.example.com:99999') === '端口需为 1–65535 的数字', 'port error key');
`
	cmd := exec.Command(node, "-")
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("frontend domain validation checks failed: %v\n%s", err, out)
	}
}
