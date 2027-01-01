package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const pbkdf2Iterations = 210000

// Settings 持久化在 data/settings.json，权限 0600。
type Settings struct {
	Mode              string `json:"mode"`
	ListenAddr        string `json:"listen_addr"`
	CaddyPath         string `json:"caddy_path"`
	AdminURL          string `json:"admin_url"`
	AuthRequired      bool   `json:"auth_required"`
	PasswordSalt      string `json:"password_salt"`
	PasswordHash      string `json:"password_hash"`
	KeepRunningOnExit bool   `json:"keep_running_on_exit"`
	AutoSnapshot      bool   `json:"auto_snapshot"`
	MetricsPerHost    bool   `json:"metrics_per_host"`
	StorageDir        string `json:"storage_dir"`
}

// Session 仅保存在内存，进程退出即失效。
type Session struct {
	Token  string
	CSRF   string
	Expiry time.Time
}

// Snapshot 保存写配置前的完整 Caddy 原生 JSON，并附带当时的站点镜像，
// 便于回滚后恢复无法从 JSON 反解析的高级字段，同时不混入回滚后的当前镜像。
type Snapshot struct {
	ID        string          `json:"id"`
	CreatedAt string          `json:"created_at"`
	Note      string          `json:"note,omitempty"`
	Source    string          `json:"source,omitempty"`
	SiteCount int             `json:"site_count,omitempty"`
	Config    json.RawMessage `json:"config"`
	Sites     []Site          `json:"sites,omitempty"`
}

// AuditEntry 是面板的结构化审计日志（NDJSON）。
type AuditEntry struct {
	Time  string `json:"time"`
	Level string `json:"level"`
	Msg   string `json:"msg"`
	Data  any    `json:"data,omitempty"`
}

type Store struct {
	mu        sync.Mutex
	cfg       *Config
	settings  Settings
	settingsP string
	snapDir   string
	auditP    string
	mirrorP   string
	caddyfile string
	sessions  map[string]*Session
}

func NewStore(cfg *Config) (*Store, error) {
	s := &Store{
		cfg:       cfg,
		settingsP: filepath.Join(cfg.DataDir, settingsFileName),
		snapDir:   filepath.Join(cfg.DataDir, snapshotsDirName),
		auditP:    filepath.Join(cfg.DataDir, auditLogFileName),
		mirrorP:   filepath.Join(cfg.DataDir, sitesMirrorName),
		caddyfile: filepath.Join(cfg.DataDir, caddyfileStoreName),
		sessions:  make(map[string]*Session),
	}
	if err := os.MkdirAll(s.snapDir, 0700); err != nil {
		return nil, err
	}
	if b, err := os.ReadFile(s.settingsP); err == nil {
		if err := json.Unmarshal(b, &s.settings); err != nil {
			return nil, fmt.Errorf("settings.json 解析失败：%w", err)
		}
	} else {
		// 首次启动默认值：写入前自动快照；默认退出时停止由面板托管的 Caddy
		s.settings.AutoSnapshot = true
	}
	s.settings.Mode = cfg.Mode
	s.settings.ListenAddr = cfg.ListenAddr
	s.settings.AdminURL = cfg.AdminURL
	s.settings.AuthRequired = cfg.AuthRequired
	if cfg.CaddyPath != "" {
		s.settings.CaddyPath = cfg.CaddyPath
	}

	// 仅当需要登录验证时（web 模式 / 非本机监听 / --auth on）才要求密码；
	// 本机桌面默认模式与 Caddy Admin API 一致，仅靠回环地址保护，不设密码。
	if cfg.AuthRequired {
		if cfg.Password != "" {
			if err := s.SetPassword(cfg.Password); err != nil {
				return nil, err
			}
		} else if s.settings.PasswordHash == "" {
			pwd := randomHex(12)
			if err := s.SetPassword(pwd); err != nil {
				return nil, err
			}
			log.Printf("已生成管理员密码（仅本次显示，写入 %s）：%s", s.settingsP, pwd)
			log.Printf("可用 --password 或环境变量 EASYCADDYUI_PASSWORD 固定密码。")
		}
	}
	if err := s.SaveSettings(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) SaveSettings() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.MarshalIndent(s.settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.settingsP, b, 0600)
}

func (s *Store) GetSettings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

func (s *Store) SetCaddyPath(p string) error {
	s.mu.Lock()
	s.settings.CaddyPath = p
	s.mu.Unlock()
	return s.SaveSettings()
}

// UpdateSettings 以回调方式修改设置并持久化，避免调用方绕过锁。
func (s *Store) UpdateSettings(fn func(*Settings)) error {
	s.mu.Lock()
	fn(&s.settings)
	s.mu.Unlock()
	return s.SaveSettings()
}

func (s *Store) SetPassword(pwd string) error {
	if len(pwd) < 6 {
		return fmt.Errorf("密码长度至少 6 位")
	}
	salt := randomHex(16)
	sum, err := pbkdf2.Key(sha256.New, pwd, []byte(salt), pbkdf2Iterations, 32)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.settings.PasswordSalt = salt
	s.settings.PasswordHash = hex.EncodeToString(sum)
	s.mu.Unlock()
	return s.SaveSettings()
}

