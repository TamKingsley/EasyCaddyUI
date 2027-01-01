package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

func decodeBody(r *http.Request, dst any) error {
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return nil
	}
	return json.Unmarshal(b, dst)
}

func (s *Server) globalOptions() GlobalOptions {
	st := s.app.store.GetSettings()
	return GlobalOptions{MetricsPerHost: st.MetricsPerHost}
}

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	required := s.app.cfg.AuthRequired
	authed := true
	csrfToken := s.app.publicCSRF
	if required {
		authed = false
		csrfToken = ""
		if sess, ok := s.sessionFrom(r); ok {
			authed = true
			csrfToken = sess.CSRF
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated":       authed,
		"auth_required":       required,
		"csrf":                csrfToken,
		"mode":                s.app.cfg.Mode,
		"uiVersion":           uiVersion,
		"desktop":             s.app.guiMode,
		"bundled":             s.app.caddy.IsBundledBinary(),
		"bundledCaddyVersion": bundledCaddyVer,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if !s.app.cfg.AuthRequired {
		// 本机无密码模式：直接视为已登录，返回 CSRF Token。
		writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "csrf": s.app.publicCSRF})
		return
	}
	key := clientKey(r)
	if ok, wait := s.login.allow(key); !ok {
		// 失败次数超限后先拦截，即使口令正确也要等封禁结束，避免继续被爆破。
		w.Header().Set("Retry-After", strconv.Itoa(wait))
		s.app.store.AppendAudit("WARN", "login rate limited", map[string]any{"client": key})
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": fmt.Sprintf("登录失败次数过多，请 %d 秒后再试", wait)})
		return
	}
	if !s.app.store.CheckPassword(body.Password) {
		s.login.fail(key)
		s.app.store.AppendAudit("WARN", "login failed", map[string]any{"client": key})
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "密码错误"})
		return
	}
	s.login.reset(key)
	sess := s.app.store.NewSession()
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sess.Token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
		MaxAge:   43200,
	})
	s.app.store.AppendAudit("INFO", "login succeeded", nil)
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true, "csrf": sess.CSRF})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookieName); err == nil {
		s.app.store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
	})
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": false})
}

// handleAppQuit 供桌面窗口右上角「退出程序」使用：按设置处理 Caddy 后退出。
func (s *Server) handleAppQuit(w http.ResponseWriter, r *http.Request) {
	s.app.store.AppendAudit("INFO", "app quit requested", nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	go func() {
		time.Sleep(250 * time.Millisecond)
		s.app.requestQuit()
	}()
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.caddy.Status())
}

func (s *Server) handleCaddyStart(w http.ResponseWriter, r *http.Request) {
	if err := s.app.caddy.Start(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.app.caddy.Status())
}

func (s *Server) handleCaddyStop(w http.ResponseWriter, r *http.Request) {
	if err := s.app.caddy.Stop(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.app.caddy.Status())
}

func (s *Server) handleCaddyDetect(w http.ResponseWriter, r *http.Request) {
	s.app.caddy.resolvePath()
	writeJSON(w, http.StatusOK, s.app.caddy.RefreshVersion())
}

func (s *Server) handleCaddyPath(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if err := s.app.caddy.SetPath(strings.TrimSpace(body.Path)); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, s.app.caddy.RefreshVersion())
}

// readMirrorSites 读取本地站点镜像（可能为空）。
func (s *Server) readMirrorSites() []Site {
	b, err := s.app.store.ReadSitesMirror()
	if err != nil {
		return nil
	}
	var sites []Site
	if json.Unmarshal(b, &sites) != nil {
		return nil
	}
	return sites
}

func (s *Server) writeMirrorSites(sites []Site) {
	if sites == nil {
		sites = []Site{}
	}
	b, err := json.Marshal(sites)
	if err == nil {
		_ = s.app.store.WriteSitesMirror(b)
	}
}

