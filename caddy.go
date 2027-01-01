package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	reVersion  = regexp.MustCompile(`v(\d+)\.(\d+)\.(\d+)`)
	reDomain   = regexp.MustCompile(`^(\*\.)?[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)+$`)
	reUpstream = regexp.MustCompile(`^[a-zA-Z0-9._:\[\]-]+$`)
	rePolicy   = regexp.MustCompile(`^(round_robin|weighted_round_robin|least_conn|random|random_choose|first|ip_hash|client_ip_hash|uri_hash|query|header|cookie)$`)
	reLBKey    = regexp.MustCompile(`^[A-Za-z0-9._\-]{1,64}$`)
)

// canonicalSiteDomain 规范化站点地址：去掉首尾空白与误粘贴的 http(s):// 前缀、末尾斜杠，
// 全角句点/冒号/斜杠转半角，域名统一小写，裸 IPv6 地址补上方括号。
func canonicalSiteDomain(raw string) string {
	d := strings.TrimSpace(raw)
	if d == "" {
		return ""
	}
	if strings.ContainsAny(d, "。：／\t\r\n") {
		r := strings.NewReplacer("。", ".", "：", ":", "／", "/", "\t", "", "\r", "", "\n", "")
		d = strings.TrimSpace(r.Replace(d))
	}
	lower := strings.ToLower(d)
	for _, prefix := range []string{"https://", "http://"} {
		if strings.HasPrefix(lower, prefix) {
			d = d[len(prefix):]
			break
		}
	}
	d = strings.TrimRight(d, "/")
	if d == "" {
		return ""
	}
	if net.ParseIP(d) != nil && strings.Contains(d, ":") {
		return "[" + strings.ToLower(d) + "]"
	}
	return strings.ToLower(d)
}

// splitSiteDomain 拆分「主机[:端口]」，支持 [IPv6]:port、裸 IPv6、IPv4 与域名。
func splitSiteDomain(d string) (host, port string, hasPort, ok bool) {
	if strings.HasPrefix(d, "[") {
		end := strings.Index(d, "]")
		if end < 0 {
			return "", "", false, false
		}
		host = d[1:end]
		rest := d[end+1:]
		if rest == "" {
			return host, "", false, true
		}
		if !strings.HasPrefix(rest, ":") {
			return "", "", false, false
		}
		return host, rest[1:], true, true
	}
	switch strings.Count(d, ":") {
	case 0:
		return d, "", false, true
	case 1:
		i := strings.Index(d, ":")
		return d[:i], d[i+1:], true, true
	default:
		// 多个冒号视为裸 IPv6 地址
		return d, "", false, true
	}
}

// validSiteDomain 校验站点地址：合法域名、泛域名、localhost、IPv4 / IPv6，
// 可带可选端口（如 192.168.1.10:8080、[::1]:8080、app.example.com:8443）。
func validSiteDomain(domain string) bool {
	d := strings.TrimSpace(domain)
	if d == "" || len(d) > 260 || strings.Contains(d, "..") {
		return false
	}
	if strings.ContainsAny(d, " \t\r\n\"'`{};/\\") {
		return false
	}
	host, port, hasPort, ok := splitSiteDomain(d)
	if !ok || host == "" {
		return false
	}
	if hasPort {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
			return false
		}
	}
	if net.ParseIP(host) != nil {
		return true
	}
	if host == "localhost" {
		return true
	}
	// 纯数字与点组成的地址必须是合法 IPv4（net.ParseIP 已在上面返回），
	// 避免把 256.1.1.1 这类越界输入当成普通域名放行。
	if strings.Trim(host, "0123456789.") == "" {
		return false
	}
	return reDomain.MatchString(host)
}

