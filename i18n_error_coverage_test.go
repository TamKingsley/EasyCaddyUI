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
