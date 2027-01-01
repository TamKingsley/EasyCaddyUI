package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// 扫描后端 Go 源码里的中文错误文案（fmt.Errorf / errors.New / writeJSON error），
// 用 node 执行前端 localizeError 验证英文模式下每条都有译文，防止再出现英文界面露中文。
func TestBackendErrorsHaveEnglishTranslations(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skip JS translation coverage test")
	}
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(appJS)
	i := strings.Index(src, "// server-error-i18n:start")
	j := strings.Index(src, "// server-error-i18n:end")
	if i < 0 || j <= i {
		t.Fatal("server-error-i18n markers not found in web/app.js")
	}
	errBlock := src[i : j+len("// server-error-i18n:end")]

	files, _ := filepath.Glob("*.go")
	rePatterns := []*regexp.Regexp{
		regexp.MustCompile(`fmt\.Errorf\("([^"]*)"`),
		regexp.MustCompile(`errors\.New\("([^"]*)"`),
		regexp.MustCompile(`"error":\s*"([^"]*)"`),
		// 动态拼接的接口错误（如登录限速 429 的 fmt.Sprintf("登录失败次数过多，请 %d 秒后再试", wait)）
		regexp.MustCompile(`"error":\s*fmt\.Sprintf\("([^"]*)"`),
	}
	seen := map[string]bool{}
	var samples []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, re := range rePatterns {
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				lit := m[1]
				if !regexp.MustCompile(`\p{Han}`).MatchString(lit) || seen[lit] {
					continue
				}
				seen[lit] = true
				sample := lit
				sample = strings.ReplaceAll(sample, "%q", `"x"`)
				sample = strings.ReplaceAll(sample, "%s", "foo")
				sample = strings.ReplaceAll(sample, "%d", "1")
				sample = strings.ReplaceAll(sample, "%v", "bar")
				sample = strings.ReplaceAll(sample, "%w", "bar")
				samples = append(samples, sample)
			}
		}
	}
	if len(samples) == 0 {
		t.Fatal("no backend error literals found")
	}
	payload, _ := json.Marshal(samples)
	script := `let lang = 'en';
` + errBlock + `
const samples = ` + string(payload) + `;
const missing = samples.filter(s => localizeError(s) === s);
if (missing.length) { console.error(JSON.stringify(missing, null, 1)); process.exit(1); }
console.log('ALL_TRANSLATED ' + samples.length);
`
	f, _ := os.CreateTemp(t.TempDir(), "err-coverage-*.js")
	_, _ = f.WriteString(script)
	_ = f.Close()
	out, err := exec.Command(node, f.Name()).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "ALL_TRANSLATED") {
		t.Fatalf("untranslated backend errors remain:\n%s\nerr=%v", out, err)
	}

	// 顺带检查：EN 词典里不应存在空译文，且英文界面静态 data-i18n 词条都能在 EN 命中。
	if strings.Contains(string(out), "undefined") {
		t.Fatalf("unexpected output: %s", out)
	}
}

// 静态页面里所有 data-i18n* 词条都必须在 EN 词典命中；
// 带中文的 title / aria-label / placeholder 属性必须有对应的 data-i18n-* 标注，避免英文模式残留中文。
func TestStaticI18nCoverage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skip static i18n coverage test")
	}
	script := `
const fs = require('fs');
const html = fs.readFileSync('web/index.html', 'utf8');
const app = fs.readFileSync('web/app.js', 'utf8');
const start = app.indexOf('const EN = {');
const end = app.indexOf('\n};', start);
const EN = eval('(' + app.slice(start + 'const EN = '.length, end + 2) + ')');
const keys = new Set();
for (const m of html.matchAll(/data-i18n(?:-placeholder|-title|-aria-label)?="([^"]+)"/g)) keys.add(m[1]);
const missing = [...keys].filter(k => !(k in EN));
const badValues = Object.entries(EN).filter(([k, v]) => typeof v !== 'string' || !v.trim() || /[\u4e00-\u9fff]/.test(v)).map(([k]) => k);
const rawAttrs = [];
for (const tag of html.match(/<[^>]+>/g) || []) {
  const attrRe = /(placeholder|title|aria-label)="([^"]*[\u4e00-\u9fff][^"]*)"/g;
  let m;
  while ((m = attrRe.exec(tag))) {
    const attr = m[1];
    const marker = attr === 'placeholder' ? 'data-i18n-placeholder' : attr === 'title' ? 'data-i18n-title' : 'data-i18n-aria-label';
    if (!tag.includes(marker)) rawAttrs.push(attr + '=' + m[2]);
  }
}
if (missing.length || badValues.length || rawAttrs.length) {
  console.error(JSON.stringify({ missing, badValues, rawAttrs }, null, 1));
  process.exit(1);
}
console.log('I18N_STATIC_OK ' + keys.size);
`
	f, _ := os.CreateTemp(t.TempDir(), "i18n-static-*.js")
	_, _ = f.WriteString(script)
	_ = f.Close()
	out, err := exec.Command(node, f.Name()).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "I18N_STATIC_OK") {
		t.Fatalf("static i18n coverage failed:/n%s/nerr=%v", out, err)
	}
}