// Site 是面板层的数据模型，最终被转换成 Caddyfile 或 Caddy 原生 JSON。
// 前 7 个字段是基础表单；其余字段对应「18 项高级选项」，由面板表单生成 Caddyfile，
// 经官方 /adapt 预检后热加载，不从源码层修改 Caddy。
type Site struct {
	Domain     string   `json:"domain"`
	Upstreams  []string `json:"upstreams"`
	LBPolicy   string   `json:"lb_policy,omitempty"`
	LBKey      string   `json:"lb_key,omitempty"`     // header / query 策略的字段名或查询参数名
	LBWeights  []int    `json:"lb_weights,omitempty"` // weighted_round_robin 每个上游的权重
	HTTPS      bool     `json:"https"`
	HealthURI  string   `json:"health_uri,omitempty"`
	HealthIntv string   `json:"health_interval,omitempty"`
	Compress   bool     `json:"compress"`

	// ① 反代必配：健康检查端口 / 被动熔断 / 头改写 / 可信代理 / 失败重试 / 粘性会话
	HealthPort     int      `json:"health_port,omitempty"`
	FailDuration   string   `json:"fail_duration,omitempty"`
	MaxFails       int      `json:"max_fails,omitempty"`
	HeaderUp       []string `json:"header_up,omitempty"`
	HeaderDown     []string `json:"header_down,omitempty"`
	TrustedProxies []string `json:"trusted_proxies,omitempty"`
	LBRetries      int      `json:"lb_retries,omitempty"`
	LBTryDuration  string   `json:"lb_try_duration,omitempty"`
	StickyCookie   string   `json:"sticky_cookie,omitempty"`

	// ② 路由与静态站：剥离前缀 / 重写 / try_files / 重定向 / 静态托管
	StripPrefix string `json:"strip_prefix,omitempty"`
	RewriteTo   string `json:"rewrite_to,omitempty"`
	TryFiles    string `json:"try_files,omitempty"`
	RedirTo     string `json:"redir_to,omitempty"`
	RedirCode   int    `json:"redir_code,omitempty"`
	StaticRoot  string `json:"static_root,omitempty"`

	// ③ 安全认证：IP 访问控制 / 基础认证 / 外部认证
	IPAllow        []string `json:"ip_allow,omitempty"`
	IPDeny         []string `json:"ip_deny,omitempty"`
	BasicAuthUser  string   `json:"basic_auth_user,omitempty"`
	BasicAuthHash  string   `json:"basic_auth_hash,omitempty"`
	BasicAuthPass  string   `json:"basic_auth_pass,omitempty"`
	ForwardAuthURL string   `json:"forward_auth_url,omitempty"`
	ForwardAuthURI string   `json:"forward_auth_uri,omitempty"`
	Header         []string `json:"header,omitempty"`

	// ④ HTTPS 与 TLS（常用设置）
	TLSMode       string `json:"tls_mode,omitempty"`        // auto / internal / custom
	TLSCertFile   string `json:"tls_cert_file,omitempty"`   // custom 模式证书链文件
	TLSKeyFile    string `json:"tls_key_file,omitempty"`    // custom 模式私钥文件
	TLSMinVersion string `json:"tls_min_version,omitempty"` // 1.2 / 1.3
	HSTS          bool   `json:"hsts,omitempty"`            // 下发 HSTS 响应头

	// ⑤ 证书与观测：DNS-01 / 邮箱 / 解析器 / 指标 / 日志脱敏 / 轮转
	ACMEEmail       string `json:"acme_email,omitempty"`
	ACMEDNS         string `json:"acme_dns,omitempty"`
	TLSResolvers    string `json:"tls_resolvers,omitempty"`
	Metrics         bool   `json:"metrics,omitempty"`
	LogIPMask       bool   `json:"log_ip_mask,omitempty"`
	LogRollAt       string `json:"log_roll_at,omitempty"`
	LogKeepFor      string `json:"log_keep_for,omitempty"`
	LogUncompressed bool   `json:"log_uncompressed,omitempty"`
}

// GlobalOptions 对应 Caddyfile 顶部全局块里由面板管理的选项。
type GlobalOptions struct {
	MetricsPerHost bool
}

// VersionInfo 描述当前可拆卸的 Caddy 二进制。
type VersionInfo struct {
	Version    string `json:"version"`
	BinaryPath string `json:"binary_path"`
	SHA256     string `json:"sha256"`
	DetectedAt string `json:"detected_at"`
}

func (v VersionInfo) ShortSHA() string {
	if len(v.SHA256) > 12 {
		return v.SHA256[:12] + "..."
	}
	return v.SHA256
}

// UpstreamHealth 对应 caddy_reverse_proxy_upstreams_healthy 指标。
type UpstreamHealth struct {
	Upstream string `json:"upstream"`
	Healthy  bool   `json:"healthy"`
}

// AdminClient 是本面板与 Caddy Admin API 的唯一通道。
type AdminClient struct {
	base   string
	client *http.Client
}

func NewAdminClient(base string) *AdminClient {
	return &AdminClient{
		base:   strings.TrimRight(base, "/"),
		client: &http.Client{Timeout: 4 * time.Second},
	}
}

func (a *AdminClient) do(method, path, contentType string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(method, a.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Caddy %s %s 返回 %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(out)))
	}
	return out, nil
}

func (a *AdminClient) Config() (json.RawMessage, error) {
	b, err := a.do(http.MethodGet, "/config/", "", nil)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return json.RawMessage(`{}`), nil
	}
	if !json.Valid(b) {
		return nil, fmt.Errorf("Caddy /config/ 返回非法 JSON")
	}
	return json.RawMessage(b), nil
}

func (a *AdminClient) Adapt(caddyfile string) (json.RawMessage, error) {
	b, err := a.do(http.MethodPost, "/adapt", "text/caddyfile", []byte(caddyfile))
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(b, &wrapper); err != nil {
		return nil, fmt.Errorf("/adapt 返回非法 JSON: %w", err)
	}
	if len(wrapper.Result) == 0 || !json.Valid(wrapper.Result) {
		return nil, fmt.Errorf("/adapt 未返回有效的 result 配置")
	}
	return wrapper.Result, nil
}

func (a *AdminClient) Load(cfg json.RawMessage) error {
	_, err := a.do(http.MethodPost, "/load", "application/json", cfg)
	return err
}

