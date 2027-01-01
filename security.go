package main

import (
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// loginLimiter 按客户端地址限制连续登录失败，防止口令爆破。
// 规则：一个统计窗口内连续失败达到 maxFails 后进入退避封禁，
// 封禁时长从 baseBlock 开始翻倍（封顶 maxBlock），登录成功后清零。
type loginLimiter struct {
	mu        sync.Mutex
	now       func() time.Time
	window    time.Duration
	maxFails  int
	baseBlock time.Duration
	maxBlock  time.Duration
	entries   map[string]*loginFailEntry
}

type loginFailEntry struct {
	fails        int
	windowStart  time.Time
	blockedUntil time.Time
	lastSeen     time.Time
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{
		now:       time.Now,
		window:    5 * time.Minute,
		maxFails:  5,
		baseBlock: 30 * time.Second,
		maxBlock:  15 * time.Minute,
		entries:   make(map[string]*loginFailEntry),
	}
}

// allow 判断当前是否允许尝试登录；不允许时返回还需等待的秒数。
func (l *loginLimiter) allow(key string) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.pruneLocked(now)
	e := l.entries[key]
	if e == nil {
		return true, 0
	}
	if now.Before(e.blockedUntil) {
		wait := int(math.Ceil(e.blockedUntil.Sub(now).Seconds()))
		if wait < 1 {
			wait = 1
		}
		return false, wait
	}
	if now.Sub(e.windowStart) > l.window {
		delete(l.entries, key)
	}
	return true, 0
}

// fail 记录一次失败尝试，并在达到阈值时设置退避封禁。
func (l *loginLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	e := l.entries[key]
	if e == nil || (now.Sub(e.windowStart) > l.window && now.After(e.blockedUntil)) {
		e = &loginFailEntry{windowStart: now}
		l.entries[key] = e
	}
	e.fails++
	e.lastSeen = now
	if e.fails >= l.maxFails {
		steps := e.fails - l.maxFails
		if steps > 8 {
			steps = 8
		}
		d := l.baseBlock * time.Duration(1<<steps)
		if d > l.maxBlock || d <= 0 {
			d = l.maxBlock
		}
		e.blockedUntil = now.Add(d)
	}
}

// reset 在登录成功后清除该地址的失败记录。
func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func (l *loginLimiter) pruneLocked(now time.Time) {
	if len(l.entries) < 128 {
		return
	}
	for k, e := range l.entries {
		if now.After(e.blockedUntil) && now.Sub(e.lastSeen) > l.window {
			delete(l.entries, k)
		}
	}
}

// clientKey 取请求来源地址（不含端口），用于登录限速的分桶键。
func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	host = strings.Trim(host, "[]")
	if host == "" {
		return "unknown"
	}
	return strings.ToLower(host)
}

// isHTTPSRequest 判断请求是否来自 HTTPS（直连 TLS，或本机反代声明 https）。
// 仅当请求来自回环地址时才信任 X-Forwarded-Proto，避免外部伪造导致 Cookie 行为异常。
func isHTTPSRequest(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		return false
	}
	ip := net.ParseIP(clientKey(r))
	return ip != nil && ip.IsLoopback()
}

// resolvePath 返回规范化的绝对路径；存在时解析符号链接，不存在时解析最近的已存在父目录。
func resolvePath(p string) (string, error) {
	abs, err := filepath.Abs(strings.TrimSpace(p))
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(real), nil
	}
	parent := filepath.Dir(abs)
	if real, err := filepath.EvalSymlinks(parent); err == nil {
		return filepath.Join(filepath.Clean(real), filepath.Base(abs)), nil
	}
	return abs, nil
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// pathWithin 判断 child 是否位于 parent 目录内部（不含相等）。
func pathWithin(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	if rel == "." || rel == ".." {
		return false
	}
	return !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// pathsOverlap 判断两个路径是否存在包含关系（相等、互为父子目录）。
func pathsOverlap(a, b string) bool {
	return samePath(a, b) || pathWithin(a, b) || pathWithin(b, a)
}

func isFilesystemRoot(p string) bool {
	clean := filepath.Clean(p)
	if filepath.Dir(clean) == clean {
		return true
	}
	if runtime.GOOS == "windows" {
		vol := filepath.VolumeName(clean)
		if vol != "" && (strings.EqualFold(clean, vol+`\`) || strings.EqualFold(clean, vol)) {
			return true
		}
	}
	return false
}

// validateStaticRoot 拒绝把静态根目录指向磁盘根、用户主目录，或与面板数据目录、
// Caddy 存储目录（含证书私钥）以及站点自定义证书/私钥文件重叠的路径，
// 否则 file_server 会把配置、密码哈希甚至私钥直接暴露给访问者。
func (s *Server) validateStaticRoot(site Site) error {
	root := strings.TrimSpace(site.StaticRoot)
	if root == "" {
		return nil
	}
	absRoot, err := resolvePath(root)
	if err != nil {
		return fmt.Errorf("静态根目录不合法：%q", root)
	}
	if isFilesystemRoot(absRoot) {
		return fmt.Errorf("静态根目录不能是磁盘根目录：%q", root)
	}
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		if absHome, err := resolvePath(home); err == nil && samePath(absHome, absRoot) {
			return fmt.Errorf("静态根目录不能是用户主目录：%q", root)
		}
	}
	type protectedPath struct{ label, path string }
	protected := []protectedPath{{"面板数据目录", s.app.cfg.DataDir}}
	for _, d := range caddyStorageDirs(s.app.cfg, s.app.store.GetSettings()) {
		protected = append(protected, protectedPath{"Caddy 存储目录", d})
	}
	if site.TLSCertFile != "" {
		protected = append(protected, protectedPath{"站点证书文件", site.TLSCertFile})
	}
	if site.TLSKeyFile != "" {
		protected = append(protected, protectedPath{"站点私钥文件", site.TLSKeyFile})
	}
	for _, p := range protected {
		if strings.TrimSpace(p.path) == "" {
			continue
		}
		abs, err := resolvePath(p.path)
		if err != nil {
			continue
		}
		if pathsOverlap(absRoot, abs) {
			return fmt.Errorf("静态根目录不能与%s重叠（%s），否则会把配置或私钥暴露给访问者", p.label, p.path)
		}
	}
	return nil
}
