package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	uiVersion          = "v0.1.0"
	bundledCaddyVer    = "v2.11.9"
	defaultAdminURL    = "http://127.0.0.1:2019"
	dataDirName        = "data"
	settingsFileName   = "settings.json"
	snapshotsDirName   = "snapshots"
	auditLogFileName   = "ui-audit.jsonl"
	uiLogFileName      = "easycaddyui.log"
	sitesMirrorName    = "sites.json"
	caddyfileStoreName = "current.caddyfile"
	caddyLogFileName   = "caddy-stdout.log"
)

// Config 由命令行参数与环境变量组成，启动时解析一次。
type Config struct {
	Mode         string
	ListenAddr   string
	CaddyPath    string
	AdminURL     string
	DataDir      string
	Password     string
	AuthMode     string
	AuthRequired bool
	NoGUI        bool
	Executable   string
	ExeDir       string
	AllowedHosts []string
}

func loadConfig() (*Config, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return nil, err
	}
	exeDir := filepath.Dir(exe)

	cfg := &Config{Executable: exe, ExeDir: exeDir}
	flag.StringVar(&cfg.Mode, "mode", "local", "运行模式：local（仅本机桌面）或 web（后台/远程访问）")
	flag.StringVar(&cfg.ListenAddr, "addr", "", "面板监听地址，默认 127.0.0.1:8090")
	flag.StringVar(&cfg.CaddyPath, "caddy-path", "", "Caddy 可执行文件路径，默认自动查找同目录")
	flag.StringVar(&cfg.AdminURL, "admin", defaultAdminURL, "Caddy Admin API 地址（只允许本机）")
	flag.StringVar(&cfg.DataDir, "data-dir", "", "数据目录，默认可执行文件同目录 data/")
	flag.StringVar(&cfg.Password, "password", os.Getenv("EASYCADDYUI_PASSWORD"), "管理员密码（仅在启用登录验证时需要，也可设环境变量）")
	flag.StringVar(&cfg.AuthMode, "auth", "auto", "登录验证：auto（本地关闭 / web 或非本机监听开启）、on、off")
	flag.BoolVar(&cfg.NoGUI, "no-gui", false, "不打开桌面窗口，仅作为 Web 服务运行")
	allowedHostsFlag := flag.String("allowed-hosts", os.Getenv("EASYCADDYUI_ALLOWED_HOSTS"), "额外允许访问面板的 Host（逗号分隔，支持 *.example.com 与 *）")
	flag.Parse()
	for _, h := range strings.FieldsFunc(*allowedHostsFlag, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		h = strings.ToLower(strings.TrimSpace(h))
		if h != "" {
			cfg.AllowedHosts = append(cfg.AllowedHosts, h)
		}
	}

	cfg.Mode = strings.ToLower(strings.TrimSpace(cfg.Mode))
	if cfg.Mode != "local" && cfg.Mode != "web" {
		return nil, fmt.Errorf("--mode 只能是 local 或 web")
	}
	cfg.AuthMode = strings.ToLower(strings.TrimSpace(cfg.AuthMode))
	if cfg.AuthMode != "auto" && cfg.AuthMode != "on" && cfg.AuthMode != "off" {
		return nil, fmt.Errorf("--auth 只能是 auto、on 或 off")
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = "127.0.0.1:8090"
	}
	if !strings.Contains(cfg.ListenAddr, ":") {
		cfg.ListenAddr = "127.0.0.1:" + cfg.ListenAddr
	}
	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(exeDir, dataDirName)
	}
	cfg.DataDir, err = filepath.Abs(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	if err := validateAdminURL(cfg.AdminURL); err != nil {
		return nil, err
	}
	if cfg.CaddyPath != "" {
		cfg.CaddyPath, err = filepath.Abs(cfg.CaddyPath)
		if err != nil {
			return nil, err
		}
	}
	loopback := isLoopbackListen(cfg.ListenAddr)
	switch cfg.AuthMode {
	case "on":
		cfg.AuthRequired = true
	case "off":
		if cfg.Mode == "web" || !loopback {
			return nil, fmt.Errorf("web 模式或非本机监听地址必须启用登录验证，不能用 --auth off")
		}
		cfg.AuthRequired = false
	default: // auto
		cfg.AuthRequired = cfg.Mode == "web" || !loopback
	}
	return cfg, nil
}