func (a *AdminClient) Stop() error {
	_, err := a.do(http.MethodPost, "/stop", "", nil)
	return err
}

func (a *AdminClient) Metrics() (string, error) {
	b, err := a.do(http.MethodGet, "/metrics", "", nil)
	return string(b), err
}

func (a *AdminClient) Reachable() bool {
	_, err := a.Config()
	return err == nil
}

// CaddyManager 负责托管可替换的官方 caddy 二进制，并封装 Admin API。
type CaddyManager struct {
	mu       sync.Mutex
	cfg      *Config
	store    *Store
	admin    *AdminClient
	cmd      *exec.Cmd
	waitDone chan struct{}

	verMu    sync.Mutex
	verKey   string
	verCache VersionInfo
}

func NewCaddyManager(cfg *Config, store *Store) *CaddyManager {
	m := &CaddyManager{cfg: cfg, store: store, admin: NewAdminClient(cfg.AdminURL)}
	m.resolvePath()
	return m
}

// resolvePath 自动定位同目录 caddy 二进制，再回落到 PATH。
func (m *CaddyManager) resolvePath() {
	if p := m.store.GetSettings().CaddyPath; p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			m.cfg.CaddyPath = p
			return
		}
	}
	if p := m.cfg.CaddyPath; p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return
		}
	}
	candidates := []string{"caddy.exe", "caddy"}
	for _, name := range candidates {
		p := filepath.Join(m.cfg.ExeDir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			m.cfg.CaddyPath = p
			return
		}
	}
	if p, err := exec.LookPath("caddy"); err == nil {
		if abs, err := filepath.Abs(p); err == nil {
			m.cfg.CaddyPath = abs
			return
		}
	}
	m.cfg.CaddyPath = ""
}

func (m *CaddyManager) BinaryPath() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg.CaddyPath
}

// IsBundledBinary 报告当前使用的 Caddy 是否为本程序同目录随附的二进制（Full 包）。
// 用于「关于」页：Lite 包不随附 Caddy，因此不展示「随附 Caddy 版本」。
func (m *CaddyManager) IsBundledBinary() bool {
	p := m.BinaryPath()
	if p == "" {
		return false
	}
	if !strings.EqualFold(filepath.Dir(filepath.Clean(p)), filepath.Dir(filepath.Clean(m.cfg.Executable))) {
		return false
	}
	base := strings.ToLower(filepath.Base(p))
	return base == "caddy" || base == "caddy.exe"
}

func (m *CaddyManager) SetPath(p string) error {
	if p == "" {
		return fmt.Errorf("路径不能为空")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("文件不存在：%v", err)
	}
	if st.IsDir() {
		return fmt.Errorf("请选择 caddy 可执行文件而不是目录")
	}
	if err := m.store.SetCaddyPath(abs); err != nil {
		return err
	}
	m.mu.Lock()
	m.cfg.CaddyPath = abs
	m.mu.Unlock()
	m.store.AppendAudit("INFO", "caddy binary path updated", map[string]string{"path": abs})
	return nil
}

// versionKey 以「路径 + 大小 + 修改时间」标识二进制，文件被替换后缓存自动失效。
func versionKey(p string) string {
	st, err := os.Stat(p)
	if err != nil {
		return p + "|missing"
	}
	return fmt.Sprintf("%s|%d|%d", p, st.Size(), st.ModTime().UnixNano())
}

// Version 返回当前 Caddy 信息。结果按二进制指纹缓存：
// 状态接口会被前端频繁轮询，不能每次都启动子进程 + 重算 50MB 的 SHA-256。
func (m *CaddyManager) Version() VersionInfo { return m.version(false) }

// RefreshVersion 忽略缓存重新探测（设置页「替换并检测」使用）。
func (m *CaddyManager) RefreshVersion() VersionInfo { return m.version(true) }

func (m *CaddyManager) version(force bool) VersionInfo {
	p := m.BinaryPath()
	if p == "" {
		return VersionInfo{}
	}
	key := versionKey(p)
	m.verMu.Lock()
	if !force && m.verKey == key && m.verCache.BinaryPath == p {
		v := m.verCache
		m.verMu.Unlock()
		return v
	}
	m.verMu.Unlock()

	info := probeVersion(p)

	m.verMu.Lock()
	m.verKey, m.verCache = key, info
	m.verMu.Unlock()
	return info
}

// probeVersion 执行 `<caddy> version` 并计算 SHA-256。
func probeVersion(p string) VersionInfo {
	cmd := exec.Command(p, "version")
	// 本程序是 GUI 子系统（无控制台），子进程必须显式隐藏，
	// 否则每次探测都会在桌面上弹出一扇黑色控制台窗口。
	setNoWindow(cmd)
	out, err := cmd.CombinedOutput()
	info := VersionInfo{BinaryPath: p, DetectedAt: time.Now().Format(time.RFC3339)}
	if err != nil {
		return info
	}
	if match := reVersion.FindStringSubmatch(string(out)); match != nil {
		info.Version = "v" + match[1] + "." + match[2] + "." + match[3]
	}
	if f, err := os.Open(p); err == nil {
		h := sha256.New()
		if _, err := io.Copy(h, f); err == nil {
			info.SHA256 = hex.EncodeToString(h.Sum(nil))
		}
		f.Close()
	}
	return info
}