func (s *Server) currentSites() ([]Site, error) {
	if s.app.caddy.admin.Reachable() {
		raw, err := s.app.caddy.admin.Config()
		if err != nil {
			return nil, err
		}
		live, err := SitesFromConfig(raw)
		if err != nil {
			return nil, err
		}
		merged := MergeSitesWithMirror(live, s.readMirrorSites())
		if b, err := json.Marshal(merged); err == nil {
			_ = s.app.store.WriteSitesMirror(b)
		}
		return merged, nil
	}
	return s.readMirrorSites(), nil
}

func (s *Server) handleGetSites(w http.ResponseWriter, r *http.Request) {
	sites, err := s.currentSites()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, sites)
}

// isCommentOnlyCaddyfile 判断内容是否只有空行和 # 注释（不含任何站点或指令）。
// 只有这种情况才可以安全地等价为空配置；以 # 注释开头但后面有站点块的正常配置不能当作空配置。
func isCommentOnlyCaddyfile(src string) bool {
	for _, line := range strings.Split(src, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		return false
	}
	return true
}

// snapshotSites 取当前站点模型，随配置快照一起保存，供回滚时恢复。
func (s *Server) snapshotSites(raw json.RawMessage) []Site {
	mirror := s.readMirrorSites()
	if sites, err := SitesFromConfig(raw); err == nil && len(sites) > 0 {
		return MergeSitesWithMirror(sites, mirror)
	}
	return mirror
}

// applyCaddyfile 是唯一的写入通道：快照 → /adapt 预检 → /load 热加载。
func (s *Server) applyCaddyfile(src, snapNote, source, format string) error {
	if !s.app.caddy.admin.Reachable() {
		return errors.New("Caddy 未运行，请先启动 Caddy 再应用配置")
	}
	trimmed := strings.TrimSpace(src)
	if s.app.store.GetSettings().AutoSnapshot {
		if raw, err := s.app.caddy.admin.Config(); err == nil {
			_, _ = s.app.store.SaveSnapshotWithSites(raw, snapNote, source, s.snapshotSites(raw))
		}
	}
	var target json.RawMessage
	isJSON := strings.HasPrefix(trimmed, "{") && json.Valid([]byte(trimmed))
	switch {
	case trimmed == "" || isCommentOnlyCaddyfile(src):
		target = json.RawMessage(`{}`)
	case isJSON:
		target = json.RawMessage(trimmed)
	case format == "json":
		return errors.New("JSON 配置语法错误")
	default:
		adapted, err := s.app.caddy.admin.Adapt(src)
		if err != nil {
			return fmt.Errorf("预检未通过：%w", err)
		}
		target = adapted
	}
	if err := s.app.caddy.admin.Load(target); err != nil {
		return fmt.Errorf("加载失败（原配置已保留）：%w", err)
	}
	if isJSON {
		// JSON 配置没有对应的 Caddyfile 源码，清空旧缓存避免高级编辑器展示过期内容
		_ = s.app.store.WriteCaddyfile("")
	} else {
		_ = s.app.store.WriteCaddyfile(src)
	}
	// 同步本地站点镜像：
	// - 表单 / 设置入口由面板生成配置，可合并旧镜像补齐无法从 JSON 还原的字段；
	// - 高级源码入口以用户输入为权威来源，不能把旧镜像里已删除的高级字段补回来。
	if live, err := SitesFromConfig(target); err == nil {
		mirror := live
		if source == "form" || source == "settings" {
			mirror = MergeSitesWithMirror(live, s.readMirrorSites())
		} else if !isJSON {
			// 高级源码入口：仅保留源码中仍然存在的未解析字段，已删除的配置不能被旧镜像复活。
			mirror = MergeSitesWithSource(live, s.readMirrorSites(), src)
		}
		s.writeMirrorSites(mirror)
	}
	s.app.store.AppendAudit("INFO", "config applied", map[string]string{"via": "/adapt + /load", "source": source})
	return nil
}

