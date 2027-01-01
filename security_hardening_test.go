package main

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func newAuthTestServer(t *testing.T) (*Server, *App) {
	t.Helper()
	cfg := &Config{
		DataDir:      t.TempDir(),
		AdminURL:     "http://127.0.0.1:1",
		ListenAddr:   "127.0.0.1:8090",
		Mode:         "web",
		AuthRequired: true,
		Password:     "secret123",
		Executable:   "easycaddyui.exe",
		ExeDir:       t.TempDir(),
	}
	store, err := NewStore(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{cfg: cfg, store: store, caddy: NewCaddyManager(cfg, store), publicCSRF: "test-csrf"}
	app.srv = NewServer(app)
	return app.srv, app
}

// 安全响应头：CSP 禁止内联脚本/插件，Permissions-Policy 关闭无关硬件能力。
func TestSecurityHeadersCSPAndPermissionsPolicy(t *testing.T) {
	ts := (&fakeCaddyAdmin{config: json.RawMessage(`{}`)}).start(t)
	srv, _ := newTestAppServer(t, ts.URL)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "127.0.0.1:8090"
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status=%d", rec.Code)
	}
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{
		"default-src 'self'", "script-src 'self'", "object-src 'none'",
		"base-uri 'none'", "frame-ancestors 'none'", "form-action 'self'",
	} {
		if !strings.Contains(csp, want) {
			t.Fatalf("CSP missing %q: %s", want, csp)
		}
	}
	if strings.Contains(csp, "unsafe-eval") || strings.Contains(csp, "script-src 'self' 'unsafe-inline'") {
		t.Fatalf("CSP must not allow inline/eval scripts: %s", csp)
	}
	pp := rec.Header().Get("Permissions-Policy")
	if !strings.Contains(pp, "camera=()") || !strings.Contains(pp, "microphone=()") {
		t.Fatalf("Permissions-Policy missing restrictions: %q", pp)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options=%q", got)
	}
}

// 前端改为事件委托：页面与脚本中不能再有内联事件或原生 confirm()，否则会被 CSP 拦截或存在注入面。
func TestFrontendUsesDelegatedEventsNotInlineHandlers(t *testing.T) {
	idx, err := os.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	html := strings.ToLower(string(idx))
	for _, pat := range []string{"onclick=", "onchange=", "oninput=", "onkeydown=", "onkeyup=", "onsubmit=", "javascript:"} {
		if strings.Contains(html, pat) {
			t.Fatalf("web/index.html still contains inline handler %q (blocked by CSP)", pat)
		}
	}
	js := string(appJS)
	for _, pat := range []string{"onclick=", "onchange=", "oninput="} {
		if strings.Contains(js, pat) {
			t.Fatalf("web/app.js still renders inline handler %q", pat)
		}
	}
	if regexp.MustCompile(`[^A-Za-z0-9_]confirm\(`).MatchString(js) {
		t.Fatal("web/app.js still calls native confirm(); use confirmDialog() for detailed confirmations")
	}
	for _, want := range []string{
		`data-act="save-site"`, `id="confirmMask"`, `role="dialog"`, `aria-live="polite"`, `id="confirmOk"`,
	} {
		if !strings.Contains(string(idx), want) {
			t.Fatalf("web/index.html missing %q", want)
		}
	}
	for _, want := range []string{
		"const CLICK_ACTIONS", "const CHANGE_ACTIONS", "function confirmDialog", "function withBusy",
		`data-act="edit-site"`, `data-act="delete-site"`, `data-act="export-cert"`, `data-act="restore-snap"`,
		"document.addEventListener('click'",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("web/app.js missing %q", want)
		}
	}
	// 危险操作必须走带目标信息的确认弹窗
	for _, want := range []string{
		"将从 Caddy 配置中移除该站点并立即热加载生效", "确认恢复此快照？回滚前会自动备份当前配置",
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("web/app.js missing detailed confirmation text %q", want)
		}
	}
}