type StatusInfo struct {
	Running    bool        `json:"running"`
	Managed    bool        `json:"managed"`
	AdminReady bool        `json:"admin_ready"`
	Version    VersionInfo `json:"version"`
	Mode       string      `json:"mode"`
	UIVersion  string      `json:"ui_version"`
}

func (m *CaddyManager) Status() StatusInfo {
	m.mu.Lock()
	cmd := m.cmd
	m.mu.Unlock()
	managed := cmd != nil && cmd.ProcessState == nil
	ready := m.admin.Reachable()
	return StatusInfo{
		Running:    managed || ready,
		Managed:    managed,
		AdminReady: ready,
		Version:    m.Version(),
		Mode:       m.cfg.Mode,
		UIVersion:  uiVersion,
	}
}

// Start 使用 caddy run --resume 从 autosave.json 恢复上次 API 配置。
func (m *CaddyManager) Start() error {
	if m.admin.Reachable() {
		return errors.New("Caddy 已在运行（admin 可达），无需重复启动")
	}
	p := m.BinaryPath()
	if p == "" {
		return errors.New("未找到 Caddy 二进制，请放到面板同目录或在设置中指定路径")
	}
	m.mu.Lock()
	if m.cmd != nil && m.cmd.ProcessState == nil {
		m.mu.Unlock()
		return errors.New("Caddy 正在启动中")
	}
	logPath := filepath.Join(m.cfg.DataDir, caddyLogFileName)
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	cmd := exec.Command(p, "run", "--resume")
	cmd.Dir = filepath.Dir(p)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	setNoWindow(cmd)
	if err := cmd.Start(); err != nil {
		logFile.Close()
		m.mu.Unlock()
		return fmt.Errorf("启动 Caddy 失败：%w", err)
	}
	m.cmd = cmd
	m.waitDone = make(chan struct{})
	done := m.waitDone
	m.mu.Unlock()

	go func() {
		_ = cmd.Wait()
		logFile.Close()
		close(done)
		m.mu.Lock()
		if m.cmd == cmd {
			m.cmd = nil
		}
		m.mu.Unlock()
	}()

	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if m.admin.Reachable() {
			m.store.AppendAudit("INFO", "caddy started", map[string]string{"binary": p, "args": "run --resume"})
			return nil
		}
		select {
		case <-done:
			return errors.New("Caddy 进程已退出，请查看 data/caddy-stdout.log")
		case <-time.After(150 * time.Millisecond):
		}
	}
	return errors.New("Caddy 启动超时，请查看 data/caddy-stdout.log")
}

// ManagedRunning 表示本面板启动的 Caddy 子进程是否仍在运行。
func (m *CaddyManager) ManagedRunning() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cmd != nil && m.cmd.ProcessState == nil
}

// Stop 优先走 POST /stop 优雅退出，不直接杀进程；失败时兜底结束子进程。
// 只要托管子进程已确认退出（包括强杀兜底成功），就视为停止成功并返回 nil。
func (m *CaddyManager) Stop() error {
	m.mu.Lock()
	cmd := m.cmd
	done := m.waitDone
	m.mu.Unlock()
	reachable := m.admin.Reachable()
	if !reachable && (cmd == nil || cmd.ProcessState != nil) {
		return errors.New("Caddy 未在运行")
	}
	err := m.admin.Stop()
	managedExited := false
	if done != nil {
		select {
		case <-done:
			managedExited = true
		case <-time.After(5 * time.Second):
			if cmd != nil && cmd.Process != nil {
				_ = cmd.Process.Kill()
				select {
				case <-done:
					managedExited = true
				case <-time.After(2 * time.Second):
				}
			}
		}
	}
	if err == nil {
		m.store.AppendAudit("INFO", "caddy stopped", map[string]string{"via": "POST /stop"})
		return nil
	}
	if managedExited {
		m.store.AppendAudit("INFO", "caddy stopped", map[string]string{"via": "kill"})
		return nil
	}
	return err
}

// hashPassword 调用官方 caddy 的 hash-password 生成 bcrypt 哈希，供 basic_auth 使用。
// 子进程同样隐藏控制台窗口。
func hashPassword(caddyPath, plain string) (string, error) {
	if caddyPath == "" {
		return "", errors.New("未找到 Caddy 二进制，无法生成 basic_auth 哈希")
	}
	cmd := exec.Command(caddyPath, "hash-password", "--plaintext", plain)
	setNoWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("caddy hash-password 失败：%w", err)
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 || !reBcrypt.MatchString(fields[len(fields)-1]) {
		return "", fmt.Errorf("caddy hash-password 返回了无法识别的哈希")
	}
	return fields[len(fields)-1], nil
}