// 首次打开且没有保存过语言偏好时，按系统/浏览器语言决定默认语言：
// 中文系统 → 中文，其余 → 英文；手动切换过的偏好优先。
func TestInitialLanguageFromSystemLocale(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skip JS language init test")
	}
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(appJS)
	i := strings.Index(src, "// lang-init:start")
	j := strings.Index(src, "// lang-init:end")
	if i < 0 || j <= i {
		t.Fatal("lang-init markers not found in web/app.js")
	}
	block := src[i : j+len("// lang-init:end")]
	if !regexp.MustCompile(`(?m)^initLangFromSystem\(\);\r?\nsyncThemeLabel\(\);`).MatchString(src) {
		t.Fatal("initLangFromSystem() must run at startup before first render")
	}
	if strings.Contains(src, "getItem('ecu_lang') === 'en'") {
		t.Fatal("legacy hard-coded zh default still present")
	}
	script := block + `
const cases = [
  ['zh-CN', 'zh'], ['zh-TW', 'zh'], ['zh-Hans-CN', 'zh'], ['zh', 'zh'], ['ZH-cn', 'zh'],
  ['en-US', 'en'], ['en', 'en'], ['en-GB', 'en'], ['ja-JP', 'en'], ['fr-FR', 'en'], ['', 'zh']
];
const bad = [];
for (const [loc, want] of cases) {
  if (resolveInitialLang('', [loc]) !== want) bad.push([loc, want, resolveInitialLang('', [loc])]);
  if (resolveInitialLang(null, [loc, 'zh-CN']) !== want && want === 'en') bad.push(['multi ' + loc, want, resolveInitialLang(null, [loc, 'zh-CN'])]);
}
if (resolveInitialLang('zh', ['en-US']) !== 'zh') bad.push(['saved zh override', 'zh', resolveInitialLang('zh', ['en-US'])]);
if (resolveInitialLang('en', ['zh-CN']) !== 'en') bad.push(['saved en override', 'en', resolveInitialLang('en', ['zh-CN'])]);
if (resolveInitialLang('', []) !== 'zh' || resolveInitialLang('xx', []) !== 'zh') bad.push(['empty default', 'zh']);
if (resolveInitialLang('', null) !== 'zh') bad.push(['null navLangs', 'zh']);
if (bad.length) { console.error(JSON.stringify(bad, null, 1)); process.exit(1); }
console.log('LANG_INIT_OK ' + cases.length);
`
	f, _ := os.CreateTemp(t.TempDir(), "lang-init-*.js")
	_, _ = f.WriteString(script)
	_ = f.Close()
	out, err := exec.Command(node, f.Name()).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "LANG_INIT_OK") {
		t.Fatalf("language auto-detect failed:\n%s\nerr=%v", out, err)
	}
}