// 连续登录失败达到阈值后按来源地址退避封禁，封禁期间即使口令正确也返回 429。
func TestLoginRateLimitedByClient(t *testing.T) {
	srv, _ := newAuthTestServer(t)
	now := time.Now()
	srv.login.now = func() time.Time { return now }
	h := srv.Handler()
	attempt := func(pwd, remote string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"`+pwd+`"}`))
		req.Host = "127.0.0.1:8090"
		req.RemoteAddr = remote
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for i := 0; i < 5; i++ {
		if rec := attempt("wrong", "203.0.113.9:5000"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("wrong attempt %d status=%d body=%s", i+1, rec.Code, rec.Body.String())
		}
	}
	// 同 IP 换端口仍属于同一客户端：封禁期间正确口令也被拒绝
	blocked := attempt("secret123", "203.0.113.9:5001")
	if blocked.Code != http.StatusTooManyRequests {
		t.Fatalf("blocked login status=%d body=%s", blocked.Code, blocked.Body.String())
	}
	if blocked.Header().Get("Retry-After") == "" {
		t.Fatal("429 response missing Retry-After header")
	}
	if !strings.Contains(blocked.Body.String(), "秒后再试") {
		t.Fatalf("unexpected 429 body: %s", blocked.Body.String())
	}
	// 其他来源地址不受牵连
	if rec := attempt("wrong", "203.0.113.10:5000"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("other client should not be blocked: status=%d", rec.Code)
	}
	// 封禁到期后可正常登录，且成功后清除失败计数
	now = now.Add(31 * time.Second)
	ok := attempt("secret123", "203.0.113.9:5002")
	if ok.Code != http.StatusOK {
		t.Fatalf("login after block expiry status=%d body=%s", ok.Code, ok.Body.String())
	}
	sc := ok.Header().Get("Set-Cookie")
	if !strings.Contains(sc, sessionCookieName) || !strings.Contains(sc, "HttpOnly") {
		t.Fatalf("unexpected session cookie: %s", sc)
	}
	// 成功登录后计数清零：再失败一次不会立刻被封禁
	if rec := attempt("wrong", "203.0.113.9:5003"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("counter should be reset after success, status=%d", rec.Code)
	}
}

// HTTPS（含本机反代声明 https）下会话 Cookie 必须带 Secure；外部伪造的 X-Forwarded-Proto 不采信。
func TestSessionCookieSecureFlag(t *testing.T) {
	srv, _ := newAuthTestServer(t)
	h := srv.Handler()
	login := func(remote string, tlsOn bool, xfp string) string {
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"password":"secret123"}`))
		req.Host = "127.0.0.1:8090"
		req.RemoteAddr = remote
		if tlsOn {
			req.TLS = &tls.ConnectionState{}
		}
		if xfp != "" {
			req.Header.Set("X-Forwarded-Proto", xfp)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("login failed: status=%d body=%s", rec.Code, rec.Body.String())
		}
		return rec.Header().Get("Set-Cookie")
	}
	if sc := login("127.0.0.1:5010", false, "https"); !strings.Contains(sc, "Secure") {
		t.Fatalf("loopback reverse proxy https should set Secure: %s", sc)
	}
	if sc := login("203.0.113.7:5011", false, "https"); strings.Contains(sc, "Secure") {
		t.Fatalf("untrusted X-Forwarded-Proto must not set Secure: %s", sc)
	}
	if sc := login("203.0.113.7:5012", true, ""); !strings.Contains(sc, "Secure") {
		t.Fatalf("direct TLS request should set Secure: %s", sc)
	}
}

// 静态根目录不能与数据目录、Caddy 存储目录（证书私钥）、自定义证书/私钥重叠。
func TestStaticRootProtection(t *testing.T) {
	ts := (&fakeCaddyAdmin{config: json.RawMessage(`{}`)}).start(t)
	srv, app := newTestAppServer(t, ts.URL)
	if err := srv.validateStaticRoot(Site{StaticRoot: t.TempDir()}); err != nil {
		t.Fatalf("clean temp dir should be allowed: %v", err)
	}
	for name, root := range map[string]string{
		"data dir":        app.cfg.DataDir,
		"inside data dir": filepath.Join(app.cfg.DataDir, "www"),
		"parent of data":  filepath.Dir(app.cfg.DataDir),
	} {
		if err := srv.validateStaticRoot(Site{StaticRoot: root}); err == nil {
			t.Fatalf("static root %s (%s) should be rejected", name, root)
		}
	}
	diskRoot := "/"
	if runtime.GOOS == "windows" {
		diskRoot = filepath.VolumeName(app.cfg.DataDir) + `\`
	}
	if err := srv.validateStaticRoot(Site{StaticRoot: diskRoot}); err == nil {
		t.Fatalf("filesystem root %q must be rejected", diskRoot)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if err := srv.validateStaticRoot(Site{StaticRoot: home}); err == nil {
			t.Fatal("user home directory must be rejected as static root")
		}
	}
	// 自定义 Caddy 存储目录（含证书私钥）同样受保护
	storageDir := t.TempDir()
	if err := app.store.UpdateSettings(func(st *Settings) { st.StorageDir = storageDir }); err != nil {
		t.Fatal(err)
	}
	if err := srv.validateStaticRoot(Site{StaticRoot: storageDir}); err == nil {
		t.Fatal("caddy storage dir must be rejected as static root")
	}
	certDir := t.TempDir()
	if err := srv.validateStaticRoot(Site{StaticRoot: certDir, TLSKeyFile: filepath.Join(certDir, "privkey.pem")}); err == nil {
		t.Fatal("directory holding the TLS private key must be rejected")
	}
	// 预览接口使用同一校验
	body := `{"domain":"static.example.com","static_root":` + strconv.Quote(app.cfg.DataDir) + `}`
	req := httptest.NewRequest(http.MethodPost, "/api/sites/preview", strings.NewReader(body))
	req.Host = "127.0.0.1:8090"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", "test-csrf")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	var resp struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("preview response parse: %v body=%s", err, rec.Body.String())
	}
	if resp.OK || resp.Error == "" {
		t.Fatalf("preview with data dir static root should be rejected: %s", rec.Body.String())
	}
}

// loginLimiter 的退避应逐次翻倍并在封禁结束后恢复放行。
func TestLoginLimiterBackoff(t *testing.T) {
	l := newLoginLimiter()
	now := time.Unix(1_800_000_000, 0)
	l.now = func() time.Time { return now }
	for i := 0; i < 5; i++ {
		if ok, _ := l.allow("c1"); !ok {
			t.Fatalf("attempt %d should be allowed before threshold", i+1)
		}
		l.fail("c1")
	}
	ok, wait := l.allow("c1")
	if ok || wait <= 0 {
		t.Fatalf("after 5 failures should be blocked, ok=%v wait=%d", ok, wait)
	}
	now = now.Add(31 * time.Second)
	if ok, _ := l.allow("c1"); !ok {
		t.Fatal("should be allowed after block expires")
	}
	// 再次失败进入更长的第二轮封禁
	l.fail("c1")
	if ok, wait := l.allow("c1"); ok || wait < 60 {
		t.Fatalf("second block should be longer, ok=%v wait=%d", ok, wait)
	}
	l.reset("c1")
	if ok, _ := l.allow("c1"); !ok {
		t.Fatal("reset should clear block")
	}
}