// caddyDuration 兼容 Caddy 原生 JSON 的两种时长写法：字符串（"10s"）或纳秒数字（10000000000）。
type caddyDuration string

func (d *caddyDuration) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if strings.HasPrefix(s, `"`) {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		*d = caddyDuration(str)
		return nil
	}
	var ns int64
	if err := json.Unmarshal(b, &ns); err != nil {
		return err
	}
	*d = caddyDuration(compactDuration(time.Duration(ns)))
	return nil
}

// compactDuration 输出 30s / 5m / 1h30m 这类紧凑时长，和 Caddyfile 写法一致。
func compactDuration(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}
	var b strings.Builder
	if h := d / time.Hour; h > 0 {
		fmt.Fprintf(&b, "%dh", h)
		d -= h * time.Hour
	}
	if m := d / time.Minute; m > 0 {
		fmt.Fprintf(&b, "%dm", m)
		d -= m * time.Minute
	}
	if s := d / time.Second; s > 0 {
		fmt.Fprintf(&b, "%ds", s)
		d -= s * time.Second
	}
	if ms := d / time.Millisecond; ms > 0 {
		fmt.Fprintf(&b, "%dms", ms)
	}
	if b.Len() == 0 {
		return "0s"
	}
	return b.String()
}

// caddyIPRanges 兼容 Caddy JSON 中 remote_ip 的两种形态：
// 数组 ["1.2.3.4"] 与对象 {"ranges":["1.2.3.4"]}（新版 adapt 输出对象）。
type caddyIPRanges []string