// 静态语法检查提示（syntax.go 的 Msg）与后端自动生成的快照说明（note 字段）
// 都以中文存储，英文模式下需由前端 localizeCheckMsg / localizeSnapNote 翻译。
func TestSyntaxIssuesAndSnapshotNotesLocalized(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found; skip JS translation coverage test")
	}
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	src := string(appJS)
	i := strings.Index(src, "// server-error-i18n:start")
	j := strings.Index(src, "// server-error-i18n:end")
	if i < 0 || j <= i {
		t.Fatal("server-error-i18n markers not found in web/app.js")
	}
	errBlock := src[i : j+len("// server-error-i18n:end")]

	// 1) 语法检查消息：扫描 syntax.go 里 Msg 的中文字面量
	synB, err := os.ReadFile("syntax.go")
	if err != nil {
		t.Fatal(err)
	}
	syn := string(synB)
	var checkSamples []string
	seen := map[string]bool{}
	for _, re := range []*regexp.Regexp{
		regexp.MustCompile(`Msg:\s*"([^"]*)"`),
		regexp.MustCompile(`Msg:\s*fmt\.Sprintf\("([^"]*)"`),
	} {
		for _, m := range re.FindAllStringSubmatch(syn, -1) {
			lit := m[1]
			if !regexp.MustCompile(`\p{Han}`).MatchString(lit) || seen[lit] {
				continue
			}
			seen[lit] = true
			sample := lit
			sample = strings.ReplaceAll(sample, "%q", `"x"`)
			sample = strings.ReplaceAll(sample, "%s", "foo")
			sample = strings.ReplaceAll(sample, "%d", "1")
			checkSamples = append(checkSamples, sample)
		}
	}
	if len(checkSamples) < 5 {
		t.Fatalf("expected syntax issue literals in syntax.go, got %v", checkSamples)
	}

	// 2) 快照说明：确认后端仍在生成这些文案，再构造实际保存到 note 的字符串样本
	apiB, _ := os.ReadFile("api.go")
	trB, _ := os.ReadFile("transfer.go")
	goSrc := string(apiB) + string(trB)
	noteExact := []string{"手动快照", "回滚前自动快照", "高级模式写入配置", "切换全局指标选项", "导入 Caddyfile"}
	for _, n := range noteExact {
		if !strings.Contains(goSrc, `"`+n+`"`) {
			t.Fatalf("snapshot note literal %q no longer present in backend; update translation test", n)
		}
	}
	for _, frag := range []string{`"新增站点 "`, `"更新站点 "`, `"删除站点 "`, `"重命名站点 "`, `"导入应用配置（`} {
		if !strings.Contains(goSrc, frag) {
			t.Fatalf("snapshot note prefix %s no longer present in backend; update translation test", frag)
		}
	}
	noteSamples := append([]string{}, noteExact...)
	noteSamples = append(noteSamples,
		"导入应用配置（2 个站点）",
		"新增站点 demo.local",
		"更新站点 demo.local",
		"删除站点 demo.local",
		"重命名站点 old.local → new.local",
	)

	checkJSON, _ := json.Marshal(checkSamples)
	noteJSON, _ := json.Marshal(noteSamples)
	script := `let lang = 'en';
` + errBlock + `
const check = ` + string(checkJSON) + `;
const notes = ` + string(noteJSON) + `;
const cjk = /[\u4e00-\u9fff]/;
const badCheck = check.filter(s => { const v = localizeCheckMsg(s); return v === s || cjk.test(v); });
const badNotes = notes.filter(s => { const v = localizeSnapNote(s); return v === s || cjk.test(v); });
if (badCheck.length || badNotes.length) { console.error(JSON.stringify({ badCheck, badNotes }, null, 1)); process.exit(1); }
// 中文模式保持原文
lang = 'zh';
if (localizeCheckMsg(check[0]) !== check[0] || localizeSnapNote(notes[0]) !== notes[0]) { console.error('zh passthrough broken'); process.exit(1); }
// 用户自填备注不翻译
lang = 'en';
if (localizeSnapNote('我的业务备注') !== '我的业务备注') { console.error('user note must be kept as-is'); process.exit(1); }
console.log('SYNTAX_NOTES_OK ' + check.length + ' ' + notes.length);
`
	f, _ := os.CreateTemp(t.TempDir(), "syntax-notes-*.js")
	_, _ = f.WriteString(script)
	_ = f.Close()
	out, err := exec.Command(node, f.Name()).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "SYNTAX_NOTES_OK") {
		t.Fatalf("syntax/snapshot note translations incomplete://n%s//nerr=%v", out, err)
	}
}