func (s *Store) CheckPassword(pwd string) bool {
	s.mu.Lock()
	salt, hash := s.settings.PasswordSalt, s.settings.PasswordHash
	s.mu.Unlock()
	if salt == "" || hash == "" {
		return false
	}
	want, err := hex.DecodeString(hash)
	if err != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pwd, []byte(salt), pbkdf2Iterations, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

func (s *Store) NewSession() *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, v := range s.sessions {
		if now.After(v.Expiry) {
			delete(s.sessions, k)
		}
	}
	sess := &Session{
		Token:  randomHex(32),
		CSRF:   randomHex(24),
		Expiry: now.Add(12 * time.Hour),
	}
	s.sessions[sess.Token] = sess
	return sess
}

func (s *Store) GetSession(token string) (*Session, bool) {
	if token == "" {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[token]
	if !ok || time.Now().After(sess.Expiry) {
		delete(s.sessions, token)
		return nil, false
	}
	return sess, true
}

func (s *Store) DeleteSession(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

func (s *Store) SaveSnapshot(cfg json.RawMessage, note, source string, siteCount int) (*Snapshot, error) {
	return s.saveSnapshot(cfg, note, source, siteCount, nil)
}

// SaveSnapshotWithSites 在保存 JSON 配置快照的同时记录当时的站点模型镜像。
func (s *Store) SaveSnapshotWithSites(cfg json.RawMessage, note, source string, sites []Site) (*Snapshot, error) {
	return s.saveSnapshot(cfg, note, source, len(sites), sites)
}

func (s *Store) saveSnapshot(cfg json.RawMessage, note, source string, siteCount int, sites []Site) (*Snapshot, error) {
	snap := &Snapshot{
		ID:        time.Now().UTC().Format("20060102-150405.000000000"),
		CreatedAt: time.Now().Format(time.RFC3339),
		Note:      note,
		Source:    source,
		SiteCount: siteCount,
		Config:    cfg,
		Sites:     append([]Site(nil), sites...),
	}
	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return nil, err
	}
	p := filepath.Join(s.snapDir, snap.ID+".json")
	if err := os.WriteFile(p, b, 0600); err != nil {
		return nil, err
	}
	return snap, nil
}

func (s *Store) ListSnapshots() ([]Snapshot, error) {
	entries, err := os.ReadDir(s.snapDir)
	if err != nil {
		return nil, err
	}
	var out []Snapshot
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(s.snapDir, e.Name()))
		if err != nil {
			continue
		}
		var snap Snapshot
		if json.Unmarshal(b, &snap) == nil {
			if snap.SiteCount == 0 && len(snap.Config) > 0 {
				if sites, err := SitesFromConfig(snap.Config); err == nil {
					snap.SiteCount = len(sites)
				}
			}
			out = append(out, snap)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if len(out) > 50 {
		out = out[:50]
	}
	return out, nil
}

func (s *Store) GetSnapshot(id string) (*Snapshot, error) {
	if !isValidID(id) {
		return nil, fmt.Errorf("非法快照 ID")
	}
	b, err := os.ReadFile(filepath.Join(s.snapDir, id+".json"))
	if err != nil {
		return nil, err
	}
	var snap Snapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

func isValidID(id string) bool {
	if len(id) < 8 || len(id) > 40 {
		return false
	}
	for _, r := range id {
		if !((r >= '0' && r <= '9') || r == '-' || r == '.') {
			return false
		}
	}
	return true
}

func (s *Store) AppendAudit(level, msg string, data any) {
	e := AuditEntry{Time: time.Now().Format(time.RFC3339), Level: level, Msg: msg, Data: data}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	f, err := os.OpenFile(s.auditP, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}

func (s *Store) ReadAudit(limit int) []AuditEntry {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	s.mu.Lock()
	b, err := os.ReadFile(s.auditP)
	s.mu.Unlock()
	if err != nil {
		return []AuditEntry{}
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	var out []AuditEntry
	for i := len(lines) - 1; i >= 0 && len(out) < limit; i-- {
		var e AuditEntry
		if json.Unmarshal([]byte(lines[i]), &e) == nil {
			out = append(out, e)
		}
	}
	return out
}

func (s *Store) WriteSitesMirror(data []byte) error {
	return os.WriteFile(s.mirrorP, data, 0600)
}

func (s *Store) ReadSitesMirror() ([]byte, error) {
	return os.ReadFile(s.mirrorP)
}

func (s *Store) WriteCaddyfile(src string) error {
	return os.WriteFile(s.caddyfile, []byte(src), 0600)
}

func (s *Store) ReadCaddyfile() (string, error) {
	b, err := os.ReadFile(s.caddyfile)
	return string(b), err
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand 不可用：" + err.Error())
	}
	return hex.EncodeToString(b)
}