func (r *caddyIPRanges) UnmarshalJSON(data []byte) error {
	t := strings.TrimSpace(string(data))
	if t == "" || t == "null" {
		*r = nil
		return nil
	}
	if strings.HasPrefix(t, "[") {
		var list []string
		if err := json.Unmarshal(data, &list); err != nil {
			return err
		}
		*r = list
		return nil
	}
	var obj struct {
		Ranges []string `json:"ranges"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}
	*r = obj.Ranges
	return nil
}

type caddyMatch struct {
	Host     []string      `json:"host"`
	RemoteIP caddyIPRanges `json:"remote_ip"`
	Not      []caddyMatch  `json:"not"`
}

type caddyBasicAuthAccount struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// caddyBasicAuthProvider 兼容 Caddy 输出的两种 accounts 形态：
// 新版 adapt 输出数组 [{"username":"admin","password":"..."}]，
// 旧版/运行时 JSON 输出映射 {"admin":{"password":"..."}}。
type caddyBasicAuthProvider struct {
	Accounts map[string]caddyBasicAuthAccount
}

func (p *caddyBasicAuthProvider) UnmarshalJSON(data []byte) error {
	var raw struct {
		Accounts json.RawMessage `json:"accounts"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	p.Accounts = map[string]caddyBasicAuthAccount{}
	acc := strings.TrimSpace(string(raw.Accounts))
	if acc == "" || acc == "null" {
		return nil
	}
	if strings.HasPrefix(acc, "[") {
		var list []caddyBasicAuthAccount
		if err := json.Unmarshal(raw.Accounts, &list); err != nil {
			return err
		}
		for _, a := range list {
			if a.Username != "" {
				p.Accounts[a.Username] = a
			}
		}
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw.Accounts, &m); err != nil {
		return err
	}
	for u, rawAcc := range m {
		t := strings.TrimSpace(string(rawAcc))
		if t == "" || t == "null" {
			continue
		}
		var a caddyBasicAuthAccount
		if strings.HasPrefix(t, "\"") {
			// 旧格式："admin": "$2a$14$..."（值直接是密码哈希字符串）
			_ = json.Unmarshal(rawAcc, &a.Password)
		} else if err := json.Unmarshal(rawAcc, &a); err != nil {
			continue
		}
		if a.Username == "" {
			a.Username = u
		}
		p.Accounts[u] = a
	}
	return nil
}

type caddyHeaderOps struct {
	Set    map[string][]string `json:"set"`
	Add    map[string][]string `json:"add"`
	Delete []string            `json:"delete"`
}

type caddyHandler struct {
	Handler   string `json:"handler"`
	Upstreams []struct {
		Dial string `json:"dial"`
	} `json:"upstreams"`
	LBPolicy      string `json:"lb_policy"`
	LoadBalancing *struct {
		Retries         int           `json:"retries"`
		TryDuration     caddyDuration `json:"try_duration"`
		SelectionPolicy *struct {
			Policy  string `json:"policy"`
			Name    string `json:"name"`
			Field   string `json:"field"`
			Key     string `json:"key"`
			Weights []int  `json:"weights"`
		} `json:"selection_policy"`
	} `json:"load_balancing"`
	HealthChecks *struct {
		Path     string        `json:"path"`
		URI      string        `json:"uri"`
		Interval caddyDuration `json:"interval"`
		Active   *struct {
			Path     string        `json:"path"`
			URI      string        `json:"uri"`
			Port     int           `json:"port"`
			Interval caddyDuration `json:"interval"`
		} `json:"active"`
		Passive *struct {
			FailDuration caddyDuration `json:"fail_duration"`
			MaxFails     int           `json:"max_fails"`
		} `json:"passive"`
	} `json:"health_checks"`
	Headers        json.RawMessage                   `json:"headers"`
	StatusCode     int                               `json:"status_code"`
	TrustedProxies []string                          `json:"trusted_proxies"`
	Root           string                            `json:"root"`
	Providers      map[string]caddyBasicAuthProvider `json:"providers"`
	// subroute handler 内嵌 routes
	Routes []caddyRouteConfig `json:"routes"`
}

type caddyRouteConfig struct {
	Match  []caddyMatch       `json:"match"`
	Handle []caddyHandler     `json:"handle"`
	Routes []caddyRouteConfig `json:"routes"`
}

type caddyFullConfig struct {
	Apps struct {
		HTTP struct {
			Servers map[string]struct {
				Listen         []string `json:"listen"`
				AutomaticHTTPS struct {
					Skip []string `json:"skip"`
				} `json:"automatic_https"`
				Routes []caddyRouteConfig `json:"routes"`
			} `json:"servers"`
		} `json:"http"`
	} `json:"apps"`
}

type routeFlags struct {
	compress   bool
	fileServer bool
	root       string
}

func scanRouteFlags(routes []caddyRouteConfig) routeFlags {
	var f routeFlags
	var visit func(rs []caddyRouteConfig)
	visit = func(rs []caddyRouteConfig) {
		for _, r := range rs {
			for _, h := range r.Handle {
				switch h.Handler {
				case "encode":
					f.compress = true
				case "file_server":
					f.fileServer = true
					if h.Root != "" {
						f.root = h.Root
					}
				case "vars":
					if h.Root != "" && f.root == "" {
						f.root = h.Root
					}
				case "subroute":
					visit(h.Routes)
				}
			}
			visit(r.Routes)
		}
	}
	visit(routes)
	return f
}

func flattenHeaders(ops *caddyHeaderOps) []string {
	if ops == nil {
		return nil
	}
	keys := make([]string, 0, len(ops.Set)+len(ops.Add))
	for k := range ops.Set {
		keys = append(keys, k)
	}
	for k := range ops.Add {
		if _, ok := ops.Set[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		vals := ops.Set[k]
		if len(vals) == 0 {
			vals = ops.Add[k]
		}
		if len(vals) > 0 {
			out = append(out, k+" "+vals[0])
		}
	}
	return out
}

func siteHTTPSDisabled(host string, listen []string, skip map[string]bool) bool {
	if skip[strings.ToLower(host)] {
		return true
	}
	for _, l := range listen {
		if l == ":80" || strings.HasPrefix(l, ":80 ") || strings.HasPrefix(l, "0.0.0.0:80") || strings.HasPrefix(l, "[::]:80") {
			return true
		}
	}
	return false
}

// siteAddressWithPort 把监听端口补回站点地址：Caddyfile 里的 http://127.0.0.1:8080
// 经 /adapt 会拆成 host matcher（127.0.0.1）+ listen（:8080），反解析时需还原端口，
// 否则界面再次保存会把端口丢掉。
func siteAddressWithPort(host string, listen []string) string {
	if host == "" {
		return ""
	}
	port := ""
	for _, l := range listen {
		p := l
		if i := strings.LastIndex(l, ":"); i >= 0 {
			p = l[i+1:]
		}
		if p == "" || p == "80" || p == "443" {
			continue
		}
		port = p
		break
	}
	if port == "" {
		return host
	}
	h := host
	if net.ParseIP(h) != nil && strings.Contains(h, ":") && !strings.HasPrefix(h, "[") {
		h = "[" + h + "]"
	}
	return h + ":" + port
}

func siteFromProxy(d string, h caddyHandler, listen []string, flags routeFlags, skip map[string]bool) Site {
	s := Site{Domain: d, HTTPS: true, Compress: flags.compress, LBPolicy: h.LBPolicy}
	if h.LoadBalancing != nil {
		s.LBRetries = h.LoadBalancing.Retries
		s.LBTryDuration = string(h.LoadBalancing.TryDuration)
		if sp := h.LoadBalancing.SelectionPolicy; sp != nil {
			s.LBPolicy = sp.Policy
			switch sp.Policy {
			case "cookie":
				if sp.Name != "" {
					s.StickyCookie = sp.Name
				} else {
					s.StickyCookie = "lb" // Caddy 默认 Cookie 名
				}
			case "header", "query":
				s.LBKey = sp.Field
				if s.LBKey == "" {
					s.LBKey = sp.Key
				}
			case "weighted_round_robin":
				s.LBWeights = append([]int(nil), sp.Weights...)
			}
		}
	}
	for _, u := range h.Upstreams {
		s.Upstreams = append(s.Upstreams, u.Dial)
	}
	if h.HealthChecks != nil {
		if a := h.HealthChecks.Active; a != nil {
			s.HealthURI = a.URI
			if s.HealthURI == "" {
				s.HealthURI = a.Path
			}
			s.HealthPort = a.Port
			s.HealthIntv = string(a.Interval)
		} else {
			s.HealthURI = h.HealthChecks.URI
			if s.HealthURI == "" {
				s.HealthURI = h.HealthChecks.Path
			}
			s.HealthIntv = string(h.HealthChecks.Interval)
		}
		if p := h.HealthChecks.Passive; p != nil {
			s.FailDuration = string(p.FailDuration)
			s.MaxFails = p.MaxFails
		}
	}
	if len(h.Headers) > 0 {
		var hdr struct {
			Request  *caddyHeaderOps `json:"request"`
			Response *caddyHeaderOps `json:"response"`
		}
		if json.Unmarshal(h.Headers, &hdr) == nil {
			s.HeaderUp = flattenHeaders(hdr.Request)
			s.HeaderDown = flattenHeaders(hdr.Response)
		}
	}
	s.TrustedProxies = append([]string(nil), h.TrustedProxies...)
	host := d
	if h, _, _, ok := splitSiteDomain(d); ok && h != "" {
		host = h
	}
	if siteHTTPSDisabled(host, listen, skip) {
		s.HTTPS = false
	}
	return s
}

// SitesFromConfig 从 Caddy 原生 JSON 解析站点列表。
// 表单生成的 Caddyfile 会被 Caddy 包成 subroute（encode/log 与 reverse_proxy 并列），
// 因此这里递归下钻 subroute，并读取 load_balancing / health_checks / headers 等高级字段。
func SitesFromConfig(raw json.RawMessage) ([]Site, error) {
	if len(raw) == 0 || !json.Valid(raw) {
		return []Site{}, nil
	}
	var cfg caddyFullConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	out := []Site{}
	seen := map[string]bool{}
	type basicAuthInfo struct{ user, hash string }
	aclAllow := map[string][]string{}
	aclDeny := map[string][]string{}
	basicAuth := map[string]basicAuthInfo{}
	siteMetrics := map[string]bool{}
	var walk func(routes []caddyRouteConfig, domain string, listen []string, flags routeFlags, skip map[string]bool, inheritedMatch []caddyMatch)
	walk = func(routes []caddyRouteConfig, domain string, listen []string, flags routeFlags, skip map[string]bool, inheritedMatch []caddyMatch) {
		for _, route := range routes {
			// 每层路由都按自身子树重新计算标志，再继承上层（站点级）标志：
			// 纯 JSON 顶层路由与嵌套 subroute（如 handle_path）都能正确回读 compress / root，
			// 同时不会把同一 server 下其它站点的标志串过来。
			local := mergeRouteFlags(flags, scanRouteFlags([]caddyRouteConfig{route}))
			d := domain
			for _, m := range route.Match {
				if len(m.Host) > 0 {
					d = m.Host[0]
					break
				}
			}
			// Caddy 会把 `handle @acl_deny { respond ... 403 }` 编译成
			// 外层 route.Match（remote_ip / not remote_ip）+ 内层 subroute 里的 static_response，
			// 因此需要把路由匹配条件向下传递，内层才能识别出 ACL 规则。
			effectiveMatch := inheritedMatch
			if hasIPMatch(route.Match) {
				effectiveMatch = route.Match
			}
			addr := siteAddressWithPort(d, listen)
			// 同域名可能同时存在 HTTP(:80) 与 HTTPS(:443) 两个站点；
			// 去重键必须带上协议，否则只按域名会把另一协议的站点丢掉。
			seenKey := func(addr string) string {
				host := addr
				if h, _, _, ok := splitSiteDomain(addr); ok && h != "" {
					host = h
				}
				return strings.ToLower(addr) + "|" + strconv.FormatBool(!siteHTTPSDisabled(host, listen, skip))
			}
			for _, h := range route.Handle {
				switch h.Handler {
				case "reverse_proxy":
					key := seenKey(addr)
					if d == "" || seen[key] {
						continue
					}
					seen[key] = true
					out = append(out, siteFromProxy(addr, h, listen, local, skip))
				case "file_server":
					key := seenKey(addr)
					if d == "" || seen[key] {
						continue
					}
					root := h.Root
					if root == "" {
						root = local.root
					}
					if root == "" {
						continue
					}
					seen[key] = true
					s := Site{Domain: addr, StaticRoot: root, HTTPS: true, Compress: local.compress}
					if siteHTTPSDisabled(d, listen, skip) {
						s.HTTPS = false
					}
					out = append(out, s)
				case "static_response":
					// ACL 规则：handle @acl_deny { respond "Forbidden" 403 }
					if h.StatusCode == 403 && d != "" {
						var allow, deny []string
						matched := false
						for _, m := range effectiveMatch {
							if len(m.RemoteIP) > 0 {
								deny = append(deny, m.RemoteIP...)
								matched = true
							}
							for _, n := range m.Not {
								if len(n.RemoteIP) > 0 {
									allow = append(allow, n.RemoteIP...)
									matched = true
								}
							}
						}
						if matched {
							key := seenKey(addr)
							aclAllow[key] = append(aclAllow[key], allow...)
							aclDeny[key] = append(aclDeny[key], deny...)
							continue
						}
					}
					// 整站重定向站点：redir * https://new.example.com{uri} 308
					if d == "" || h.StatusCode < 300 || h.StatusCode >= 400 || len(h.Headers) == 0 {
						continue
					}
					var loc map[string][]string
					if json.Unmarshal(h.Headers, &loc) != nil {
						continue
					}
					target := ""
					for k, v := range loc {
						if strings.EqualFold(k, "Location") && len(v) > 0 {
							target = v[0]
						}
					}
					if target == "" {
						continue
					}
					key := seenKey(addr)
					if seen[key] {
						continue
					}
					seen[key] = true
					s := Site{Domain: addr, RedirTo: target, RedirCode: h.StatusCode, HTTPS: true, Compress: local.compress}
					if siteHTTPSDisabled(d, listen, skip) {
						s.HTTPS = false
					}
					out = append(out, s)
				case "authentication":
					// basic_auth 生成的认证处理器：回读用户名与 bcrypt 哈希
					if d == "" {
						continue
					}
					provider, ok := h.Providers["http_basic"]
					if !ok || len(provider.Accounts) == 0 {
						continue
					}
					users := make([]string, 0, len(provider.Accounts))
					for u := range provider.Accounts {
						users = append(users, u)
					}
					sort.Strings(users)
					if acc := provider.Accounts[users[0]]; acc.Password != "" {
						basicAuth[seenKey(addr)] = basicAuthInfo{user: users[0], hash: acc.Password}
					}
				case "metrics":
					if d != "" {
						siteMetrics[seenKey(addr)] = true
					}
				case "subroute":
					walk(h.Routes, d, listen, local, skip, effectiveMatch)
				}
			}
			// 兼容直接写在 route 下的 routes。
			if len(route.Routes) > 0 {
				walk(route.Routes, d, listen, local, skip, effectiveMatch)
			}
		}
	}
	for _, srv := range cfg.Apps.HTTP.Servers {
		skip := make(map[string]bool, len(srv.AutomaticHTTPS.Skip))
		for _, h := range srv.AutomaticHTTPS.Skip {
			skip[strings.ToLower(strings.TrimSpace(h))] = true
		}
		walk(srv.Routes, "", srv.Listen, routeFlags{}, skip, nil)
	}
	for i := range out {
		key := strings.ToLower(out[i].Domain) + "|" + strconv.FormatBool(out[i].HTTPS)
		if allow := dedupeStrings(aclAllow[key]); len(allow) > 0 {
			out[i].IPAllow = allow
		}
		if deny := dedupeStrings(aclDeny[key]); len(deny) > 0 {
			out[i].IPDeny = deny
		}
		if ba, ok := basicAuth[key]; ok {
			out[i].BasicAuthUser = ba.user
			out[i].BasicAuthHash = ba.hash
		}
		if siteMetrics[key] {
			out[i].Metrics = true
		}
	}
	// 多个 server（HTTP/HTTPS 混用或不同端口）来自 Go map 遍历，顺序不固定；
	// 统一按域名排序，保证刷新/写回镜像的顺序稳定。
	sort.SliceStable(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Domain), strings.ToLower(out[j].Domain)
		if a != b {
			return a < b
		}
		return out[i].HTTPS && !out[j].HTTPS
	})
	return out, nil
}