// validateAdminURL 拒绝任何非本机 Admin 地址，避免把 Caddy root 权限暴露出去。
func validateAdminURL(u string) error {
	low := strings.ToLower(u)
	if !strings.HasPrefix(low, "http://127.0.0.1:") &&
		!strings.HasPrefix(low, "http://localhost:") &&
		!strings.HasPrefix(low, "http://[::1]:") {
		return fmt.Errorf("Admin API 只能绑定本机 127.0.0.1 / localhost / ::1")
	}
	return nil
}

func isLoopbackListen(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	h := strings.ToLower(strings.Trim(strings.TrimSpace(host), "[]"))
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

type App struct {
	cfg        *Config
	store      *Store
	caddy      *CaddyManager
	srv        *Server
	publicCSRF string
	guiMode    bool
	quit       chan struct{}
	quitOnce   sync.Once

	panelURL     string
	tray         *trayController
	winMu        sync.Mutex
	win          *appWindow
	caddyRunning atomic.Bool
	quitting     atomic.Bool
}

func (a *App) requestQuit() {
	a.quitting.Store(true)
	a.quitOnce.Do(func() { close(a.quit) })
}

// currentWindow 返回当前受面板跟踪的控制台窗口（可能为 nil）。
func (a *App) currentWindow() *appWindow {
	a.winMu.Lock()
	defer a.winMu.Unlock()
	return a.win
}

// openConsole 打开控制台窗口；如果已有窗口则尝试置前。
func (a *App) openConsole() {
	if w := a.currentWindow(); w != nil && w.Running() {
		if w.Focus() {
			return
		}
	}
	nw, ok := launchAppWindow(a.panelURL, a.cfg.DataDir)
	if !ok {
		log.Printf("打开控制台窗口失败：未找到可用浏览器")
		if a.tray != nil {
			a.tray.balloon("EasyCaddyUI", "未能打开控制台窗口，请手动访问 "+a.panelURL)
		}
		return
	}
	if nw == nil {
		// 已回落到系统默认浏览器，无法跟踪窗口生命周期。
		return
	}
	a.winMu.Lock()
	a.win = nw
	a.winMu.Unlock()
	go a.watchWindow(nw)
}

// watchWindow 等待控制台窗口关闭。Windows 下关闭窗口不再退出面板：
// 面板留在托盘、Caddy 继续服务；只有显式「退出」才会结束进程。
func (a *App) watchWindow(w *appWindow) {
	userClosed := w.Wait()
	a.winMu.Lock()
	if a.win == w {
		a.win = nil
	}
	a.winMu.Unlock()
	if !userClosed || a.quitting.Load() {
		return
	}
	if a.tray != nil {
		log.Printf("控制台窗口已关闭，面板与 Caddy 继续在系统托盘运行")
		msg := "控制台窗口已关闭，面板已最小化到系统托盘。\n右键托盘图标可重新打开或退出。"
		if a.caddy.Status().Running {
			msg = "控制台窗口已关闭，Caddy 继续服务。\n右键托盘图标可重新打开或退出。"
		}
		a.tray.balloon("EasyCaddyUI 仍在运行", msg)
		return
	}
	a.requestQuit()
}

// initTray 初始化系统托盘（仅 Windows 生效）并定期刷新状态与提示文字。
func (a *App) initTray() {
	a.tray = startTray(trayHooks{
		OpenConsole: func() { a.openConsole() },
		StartCaddy:  func() { a.trayStartCaddy() },
		StopCaddy:   func() { a.trayStopCaddy() },
		Quit:        func() { a.trayQuit() },
		Status:      func() bool { return a.caddyRunning.Load() },
	})
	if a.tray == nil {
		return
	}
	log.Printf("系统托盘已就绪")
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		lastTip := ""
		for {
			select {
			case <-a.quit:
				return
			case <-ticker.C:
				st := a.caddy.Status()
				a.caddyRunning.Store(st.Running)
				tip := "EasyCaddyUI · Caddy 已停止"
				if st.Running {
					tip = "EasyCaddyUI · Caddy 运行中"
				}
				if tip != lastTip {
					a.tray.setTip(tip)
					lastTip = tip
				}
			}
		}
	}()
}

