package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// 配置导出 / 导入：支持导出 Caddyfile 与应用配置包（站点 + 可移植运行偏好），
// 导入 Caddyfile 直接走 /adapt → /load 写入通道；导入应用配置包按表单生成逻辑重建站点并热加载。
const (
	exportBundleApp    = "EasyCaddyUI"
	exportBundleSchema = 1
)

// ExportBundle 是「导出应用配置」下载的 JSON 结构，换机或重装后可整体导入。
type ExportBundle struct {
	App        string          `json:"app"`
	Schema     int             `json:"schema"`
	AppVersion string          `json:"app_version,omitempty"`
	ExportedAt string          `json:"exported_at"`
	Caddyfile  string          `json:"caddyfile,omitempty"`
	Sites      []Site          `json:"sites"`
	Settings   *ExportSettings `json:"settings,omitempty"`
}

// ExportSettings 仅包含可移植偏好；监听地址、认证口令、二进制路径等与当前机器绑定，不导出。
type ExportSettings struct {
	KeepRunningOnExit bool `json:"keep_running_on_exit"`
	AutoSnapshot      bool `json:"auto_snapshot"`
	MetricsPerHost    bool `json:"metrics_per_host"`
}

func exportName(ext string) string {
	return "easycaddyui-" + time.Now().Format("20060102-150405") + ext
}

// currentCaddyfile 优先取最近一次实际写入的 Caddyfile 源码，缺失时按站点镜像重新生成。
func (s *Server) currentCaddyfile() string {
	if src, err := s.app.store.ReadCaddyfile(); err == nil && strings.TrimSpace(src) != "" {
		return src
	}
	sites, err := s.currentSites()
	if err != nil || len(sites) == 0 {
		return ""
	}
	src, err := GenerateCaddyfileWithOptions(sites, s.app.cfg.DataDir, s.globalOptions())
	if err != nil {
		return ""
	}
	return src
}

func (s *Server) handleExportCaddyfile(w http.ResponseWriter, r *http.Request) {
	src := s.currentCaddyfile()
	if strings.TrimSpace(src) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "没有可导出的 Caddyfile（尚未配置站点）"})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+exportName(".caddyfile")+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(src))
}

func (s *Server) handleExportBundle(w http.ResponseWriter, r *http.Request) {
	st := s.app.store.GetSettings()
	sites, err := s.currentSites()
	if err != nil {
		sites = s.readMirrorSites()
	}
	if sites == nil {
		sites = []Site{}
	}
	bundle := ExportBundle{
		App:        exportBundleApp,
		Schema:     exportBundleSchema,
		AppVersion: uiVersion,
		ExportedAt: time.Now().Format(time.RFC3339),
		Caddyfile:  s.currentCaddyfile(),
		Sites:      sites,
		Settings: &ExportSettings{
			KeepRunningOnExit: st.KeepRunningOnExit,
			AutoSnapshot:      st.AutoSnapshot,
			MetricsPerHost:    st.MetricsPerHost,
		},
	}
	b, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+exportName(".json")+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

func (s *Server) handleImportCaddyfile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Caddyfile string `json:"caddyfile"`
	}
	if err := decodeBody(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	src := strings.ReplaceAll(body.Caddyfile, "\r\n", "\n")
	if strings.TrimSpace(src) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Caddyfile 内容不能为空"})
		return
	}
	if err := s.applyCaddyfile(src, "导入 Caddyfile", "import", "caddyfile"); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	sites := s.readMirrorSites()
	if sites == nil {
		sites = []Site{}
	}
	s.app.store.AppendAudit("INFO", "caddyfile imported", map[string]any{"sites": len(sites)})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sites": sites})
}

func (s *Server) handleImportBundle(w http.ResponseWriter, r *http.Request) {
	var bundle ExportBundle
	if err := decodeBody(r, &bundle); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if bundle.App != "" && !strings.EqualFold(bundle.App, exportBundleApp) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "不是 EasyCaddyUI 的配置包"})
		return
	}
	if bundle.Schema != 0 && bundle.Schema != exportBundleSchema {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("不支持的配置包版本：%d", bundle.Schema)})
		return
	}
	if len(bundle.Sites) > 2000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "站点数量过多（最多 2000 个）"})
		return
	}
	sites := make([]Site, 0, len(bundle.Sites))
	seen := make(map[string]bool, len(bundle.Sites))
	for _, raw := range bundle.Sites {
		site := raw
		site.BasicAuthPass = ""
		normalizeSite(&site)
		if err := s.prepareSite(&site); err != nil {
			label := site.Domain
			if label == "" {
				label = "（空地址）"
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("站点 %s 校验失败：%v", label, err)})
			return
		}
		key := strings.ToLower(site.Domain)
		if seen[key] {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "配置包中存在重复站点：" + site.Domain})
			return
		}
		seen[key] = true
		sites = append(sites, site)
	}
	// 配置包缺少 settings 时保留本机偏好，只恢复站点。
	applySettings := bundle.Settings != nil
	opt := s.globalOptions()
	if applySettings {
		opt = GlobalOptions{MetricsPerHost: bundle.Settings.MetricsPerHost}
	}
	// 先应用站点配置，成功后再写入偏好，避免半途失败留下不一致状态。
	src, err := GenerateCaddyfileWithOptions(sites, s.app.cfg.DataDir, opt)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.applyCaddyfile(src, fmt.Sprintf("导入应用配置（%d 个站点）", len(sites)), "form", "caddyfile"); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	s.writeMirrorSites(sites)
	if applySettings {
		_ = s.app.store.UpdateSettings(func(set *Settings) {
			set.KeepRunningOnExit = bundle.Settings.KeepRunningOnExit
			set.AutoSnapshot = bundle.Settings.AutoSnapshot
			set.MetricsPerHost = bundle.Settings.MetricsPerHost
		})
	}
	s.app.store.AppendAudit("INFO", "bundle imported", map[string]any{"sites": len(sites)})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sites": sites})
}
