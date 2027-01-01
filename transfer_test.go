package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func postWithCSRF(t *testing.T, srv *Server, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Host = "127.0.0.1:8090"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", "test-csrf")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func get(t *testing.T, srv *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = "127.0.0.1:8090"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

// 导出：Caddyfile 原文与配置包（站点 + 可移植偏好），且不泄露密码哈希等本机敏感字段。
func TestExportCaddyfileAndBundle(t *testing.T) {
	fake := &fakeCaddyAdmin{config: proxyJSON("app.example.com", "127.0.0.1:8080"), adaptResult: json.RawMessage(`{}`)}
	ts := fake.start(t)
	srv, app := newTestAppServer(t, ts.URL)

	src := "# 我的备注\napp.example.com {\n\treverse_proxy 127.0.0.1:8080\n}\n"
	if err := app.store.WriteCaddyfile(src); err != nil {
		t.Fatal(err)
	}
	mirror, _ := json.Marshal([]Site{{Domain: "app.example.com", Upstreams: []string{"127.0.0.1:8080"}}})
	if err := app.store.WriteSitesMirror(mirror); err != nil {
		t.Fatal(err)
	}
	if err := app.store.UpdateSettings(func(s *Settings) { s.MetricsPerHost = true; s.KeepRunningOnExit = true }); err != nil {
		t.Fatal(err)
	}

	rec := get(t, srv, "/api/export/caddyfile")
	if rec.Code != http.StatusOK {
		t.Fatalf("export caddyfile status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != src {
		t.Fatalf("exported caddyfile mismatch: %q", rec.Body.String())
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, ".caddyfile") || !strings.Contains(cd, "attachment") {
		t.Fatalf("unexpected Content-Disposition: %q", cd)
	}

	rec = get(t, srv, "/api/export/bundle")
	if rec.Code != http.StatusOK {
		t.Fatalf("export bundle status = %d, body=%s", rec.Code, rec.Body.String())
	}
	raw := rec.Body.String()
	for _, leak := range []string{"password", "Password", "secret"} {
		if strings.Contains(raw, leak) {
			t.Fatalf("bundle must not contain %q: %s", leak, raw)
		}
	}
	var bundle ExportBundle
	if err := json.Unmarshal(rec.Body.Bytes(), &bundle); err != nil {
		t.Fatalf("invalid bundle JSON: %v", err)
	}
	if bundle.App != exportBundleApp || bundle.Schema != exportBundleSchema {
		t.Fatalf("unexpected header: %+v", bundle)
	}
	if len(bundle.Sites) != 1 || bundle.Sites[0].Domain != "app.example.com" {
		t.Fatalf("unexpected sites: %+v", bundle.Sites)
	}
	if bundle.Caddyfile != src {
		t.Fatalf("bundle caddyfile mismatch: %q", bundle.Caddyfile)
	}
	if bundle.Settings == nil || !bundle.Settings.MetricsPerHost || !bundle.Settings.KeepRunningOnExit {
		t.Fatalf("exported settings lost: %+v", bundle.Settings)
	}
	if bundle.ExportedAt == "" || bundle.AppVersion == "" {
		t.Fatalf("missing metadata: %+v", bundle)
	}
}

// 没有任何站点且未写入过源码时，导出 Caddyfile 返回可读错误；配置包仍可导出空站点列表。
func TestExportEmptyState(t *testing.T) {
	fake := &fakeCaddyAdmin{config: json.RawMessage(`{}`), adaptResult: json.RawMessage(`{}`)}
	ts := fake.start(t)
	srv, _ := newTestAppServer(t, ts.URL)

	rec := get(t, srv, "/api/export/caddyfile")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "没有可导出的 Caddyfile") {
		t.Fatalf("expected 400 with readable error, got %d %s", rec.Code, rec.Body.String())
	}
	rec = get(t, srv, "/api/export/bundle")
	if rec.Code != http.StatusOK {
		t.Fatalf("empty bundle should succeed, got %d", rec.Code)
	}
	var bundle ExportBundle
	if err := json.Unmarshal(rec.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	if bundle.Sites == nil || len(bundle.Sites) != 0 {
		t.Fatalf("expected empty sites array, got %#v", bundle.Sites)
	}
}

// 导入 Caddyfile：经 /adapt 预检 → /load 热加载 → 缓存源码并同步站点镜像；空内容与预检失败被拒。
func TestImportCaddyfile(t *testing.T) {
	fake := &fakeCaddyAdmin{config: json.RawMessage(`{}`), adaptResult: proxyJSON("imported.example.com", "127.0.0.1:8080")}
	ts := fake.start(t)
	srv, app := newTestAppServer(t, ts.URL)

	src := "# 导入备注\nimported.example.com {\n\treverse_proxy 127.0.0.1:8080\n}\n"
	body, _ := json.Marshal(map[string]string{"caddyfile": src})
	rec := postWithCSRF(t, srv, "/api/import/caddyfile", string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("import status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK    bool   `json:"ok"`
		Sites []Site `json:"sites"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.OK || len(resp.Sites) != 1 || resp.Sites[0].Domain != "imported.example.com" {
		t.Fatalf("unexpected import response: %+v", resp)
	}
	if got, _ := app.store.ReadCaddyfile(); got != src {
		t.Fatalf("caddyfile not stored: %q", got)
	}
	fake.mu.Lock()
	loads := fake.loadCalls
	fake.mu.Unlock()
	if loads != 1 {
		t.Fatalf("expected 1 load call, got %d", loads)
	}

	rec = postWithCSRF(t, srv, "/api/import/caddyfile", `{"caddyfile":"   \n"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "内容不能为空") {
		t.Fatalf("empty caddyfile should be rejected: %d %s", rec.Code, rec.Body.String())
	}

	fake.mu.Lock()
	fake.adaptErr = errors.New("Caddyfile:1: unrecognized directive")
	fake.mu.Unlock()
	rec = postWithCSRF(t, srv, "/api/import/caddyfile", `{"caddyfile":"broken.example.com {\n  nope\n}"}`)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "预检未通过") {
		t.Fatalf("adapt failure should surface preflight error: %d %s", rec.Code, rec.Body.String())
	}
	fake.mu.Lock()
	loadsAfter := fake.loadCalls
	fake.mu.Unlock()
	if loadsAfter != 1 {
		t.Fatalf("failed adapt must not load config, loads=%d", loadsAfter)
	}
}

// 导入应用配置包：校验站点 → 生成 Caddyfile → 热加载 → 恢复镜像与可移植偏好；非法内容分别报错且不落盘。
func TestImportBundle(t *testing.T) {
	fake := &fakeCaddyAdmin{config: json.RawMessage(`{}`), adaptResult: json.RawMessage(`{}`)}
	ts := fake.start(t)
	srv, app := newTestAppServer(t, ts.URL)
	staticRoot := t.TempDir()

	bundle := ExportBundle{
		App:    exportBundleApp,
		Schema: exportBundleSchema,
		Sites: []Site{
			{Domain: "demo.local", Upstreams: []string{"127.0.0.1:8081"}, Compress: true},
			{Domain: "static.local", StaticRoot: staticRoot},
		},
		Settings: &ExportSettings{MetricsPerHost: true, AutoSnapshot: true, KeepRunningOnExit: true},
	}
	body, _ := json.Marshal(bundle)
	rec := postWithCSRF(t, srv, "/api/import/bundle", string(body))
	if rec.Code != http.StatusOK {
		t.Fatalf("import bundle status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK    bool   `json:"ok"`
		Sites []Site `json:"sites"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if !resp.OK || len(resp.Sites) != 2 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	mirror := srv.readMirrorSites()
	if len(mirror) != 2 || mirror[0].Domain != "demo.local" || mirror[1].Domain != "static.local" {
		t.Fatalf("mirror not restored: %+v", mirror)
	}
	src, _ := app.store.ReadCaddyfile()
	if !strings.Contains(src, "demo.local") || !strings.Contains(src, "static.local") || !strings.Contains(src, "per_host") {
		t.Fatalf("generated caddyfile missing expected content:\n%s", src)
	}
	st := app.store.GetSettings()
	if !st.MetricsPerHost || !st.AutoSnapshot || !st.KeepRunningOnExit {
		t.Fatalf("portable settings not restored: %+v", st)
	}

	// 缺少 settings 的包保留本机偏好
	if err := app.store.UpdateSettings(func(s *Settings) { s.MetricsPerHost = false; s.KeepRunningOnExit = false }); err != nil {
		t.Fatal(err)
	}
	noSettings := `{"app":"EasyCaddyUI","schema":1,"sites":[{"domain":"only.local","upstreams":["127.0.0.1:9000"]}]}`
	rec = postWithCSRF(t, srv, "/api/import/bundle", noSettings)
	if rec.Code != http.StatusOK {
		t.Fatalf("bundle without settings should succeed: %d %s", rec.Code, rec.Body.String())
	}
	st = app.store.GetSettings()
	if st.MetricsPerHost || st.KeepRunningOnExit {
		t.Fatalf("existing settings should be preserved: %+v", st)
	}

	// 各类非法输入不落盘
	fake.mu.Lock()
	loadsBefore := fake.loadCalls
	fake.mu.Unlock()
	cases := []struct {
		name string
		body string
		want string
	}{
		{"wrong app", `{"app":"OtherApp","schema":1,"sites":[]}`, "不是 EasyCaddyUI 的配置包"},
		{"schema", `{"app":"EasyCaddyUI","schema":9,"sites":[]}`, "不支持的配置包版本"},
		{"invalid site", `{"app":"EasyCaddyUI","schema":1,"sites":[{"domain":"bad domain","upstreams":["127.0.0.1:80"]}]}`, "校验失败"},
		{"duplicate", `{"app":"EasyCaddyUI","schema":1,"sites":[{"domain":"a.local","upstreams":["127.0.0.1:80"]},{"domain":"A.LOCAL","upstreams":["127.0.0.1:81"]}]}`, "重复站点"},
		{"bad json", `{not json`, "请求格式错误"},
	}
	for _, tc := range cases {
		rec = postWithCSRF(t, srv, "/api/import/bundle", tc.body)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s: expected 400 containing %q, got %d %s", tc.name, tc.want, rec.Code, rec.Body.String())
		}
	}
	fake.mu.Lock()
	loadsAfter := fake.loadCalls
	fake.mu.Unlock()
	if loadsAfter != loadsBefore {
		t.Fatalf("invalid imports must not load config (before=%d after=%d)", loadsBefore, loadsAfter)
	}
	if got := srv.readMirrorSites(); len(got) != 1 || got[0].Domain != "only.local" {
		t.Fatalf("invalid imports must not touch mirror: %+v", got)
	}
}

// Caddy 未运行时导入给出明确错误（不会半写入）。
func TestImportRequiresRunningCaddy(t *testing.T) {
	srv, app := newTestAppServer(t, "http://127.0.0.1:1")
	if err := app.store.WriteCaddyfile("old-config"); err != nil {
		t.Fatal(err)
	}
	rec := postWithCSRF(t, srv, "/api/import/caddyfile", `{"caddyfile":"a.local {\n\treverse_proxy 127.0.0.1:80\n}\n"}`)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "Caddy 未运行") {
		t.Fatalf("expected not-running error, got %d %s", rec.Code, rec.Body.String())
	}
	if got, _ := app.store.ReadCaddyfile(); got != "old-config" {
		t.Fatalf("failed import must keep previous caddyfile, got %q", got)
	}
}

// 前端接线与静态检查：导出导入按钮、弹窗、事件委托，无内联事件。
func TestTransferFrontendWiring(t *testing.T) {
	idx, _ := os.ReadFile("web/index.html")
	html := string(idx)
	for _, want := range []string{
		`data-act="export-caddyfile"`, `data-act="export-bundle"`,
		`data-act="open-import" data-arg="caddyfile"`, `data-act="open-import" data-arg="bundle"`,
		`id="importMask"`, `id="importText"`, `id="importFile"`, `data-act="confirm-import"`,
		`data-i18n="配置导出与导入"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("web/index.html missing %q", want)
		}
	}
	appJS, _ := os.ReadFile("web/app.js")
	app := string(appJS)
	for _, want := range []string{
		"async function downloadFromApi(", "async function exportConfig(",
		"function openImport(", "async function confirmImport(", "function localizeError(",
		"const ERROR_EXACT_EN = {", "function applyChipEdit(",
		"'export-caddyfile':", "'open-import':", "'confirm-import':", "'import-file':",
		"/api/export/caddyfile", "/api/export/bundle", "/api/import/caddyfile", "/api/import/bundle",
	} {
		if !strings.Contains(app, want) {
			t.Fatalf("web/app.js missing %q", want)
		}
	}
}

// 用 node 执行前端纯逻辑：标签就地编辑与应用配置错误英文化。
func TestChipEditAndErrorLocalizationInNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skip JS execution test")
	}
	appJS, _ := os.ReadFile("web/app.js")
	src := string(appJS)
	extract := func(startMark, endMark string) string {
		i := strings.Index(src, startMark)
		j := strings.Index(src, endMark)
		if i < 0 || j < 0 || j <= i {
			t.Fatalf("markers not found: %s .. %s", startMark, endMark)
		}
		return src[i : j+len(endMark)]
	}

	// 1) 就地编辑：规范化、去重合并、清空删除
	editBlock := extract("// chip-edit:start", "// chip-edit:end")
	editScript := editBlock + `
const norm = v => v.replace(/^https?:\/\//, '').replace(/\/+$/, '');
const eq = (a, b) => JSON.stringify(a) === JSON.stringify(b);
const cases = [
  [eq(applyChipEdit(['a:1','b:2'], 0, 'http://a:9/', norm), ['a:9','b:2']), 'normalize'],
  [eq(applyChipEdit(['a:1','b:2'], 1, ' A:1 ', norm), ['a:1']), 'dedupe'],
  [eq(applyChipEdit(['a:1','b:2'], 0, '  ', norm), ['b:2']), 'empty removes'],
  [eq(applyChipEdit(['a:1'], 0, 'bad val', norm), ['bad val']), 'invalid kept'],
  [eq(applyChipEdit(['a:1'], 5, 'x', norm), ['a:1']), 'out of range']
];
for (const [ok, name] of cases) if (!ok) { console.error('FAIL', name); process.exit(1); }
console.log('CHIP_EDIT_OK');
`
	f, _ := os.CreateTemp(t.TempDir(), "chip-edit-*.js")
	_, _ = f.WriteString(editScript)
	_ = f.Close()
	if out, err := exec.Command(node, f.Name()).CombinedOutput(); err != nil || !strings.Contains(string(out), "CHIP_EDIT_OK") {
		t.Fatalf("chip edit JS failed: %v\n%s", err, out)
	}

	// 2) 后端错误英文化：常见参数化与嵌套消息必须翻译；未收录时原样返回
	errBlock := extract("// server-error-i18n:start", "// server-error-i18n:end")
	errScript := `let lang = 'en';
` + errBlock + `
const cases = [
  ['上游地址数量需在 1~16 之间（静态托管或整站重定向站点可留空）', 'Upstream count must be between 1 and 16 (may be empty for static or redirect-only sites)'],
  ['站点地址格式不合法："bad domain"（支持域名、泛域名、localhost 或 IP，可带端口）', 'Invalid site address: "bad domain" (domains, wildcards, localhost or IPs, with optional port)'],
  ['IP 白名单 不是合法 IP："1.2.3"', 'IP allowlist is not a valid IP: "1.2.3"'],
  ['预检未通过：Caddyfile:1: unrecognized directive', 'Preflight failed: Caddyfile:1: unrecognized directive'],
  ['站点数量过多（最多 2000 个）', 'Too many sites (max 2000)'],
  ['不支持的配置包版本：9', 'Unsupported config bundle version: 9'],
  ['站点 bad.local 校验失败：上游地址包含非法字符："x"', 'Site bad.local failed validation: Upstream contains invalid characters: "x"'],
  ['配置包中存在重复站点：A.LOCAL', 'Duplicate site in config bundle: A.LOCAL'],
  ['未知的中文错误', '未知的中文错误']
];
let bad = 0;
for (const [input, want] of cases) {
  const got = localizeError(input);
  if (got !== want) { console.error('FAIL:', input, '=>', got, '(want', want + ')'); bad++; }
}
if (localizeError('Upstream count must be between 1 and 16') !== 'Upstream count must be between 1 and 16') { console.error('FAIL: English should pass through'); bad++; }
if (bad) process.exit(1);
console.log('ERR_I18N_OK');
`
	g, _ := os.CreateTemp(t.TempDir(), "err-i18n-*.js")
	_, _ = g.WriteString(errScript)
	_ = g.Close()
	if out, err := exec.Command(node, g.Name()).CombinedOutput(); err != nil || !strings.Contains(string(out), "ERR_I18N_OK") {
		t.Fatalf("error localization JS failed: %v\n%s", err, out)
	}
}

// 标签就地编辑的前端接线与样式检查（点击标签文字 → 输入框 → 回车保存 / Esc 取消）。
func TestChipEditWiring(t *testing.T) {
	appJS, _ := os.ReadFile("web/app.js")
	app := string(appJS)
	for _, want := range []string{
		"function applyChipEdit(values, idx, raw, normalize)",
		"txt.className = 'chip-text'",
		"ei.className = 'chip-edit'",
		"function startEdit(i)",
		"function finishEdit(commitEdit)",
		`"点击标签可编辑": "click a tag to edit"`,
		"setLabel(lbl)",
	} {
		if !strings.Contains(app, want) {
			t.Fatalf("web/app.js missing chip edit logic %q", want)
		}
	}
	css, _ := os.ReadFile("web/style.css")
	for _, want := range []string{".chip-text{", ".chip-edit{", ".chip.editing{", ".chip-text:focus-visible"} {
		if !strings.Contains(string(css), want) {
			t.Fatalf("web/style.css missing chip edit style %q", want)
		}
	}
}