func (a *App) trayStartCaddy() {
	if a.tray == nil {
		return
	}
	if err := a.caddy.Start(); err != nil {
		a.tray.balloon("Caddy 启动失败", err.Error())
		return
	}
	a.caddyRunning.Store(true)
	a.tray.setTip("EasyCaddyUI · Caddy 运行中")
	a.tray.balloon("Caddy 已启动", "正在按已保存配置提供服务")
}

func (a *App) trayStopCaddy() {
	if a.tray == nil {
		return
	}
	if err := a.caddy.Stop(); err != nil {
		a.tray.balloon("停止 Caddy 失败", err.Error())
		return
	}
	a.caddyRunning.Store(false)
	a.tray.setTip("EasyCaddyUI · Caddy 已停止")
	a.tray.balloon("Caddy 已停止", "由面板托管的 Caddy 已优雅退出")
}

// trayQuit 处理托盘「退出 EasyCaddyUI」：若退出会停止仍在服务的托管 Caddy，先确认一次。
func (a *App) trayQuit() {
	if a.caddy.ManagedRunning() && !a.store.GetSettings().KeepRunningOnExit {
		if !confirmYesNo("退出 EasyCaddyUI", "退出面板将同时停止由面板启动的 Caddy，站点会下线。\n\n确定退出吗？\n（可在设置的「运行偏好」中改为退出时保持 Caddy 运行）") {
			return
		}
	}
	a.requestQuit()
}