func hasIPMatch(matches []caddyMatch) bool {
	for _, m := range matches {
		if len(m.RemoteIP) > 0 {
			return true
		}
		for _, n := range m.Not {
			if len(n.RemoteIP) > 0 {
				return true
			}
		}
	}
	return false
}

func dedupeStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// mergeRouteFlags 把子树标志合并到父级标志上：布尔取或，root 以子级优先、父级兜底。
func mergeRouteFlags(parent, child routeFlags) routeFlags {
	out := parent
	out.compress = parent.compress || child.compress
	out.fileServer = parent.fileServer || child.fileServer
	if child.root != "" {
		out.root = child.root
	}
	return out
}

// ParseUpstreamHealth 读取 /metrics 中的上游健康指标。
func ParseUpstreamHealth(metrics string) []UpstreamHealth {
	var out []UpstreamHealth
	for _, line := range strings.Split(metrics, "\n") {
		if !strings.HasPrefix(line, "caddy_reverse_proxy_upstreams_healthy{") {
			continue
		}
		start := strings.Index(line, `upstream="`)
		if start < 0 {
			continue
		}
		start += len(`upstream="`)
		end := strings.Index(line[start:], `"`)
		if end < 0 {
			continue
		}
		up := line[start : start+end]
		rest := strings.TrimPrefix(strings.TrimSpace(line[start+end+1:]), "}")
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		out = append(out, UpstreamHealth{Upstream: up, Healthy: fields[0] != "0"})
	}
	return out
}