func cleanLines(in []string) []string {
	var out []string
	for _, raw := range in {
		for _, line := range strings.Split(raw, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				out = append(out, line)
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cleanItems(in []string) []string {
	var out []string
	for _, raw := range in {
		for _, f := range strings.FieldsFunc(raw, func(r rune) bool {
			return r == '\n' || r == ',' || r == ' ' || r == '\t' || r == ';'
		}) {
			if f != "" {
				out = append(out, f)
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// normalizeSite 清理用户提交的空白并拆分多行/多值输入。
func normalizeSite(site *Site) {
	site.Domain = canonicalSiteDomain(site.Domain)
	site.LBPolicy = strings.TrimSpace(site.LBPolicy)
	site.LBKey = strings.TrimSpace(site.LBKey)
	site.HealthURI = strings.TrimSpace(site.HealthURI)
	site.HealthIntv = strings.TrimSpace(site.HealthIntv)
	site.FailDuration = strings.TrimSpace(site.FailDuration)
	site.LBTryDuration = strings.TrimSpace(site.LBTryDuration)
	site.StickyCookie = strings.TrimSpace(site.StickyCookie)
	// lb_policy=cookie 只是「粘性会话」的另一种 JSON 表示；没有 Cookie 名时不能保留裸 cookie 策略，
	// 否则关闭粘性后 Caddy 仍会用默认 Cookie 名 lb 继续粘性。
	if site.LBPolicy == "cookie" && site.StickyCookie == "" {
		site.LBPolicy = ""
	}
	if site.LBPolicy != "header" && site.LBPolicy != "query" {
		site.LBKey = ""
	}
	if site.LBPolicy != "weighted_round_robin" {
		site.LBWeights = nil
	}
	site.StripPrefix = strings.TrimSpace(site.StripPrefix)
	site.RewriteTo = strings.TrimSpace(site.RewriteTo)
	site.TryFiles = strings.TrimSpace(site.TryFiles)
	site.RedirTo = strings.TrimSpace(site.RedirTo)
	site.StaticRoot = strings.TrimSpace(site.StaticRoot)
	site.BasicAuthUser = strings.TrimSpace(site.BasicAuthUser)
	site.BasicAuthHash = strings.TrimSpace(site.BasicAuthHash)
	site.BasicAuthPass = strings.TrimSpace(site.BasicAuthPass)
	site.ForwardAuthURL = strings.TrimSpace(site.ForwardAuthURL)
	site.ForwardAuthURI = strings.TrimSpace(site.ForwardAuthURI)
	site.ACMEEmail = strings.TrimSpace(site.ACMEEmail)
	site.ACMEDNS = strings.TrimSpace(site.ACMEDNS)
	site.TLSResolvers = strings.TrimSpace(site.TLSResolvers)
	site.TLSMode = strings.TrimSpace(site.TLSMode)
	site.TLSCertFile = strings.TrimSpace(site.TLSCertFile)
	site.TLSKeyFile = strings.TrimSpace(site.TLSKeyFile)
	site.TLSMinVersion = strings.TrimSpace(site.TLSMinVersion)
	site.LogRollAt = strings.TrimSpace(site.LogRollAt)
	site.LogKeepFor = strings.TrimSpace(site.LogKeepFor)
	site.Upstreams = cleanItems(site.Upstreams)
	site.HeaderUp = cleanLines(site.HeaderUp)
	site.HeaderDown = cleanLines(site.HeaderDown)
	site.Header = cleanLines(site.Header)
	site.TrustedProxies = cleanItems(site.TrustedProxies)
	site.IPAllow = cleanItems(site.IPAllow)
	site.IPDeny = cleanItems(site.IPDeny)
	if site.TLSResolvers != "" {
		site.TLSResolvers = strings.Join(strings.Fields(site.TLSResolvers), " ")
	}
}

// prepareSite 校验站点并在需要时调用 caddy hash-password 将明文密码转为 bcrypt 哈希。
func (s *Server) prepareSite(site *Site) error {
	normalizeSite(site)
	if err := s.validateStaticRoot(*site); err != nil {
		return err
	}
	if site.BasicAuthPass != "" {
		if site.BasicAuthUser == "" {
			return errors.New("基础认证需要填写用户名")
		}
		hash, err := hashPassword(s.app.caddy.BinaryPath(), site.BasicAuthPass)
		if err != nil {
			return err
		}
		site.BasicAuthHash = hash
		site.BasicAuthPass = ""
	}
	return ValidateSite(*site)
}

// applySiteChange 将保存操作应用到站点列表：
// 传入 original_domain 且与目标域名不同视为「重命名」，需保证旧域名被替换且新域名不冲突；
// 否则按域名大小写不敏感替换（同时清理历史遗留的同名重复项），不存在则追加。
func applySiteChange(sites []Site, site Site, originalDomain string) ([]Site, bool, error) {
	originalDomain = strings.TrimSpace(originalDomain)
	rename := originalDomain != "" && !strings.EqualFold(originalDomain, site.Domain)
	if rename {
		oldIdx := -1
		for i := range sites {
			if strings.EqualFold(sites[i].Domain, originalDomain) {
				oldIdx = i
				break
			}
		}
		if oldIdx < 0 {
			return nil, false, fmt.Errorf("原站点 %s 不存在，可能已被删除，请刷新后重试", originalDomain)
		}
		for _, existing := range sites {
			if strings.EqualFold(existing.Domain, site.Domain) && !strings.EqualFold(existing.Domain, originalDomain) {
				return nil, false, fmt.Errorf("目标域名已存在站点：%s", site.Domain)
			}
		}
		out := make([]Site, 0, len(sites))
		replaced := false
		for _, existing := range sites {
			if strings.EqualFold(existing.Domain, originalDomain) {
				if !replaced {
					out = append(out, site)
					replaced = true
				}
				continue
			}
			out = append(out, existing)
		}
		return out, true, nil
	}
	replaced := false
	next := make([]Site, 0, len(sites)+1)
	for _, existing := range sites {
		if strings.EqualFold(existing.Domain, site.Domain) {
			if !replaced {
				next = append(next, site)
				replaced = true
			}
			continue
		}
		next = append(next, existing)
	}
	if !replaced {
		next = append(next, site)
	}
	return next, false, nil
}

func (s *Server) handleAddSite(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Site
		OriginalDomain string `json:"original_domain"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	site := body.Site
	if err := s.prepareSite(&site); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	sites, err := s.currentSites()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	replaced := false
	for _, existing := range sites {
		if strings.EqualFold(existing.Domain, site.Domain) {
			replaced = true
			break
		}
	}
	originalDomain := strings.TrimSpace(body.OriginalDomain)
	renamed := originalDomain != "" && !strings.EqualFold(originalDomain, site.Domain)
	sites, _, err = applySiteChange(sites, site, originalDomain)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	src, err := GenerateCaddyfileWithOptions(sites, s.app.cfg.DataDir, s.globalOptions())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	note := "新增站点 " + site.Domain
	if renamed {
		note = "重命名站点 " + originalDomain + " → " + site.Domain
	} else if replaced {
		note = "更新站点 " + site.Domain
	}
	if err := s.applyCaddyfile(src, note, "form", "caddyfile"); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	s.writeMirrorSites(sites)
	s.app.store.AppendAudit("INFO", "site saved", map[string]any{"domain": site.Domain, "original_domain": originalDomain, "renamed": renamed, "upstreams": site.Upstreams})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sites": sites})
}

// handlePreviewSite 生成单个站点的 Caddyfile 预览，并在 Caddy 运行时附带 /adapt 预检结果（不修改线上配置）。
func (s *Server) handlePreviewSite(w http.ResponseWriter, r *http.Request) {
	var site Site
	if err := decodeBody(r, &site); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	normalizeSite(&site)
	if err := s.validateStaticRoot(site); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if site.BasicAuthPass != "" {
		// 预览时不启动 hash-password 子进程，用占位 bcrypt 哈希做语法预检
		site.BasicAuthHash = "$2a$14$" + strings.Repeat("a", 53)
		site.BasicAuthPass = ""
	}
	if err := ValidateSite(site); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	src, err := GenerateCaddyfile([]Site{site}, s.app.cfg.DataDir)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	resp := map[string]any{"ok": true, "caddyfile": src}
	if s.app.caddy.admin.Reachable() {
		if adapted, err := s.app.caddy.admin.Adapt(src); err != nil {
			resp["adapt_ok"] = false
			resp["adapt_error"] = err.Error()
		} else {
			resp["adapt_ok"] = true
			resp["adapted"] = json.RawMessage(adapted)
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeleteSite(w http.ResponseWriter, r *http.Request) {
	domain, err := url.PathUnescape(r.PathValue("domain"))
	if err != nil || !validSiteDomain(domain) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "站点地址不合法"})
		return
	}
	sites, err := s.currentSites()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	var kept []Site
	for _, site := range sites {
		if !strings.EqualFold(site.Domain, domain) {
			kept = append(kept, site)
		}
	}
	src, err := GenerateCaddyfileWithOptions(kept, s.app.cfg.DataDir, s.globalOptions())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.applyCaddyfile(src, "删除站点 "+domain, "form", "caddyfile"); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	s.writeMirrorSites(kept)
	s.app.store.AppendAudit("INFO", "site deleted", map[string]string{"domain": domain})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sites": kept})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if !s.app.caddy.admin.Reachable() {
		writeJSON(w, http.StatusOK, []UpstreamHealth{})
		return
	}
	m, err := s.app.caddy.admin.Metrics()
	if err != nil {
		writeJSON(w, http.StatusOK, []UpstreamHealth{})
		return
	}
	writeJSON(w, http.StatusOK, ParseUpstreamHealth(m))
}

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	raw, err := s.app.caddy.admin.Config()
	if err != nil {
		raw = json.RawMessage(`{}`)
	}
	cf, _ := s.app.store.ReadCaddyfile()
	if strings.TrimSpace(cf) == "" {
		if sites, e := s.currentSites(); e == nil && len(sites) > 0 {
			cf, _ = GenerateCaddyfileWithOptions(sites, s.app.cfg.DataDir, s.globalOptions())
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"caddyfile": cf, "json": json.RawMessage(raw)})
}

func (s *Server) handlePostConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
		Format  string `json:"format"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	format := strings.ToLower(strings.TrimSpace(body.Format))
	if format != "json" && format != "caddyfile" {
		if strings.HasPrefix(strings.TrimSpace(body.Content), "{") && json.Valid([]byte(strings.TrimSpace(body.Content))) {
			format = "json"
		} else {
			format = "caddyfile"
		}
	}
	if err := s.applyCaddyfile(body.Content, "高级模式写入配置", "advanced", format); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// CheckResponse 是 POST /api/config/check 的返回：静态检查 + 可选 /adapt 预检。
type CheckResponse struct {
	Syntax       SyntaxResult `json:"syntax"`
	OK           bool         `json:"ok"`
	AdaptChecked bool         `json:"adapt_checked"`
	AdaptOK      bool         `json:"adapt_ok"`
	AdaptError   string       `json:"adapt_error,omitempty"`
	Adapted      string       `json:"adapted,omitempty"`
}

func (s *Server) handleCheckConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	trimmed := strings.TrimSpace(body.Content)
	resp := CheckResponse{Syntax: CheckCaddyfileSyntax(body.Content)}
	resp.OK = resp.Syntax.OK
	if trimmed != "" && s.app.caddy.admin.Reachable() {
		if strings.HasPrefix(trimmed, "{") && resp.Syntax.Format == "json" {
			resp.AdaptChecked = true
			resp.AdaptOK = json.Valid([]byte(trimmed))
			if !resp.AdaptOK {
				resp.AdaptError = "JSON 配置语法错误"
			}
			resp.OK = resp.Syntax.OK && resp.AdaptOK
		} else if resp.Syntax.Format == "caddyfile" {
			resp.AdaptChecked = true
			if adapted, err := s.app.caddy.admin.Adapt(body.Content); err != nil {
				resp.AdaptError = err.Error()
			} else {
				resp.AdaptOK = true
				resp.Adapted = string(adapted)
			}
			resp.OK = resp.Syntax.OK && resp.AdaptOK
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	rng := r.URL.Query().Get("range")
	writeJSON(w, http.StatusOK, ComputeStats(s.app.cfg.DataDir, rng, time.Now()))
}

func (s *Server) handleAccessLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 200
	if v := q.Get("limit"); v != "" {
		fmt.Sscanf(v, "%d", &limit)
	}
	entries, total := ReadAccessLogTail(s.app.cfg.DataDir, limit, q.Get("level"), q.Get("q"))
	path := accessLogPath(s.app.cfg.DataDir)
	_, err := os.Stat(path)
	writeJSON(w, http.StatusOK, map[string]any{
		"file":    path,
		"exists":  err == nil,
		"total":   total,
		"entries": entries,
	})
}

func (s *Server) handleListSnapshots(w http.ResponseWriter, r *http.Request) {
	list, err := s.app.store.ListSnapshots()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	type summary struct {
		ID        string `json:"id"`
		CreatedAt string `json:"created_at"`
		Note      string `json:"note"`
		Source    string `json:"source"`
		SiteCount int    `json:"site_count"`
	}
	out := make([]summary, 0, len(list))
	for _, it := range list {
		out = append(out, summary{it.ID, it.CreatedAt, it.Note, it.Source, it.SiteCount})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateSnapshot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Note string `json:"note"`
	}
	_ = decodeBody(r, &body)
	if !s.app.caddy.admin.Reachable() {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Caddy 未运行，无法读取当前配置"})
		return
	}
	raw, err := s.app.caddy.admin.Config()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	note := strings.TrimSpace(body.Note)
	if note == "" {
		note = "手动快照"
	}
	if len(note) > 120 {
		note = note[:120]
	}
	sites, _ := s.currentSites()
	snap, err := s.app.store.SaveSnapshotWithSites(raw, note, "manual", sites)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.app.store.AppendAudit("INFO", "snapshot created", map[string]string{"id": snap.ID, "note": note})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": snap.ID, "created_at": snap.CreatedAt, "note": snap.Note, "source": snap.Source, "site_count": snap.SiteCount})
}

func (s *Server) handleRestoreSnapshot(w http.ResponseWriter, r *http.Request) {
	snap, err := s.app.store.GetSnapshot(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "快照不存在"})
		return
	}
	if !s.app.caddy.admin.Reachable() {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "Caddy 未运行"})
		return
	}
	if raw, err := s.app.caddy.admin.Config(); err == nil {
		_, _ = s.app.store.SaveSnapshotWithSites(raw, "回滚前自动快照", "restore", s.snapshotSites(raw))
	}
	if err := s.app.caddy.admin.Load(snap.Config); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	// 只用快照自身携带的站点模型恢复镜像；旧格式快照降级为从配置反解析，
	// 绝不混入回滚前的当前镜像（否则会把快照之后新增的字段复活）。
	restored := append([]Site(nil), snap.Sites...)
	if len(restored) == 0 {
		if live, err := SitesFromConfig(snap.Config); err == nil {
			restored = live
		}
	}
	s.writeMirrorSites(restored)
	// 快照只有 JSON 配置，清空过期的 Caddyfile 缓存，避免高级编辑器显示回滚前内容。
	_ = s.app.store.WriteCaddyfile("")
	s.app.store.AppendAudit("INFO", "snapshot restored", map[string]string{"id": snap.ID})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGetLogs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.app.store.ReadAudit(150))
}

func (s *Server) handleExportLogs(w http.ResponseWriter, r *http.Request) {
	scope := strings.ToLower(r.URL.Query().Get("scope"))
	if scope == "" {
		scope = "audit"
	}
	format := strings.ToLower(r.URL.Query().Get("format"))
	if format != "csv" && format != "txt" && format != "ndjson" {
		format = "ndjson"
	}
	var body []byte
	var mime, ext, name string
	if scope == "access" {
		q := r.URL.Query()
		entries, _ := ReadAccessLogTail(s.app.cfg.DataDir, 5000, q.Get("level"), q.Get("q"))
		name = "easycaddyui-access"
		switch format {
		case "csv":
			var buf bytes.Buffer
			w := csv.NewWriter(&buf)
			_ = w.Write([]string{"time", "level", "status", "method", "host", "uri", "client_ip", "duration_ms", "size", "msg"})
			for _, e := range entries {
				_ = w.Write([]string{e.Time, e.Level, fmt.Sprint(e.Status), e.Method, e.Host, e.URI, e.ClientIP, fmt.Sprint(e.DurationMS), fmt.Sprint(e.Size), e.Msg})
			}
			w.Flush()
			body, mime, ext = buf.Bytes(), "text/csv; charset=utf-8", "csv"
		case "txt":
			var buf bytes.Buffer
			for _, e := range entries {
				status := "-"
				if e.Status > 0 {
					status = fmt.Sprint(e.Status)
				}
				fmt.Fprintf(&buf, "%s %s %s %s %s %s %s %.2fms\n", e.Time, e.Level, status, e.Method, e.Host, e.URI, e.ClientIP, e.DurationMS)
			}
			body, mime, ext = buf.Bytes(), "text/plain; charset=utf-8", "txt"
		default:
			var buf bytes.Buffer
			for _, e := range entries {
				line, _ := json.Marshal(e)
				buf.Write(line)
				buf.WriteByte('\n')
			}
			body, mime, ext = buf.Bytes(), "application/x-ndjson; charset=utf-8", "ndjson"
		}
	} else {
		entries := s.app.store.ReadAudit(500)
		name = "easycaddyui-audit"
		switch format {
		case "csv":
			var buf bytes.Buffer
			w := csv.NewWriter(&buf)
			_ = w.Write([]string{"time", "level", "msg", "data"})
			for _, e := range entries {
				d, _ := json.Marshal(e.Data)
				_ = w.Write([]string{e.Time, e.Level, e.Msg, string(d)})
			}
			w.Flush()
			body, mime, ext = buf.Bytes(), "text/csv; charset=utf-8", "csv"
		case "txt":
			var buf bytes.Buffer
			for _, e := range entries {
				fmt.Fprintf(&buf, "%s %s %s\n", e.Time, e.Level, e.Msg)
			}
			body, mime, ext = buf.Bytes(), "text/plain; charset=utf-8", "txt"
		default:
			var buf bytes.Buffer
			for _, e := range entries {
				line, _ := json.Marshal(e)
				buf.Write(line)
				buf.WriteByte('\n')
			}
			body, mime, ext = buf.Bytes(), "application/x-ndjson; charset=utf-8", "ndjson"
		}
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.%s"`, name, ext))
	_, _ = w.Write(body)
}

func (s *Server) handleGetCerts(w http.ResponseWriter, r *http.Request) {
	settings := s.app.store.GetSettings()
	res := ScanCerts(s.app.cfg, settings, time.Now())
	missing := []string{}
	if sites, err := s.currentSites(); err == nil {
		for _, site := range sites {
			if !site.HTTPS {
				continue
			}
			found := false
			for _, c := range res.Items {
				if certMatchesDomain(c, site.Domain) {
					found = true
					break
				}
			}
			if !found {
				missing = append(missing, site.Domain)
			}
		}
	}
	res.Missing = missing
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleExportCert(w http.ResponseWriter, r *http.Request) {
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))
	if !validSiteDomain(domain) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "站点地址不合法"})
		return
	}
	pemBytes, err := ExportCertPEM(s.app.cfg, s.app.store.GetSettings(), domain, time.Now())
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	s.app.store.AppendAudit("INFO", "certificate exported", map[string]string{"domain": domain})
	w.Header().Set("Content-Type", "application/x-pem-file")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.crt"`, safeCertFileName(domain)))
	_, _ = w.Write(pemBytes)
}