// initLogging 把日志写入 data/easycaddyui.log；无控制台构建下不再显示黑色窗口。
func initLogging(dataDir string) (io.Closer, error) {
	logPath := filepath.Join(dataDir, uiLogFileName)
	if st, err := os.Stat(logPath); err == nil && st.Size() > 5<<20 {
		_ = os.Rename(logPath, logPath+".old")
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	w := consoleWriter()
	if w == io.Discard {
		log.SetOutput(f)
	} else {
		log.SetOutput(io.MultiWriter(f, w))
	}
	return f, nil
}

func fatal(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	log.Print(msg)
	showFatal(msg)
	os.Exit(1)
}

func main() {
	log.SetFlags(log.LstdFlags)
	cfg, err := loadConfig()
	if err != nil {
		fatal("配置错误：%v", err)
	}
	silentFatal = cfg.NoGUI
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		fatal("创建数据目录失败：%v", err)
	}
	logFile, err := initLogging(cfg.DataDir)
	if err != nil {
		fatal("初始化日志失败：%v", err)
	}
	defer logFile.Close()

	addr := cfg.ListenAddr
	panelURL := "http://" + hostPortForURL(addr)

	// 整机单实例：通过系统级互斥体/文件锁判定，不依赖监听端口。
	// 第二次启动时打开已有面板窗口（GUI）或记录日志后退出（无界面）。
	releaseInstance, first := acquireSingleInstance()
	if !first {
		existingURL := panelURL
		if info, ok := readInstanceInfo(); ok && info.URL != "" {
			existingURL = info.URL
		}
		log.Printf("EasyCaddyUI 已在运行（%s），本实例退出", existingURL)
		if !cfg.NoGUI {
			if w, ok := launchAppWindow(existingURL, cfg.DataDir); ok && w != nil {
				w.Wait()
			}
		}
		return
	}
	defer releaseInstance()

	// 先占用监听端口：若端口被占用，区分「已有面板（含旧版本实例）」与「其它程序」，
	// 避免向上抛出生硬的 bind 错误框。
	outcome, err := resolvePanelListener(cfg.ListenAddr, cfg.NoGUI, confirmYesNo, probePanelAt)
	if err != nil {
		switch {
		case errors.Is(err, errPanelAlreadyRunning):
			existingURL := outcome.existingURL
			log.Printf("检测到已有 EasyCaddyUI 面板正在运行（%s，%s），本实例退出", existingURL, outcome.version)
			if !cfg.NoGUI {
				if _, hasInfo := readInstanceInfo(); !hasInfo {
					showInfo("EasyCaddyUI", fmt.Sprintf("检测到已有 EasyCaddyUI 面板正在运行（%s）。\n\n已为你打开现有控制台窗口。\n如需运行当前版本，请先退出旧实例后重新启动。", existingURL))
				}
				// 只负责把已有面板的窗口打开，不等待窗口关闭。
				_, _ = launchAppWindow(existingURL, cfg.DataDir)
			}
			return
		case errors.Is(err, errUserCanceledStartup):
			log.Printf("面板端口被占用，用户取消启动")
			return
		default:
			fatal("面板监听失败（%s）：%v", cfg.ListenAddr, err)
		}
	}
	ln := outcome.ln
	cfg.ListenAddr = outcome.addr
	panelURL = "http://" + hostPortForURL(cfg.ListenAddr)

	if cfg.Mode == "web" && (strings.HasPrefix(cfg.ListenAddr, "0.0.0.0") || strings.HasPrefix(cfg.ListenAddr, ":")) {
		log.Printf("警告：web 模式监听 %s，请务必前置 HTTPS 反代并限制来源 IP", cfg.ListenAddr)
	}

	store, err := NewStore(cfg)
	if err != nil {
		fatal("初始化存储失败：%v", err)
	}
	caddy := NewCaddyManager(cfg, store)
	app := &App{
		cfg:        cfg,
		store:      store,
		caddy:      caddy,
		publicCSRF: randomHex(24),
		quit:       make(chan struct{}),
		panelURL:   panelURL,
	}
	app.srv = NewServer(app)

	httpSrv := &http.Server{Handler: app.srv.Handler()}
	go func() {
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("面板服务退出：%v", err)
			app.requestQuit()
		}
	}()
	if err := writeInstanceInfo(instanceInfo{
		PID:       os.Getpid(),
		URL:       panelURL,
		Addr:      cfg.ListenAddr,
		DataDir:   cfg.DataDir,
		NoGUI:     cfg.NoGUI,
		StartedAt: nowRFC3339(),
	}); err != nil {
		log.Printf("写入实例状态失败：%v", err)
	}
	defer removeInstanceInfo(os.Getpid())

	log.Printf("EasyCaddyUI %s | mode=%s | auth=%v | %s", uiVersion, cfg.Mode, cfg.AuthRequired, panelURL)
	log.Printf("Admin API: %s | data: %s | log: %s", cfg.AdminURL, cfg.DataDir, filepath.Join(cfg.DataDir, uiLogFileName))
	if info := caddy.Version(); info.Version != "" {
		log.Printf("Caddy 二进制: %s (%s, sha256=%s)", info.BinaryPath, info.Version, info.ShortSHA())
	} else {
		log.Println("Caddy 二进制：未找到，请将 caddy 放到本程序同目录或用 --caddy-path 指定")
	}
	if cfg.AuthRequired {
		log.Printf("登录验证已开启：请输入管理员密码（--password 或 EASYCADDYUI_PASSWORD）")
	} else {
		log.Printf("登录验证已关闭：仅监听本机回环 %s，无需密码即可管理", cfg.ListenAddr)
	}

	if !cfg.NoGUI {
		app.guiMode = true
		app.initTray()
		app.openConsole()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-app.quit:
	case <-sig:
		log.Printf("收到退出信号，正在关闭")
	}

	// 关闭控制台窗口并移除托盘图标，再按设置处理由面板托管的 Caddy。
	if w := app.currentWindow(); w != nil {
		w.Close()
	}
	if app.tray != nil {
		app.tray.stop()
	}
	// 退出前按设置处理由本面板托管的 Caddy：默认优雅停止，避免留下孤儿进程占用端口；
	// 勾选「关闭面板时保持 Caddy 运行」后则保留 Caddy 继续服务。
	if caddy.ManagedRunning() {
		if store.GetSettings().KeepRunningOnExit {
			log.Printf("keep_running_on_exit=true：退出面板后由面板启动的 Caddy 继续运行")
		} else if err := caddy.Stop(); err != nil {
			log.Printf("退出时停止 Caddy 失败：%v", err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	log.Printf("EasyCaddyUI 已退出")
}

// hostPortForURL 把 0.0.0.0 / :port 归一成可访问的本机地址。
func hostPortForURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}