type settingsView struct {
	Mode            string   `json:"mode"`
	ListenAddr      string   `json:"listen_addr"`
	AdminURL        string   `json:"admin_url"`
	AuthRequired    bool     `json:"auth_required"`
	Desktop         bool     `json:"desktop"`
	CaddyPath       string   `json:"caddy_path"`
	KeepRunning     bool     `json:"keep_running_on_exit"`
	AutoSnapshot    bool     `json:"auto_snapshot"`
	MetricsPerHost  bool     `json:"metrics_per_host"`
	StorageDir      string   `json:"storage_dir"`
	DataDir         string   `json:"data_dir"`
	StorageDirs     []string `json:"caddy_storage_dirs"`
	UIVersion       string   `json:"ui_version"`
	BundledCaddyVer string   `json:"bundled_caddy_version"`
	MaxAdvanced     int      `json:"advanced_option_count"`
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	st := s.app.store.GetSettings()
	writeJSON(w, http.StatusOK, settingsView{
		Mode: s.app.cfg.Mode, ListenAddr: s.app.cfg.ListenAddr, AdminURL: s.app.cfg.AdminURL,
		AuthRequired: s.app.cfg.AuthRequired, Desktop: s.app.guiMode,
		CaddyPath: s.app.caddy.BinaryPath(), KeepRunning: st.KeepRunningOnExit,
		AutoSnapshot: st.AutoSnapshot, MetricsPerHost: st.MetricsPerHost,
		StorageDir: st.StorageDir, DataDir: s.app.cfg.DataDir,
		StorageDirs: caddyStorageDirs(s.app.cfg, st),
		UIVersion:   uiVersion, BundledCaddyVer: bundledCaddyVer,
		MaxAdvanced: 18,
	})
}

func (s *Server) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		KeepRunning    *bool   `json:"keep_running_on_exit"`
		AutoSnapshot   *bool   `json:"auto_snapshot"`
		MetricsPerHost *bool   `json:"metrics_per_host"`
		StorageDir     *string `json:"storage_dir"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if body.StorageDir != nil {
		p := strings.TrimSpace(*body.StorageDir)
		if p != "" {
			st, err := os.Stat(p)
			if err != nil || !st.IsDir() {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Caddy 存储目录不存在或不是目录"})
				return
			}
		}
	}
	beforeGlobal := s.globalOptions()
	err := s.app.store.UpdateSettings(func(st *Settings) {
		if body.KeepRunning != nil {
			st.KeepRunningOnExit = *body.KeepRunning
		}
		if body.AutoSnapshot != nil {
			st.AutoSnapshot = *body.AutoSnapshot
		}
		if body.MetricsPerHost != nil {
			st.MetricsPerHost = *body.MetricsPerHost
		}
		if body.StorageDir != nil {
			st.StorageDir = strings.TrimSpace(*body.StorageDir)
		}
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	after := s.globalOptions()
	s.app.store.AppendAudit("INFO", "settings updated", map[string]any{
		"keep_running_on_exit": s.app.store.GetSettings().KeepRunningOnExit,
		"auto_snapshot":        s.app.store.GetSettings().AutoSnapshot,
		"metrics_per_host":     after.MetricsPerHost,
	})
	// 全局块（metrics per_host）变化时，若 Caddy 正在运行则自动重新生成并应用一次配置
	regenNote := ""
	if beforeGlobal.MetricsPerHost != after.MetricsPerHost {
		if sites, e := s.currentSites(); e == nil {
			if src, e2 := GenerateCaddyfileWithOptions(sites, s.app.cfg.DataDir, after); e2 == nil {
				if e3 := s.applyCaddyfile(src, "切换全局指标选项", "settings", "caddyfile"); e3 != nil {
					regenNote = e3.Error()
				}
			}
		}
	}
	resp := map[string]any{"ok": true}
	if regenNote != "" {
		resp["warning"] = regenNote
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleReference(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, LocalizedDirectiveDocs())
}
