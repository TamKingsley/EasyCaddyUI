//go:build windows

package main

import (
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	user32            = syscall.NewLazyDLL("user32.dll")
	procGetConsoleMod = kernel32.NewProc("GetConsoleMode")
	procMessageBoxW   = user32.NewProc("MessageBoxW")

	procEnumWindows           = user32.NewProc("EnumWindows")
	procGetWindowThreadProcID = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procShowWindow            = user32.NewProc("ShowWindow")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
)

// consoleWriter 在 -H=windowsgui（无控制台）构建下返回 io.Discard，
// 避免把日志写向无效句柄；从终端直接运行控制台版时仍可看到输出。
func consoleWriter() io.Writer {
	var mode uint32
	h := syscall.Handle(os.Stderr.Fd())
	r, _, _ := procGetConsoleMod.Call(uintptr(h), uintptr(unsafe.Pointer(&mode)))
	if r == 0 {
		return io.Discard
	}
	return os.Stderr
}

// silentFatal 为 true 时只写日志，不弹窗（--no-gui 的自动化/服务场景）。
var silentFatal bool

func showFatal(msg string) {
	if silentFatal {
		return
	}
	title, _ := syscall.UTF16PtrFromString("EasyCaddyUI")
	body, _ := syscall.UTF16PtrFromString(msg)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x10)
}

// showInfo 显示纯提示弹窗（无控制台构建下唯一的用户可见反馈渠道）。
func showInfo(title, msg string) {
	if silentFatal {
		log.Printf("%s: %s", title, msg)
		return
	}
	t, _ := syscall.UTF16PtrFromString(title)
	b, _ := syscall.UTF16PtrFromString(msg)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(t)), 0x40)
}

// confirmYesNo 弹出「是 / 否」确认框；点击关闭按钮视为「否」。
func confirmYesNo(title, msg string) bool {
	if silentFatal {
		return false
	}
	t, _ := syscall.UTF16PtrFromString(title)
	b, _ := syscall.UTF16PtrFromString(msg)
	r, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(t)), 0x04|0x20)
	return r == 6 // IDYES
}

var browserCandidates = []string{
	`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
	`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	`C:\Program Files\Google\Chrome\Application\chrome.exe`,
	`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
}

// findAppBrowser 返回支持 --app 模式的 Chromium 内核浏览器（Edge 优先）。
func findAppBrowser() string {
	for _, p := range browserCandidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	for _, name := range []string{"msedge.exe", "chrome.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

// appWindowArgs 构造 Chromium --app 窗口的启动参数。
// 其中 --disable-sync 与 msImplicitSignin 等特性开关用于阻止 Edge 使用本机 Windows 账号
// 隐式登录并弹出「正在所有设备上同步浏览数据」提示；本面板只需要一个干净的本地页面窗口。
func appWindowArgs(url, profile string) []string {
	return []string{
		"--app=" + url,
		"--user-data-dir=" + profile,
		"--window-size=1320,860",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-background-mode",
		// 关闭后台联网与组件更新检查：避免 Edge 在部分机器上弹出「无法更新 Microsoft Edge」提示
		"--disable-background-networking",
		"--disable-component-update",
		// 关闭同步与隐式登录：本机登录了 Windows Microsoft 账号时，Edge 会在新配置目录里
		// 自动隐式登录并弹出同步许可提示；本面板不需要账号体系。
		"--disable-sync",
		"--disable-features=msEdgeStartupBoost,msEdgeSidebarV2,msImplicitSignin,msSignIn,msSyncPromo,EdgeSync,FirstRunExperience",
	}
}

// appWindow 代表一个由面板托管的控制台窗口（Chromium --app 进程）。
type appWindow struct {
	cmd     *exec.Cmd
	pid     int
	started time.Time
	mu      sync.Mutex
	running bool
}

// Wait 阻塞直到窗口进程退出；返回 true 表示窗口确实被用户关闭（而非启动后立刻交接进程）。
func (w *appWindow) Wait() bool {
	if w == nil || w.cmd == nil {
		return false
	}
	_ = w.cmd.Wait()
	w.mu.Lock()
	w.running = false
	w.mu.Unlock()
	elapsed := time.Since(w.started)
	log.Printf("desktop window closed after %s", elapsed.Round(time.Second))
	// 浏览器可能在已有实例中打开窗口后立即退出；此时不视为用户关闭窗口。
	return elapsed >= 2*time.Second
}

// Running 报告窗口进程是否仍在运行。
func (w *appWindow) Running() bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running
}

// Close 结束控制台窗口进程（退出程序时调用，避免留下指向已关闭面板的窗口）。
func (w *appWindow) Close() {
	if w == nil || w.cmd == nil || w.cmd.Process == nil {
		return
	}
	if w.Running() {
		_ = w.cmd.Process.Kill()
	}
}

// Focus 尝试把已打开的控制台窗口恢复到前台。
func (w *appWindow) Focus() bool {
	if w == nil || w.pid == 0 {
		return false
	}
	return focusWindowByPID(w.pid)
}

var (
	focusMu     sync.Mutex
	focusPID    uintptr
	focusHandle uintptr
)

// focusEnumCB 只注册一次，通过包级状态与 focusWindowByPID 通信。
var focusEnumCB = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	var wpid uint32
	procGetWindowThreadProcID.Call(hwnd, uintptr(unsafe.Pointer(&wpid)))
	if uintptr(wpid) != focusPID {
		return 1
	}
	if r, _, _ := procIsWindowVisible.Call(hwnd); r == 0 {
		return 1
	}
	focusHandle = hwnd
	return 0
})

// focusWindowByPID 枚举顶层窗口，找到属于该进程的可见窗口并恢复/置前。
func focusWindowByPID(pid int) bool {
	if pid <= 0 {
		return false
	}
	focusMu.Lock()
	defer focusMu.Unlock()
	focusPID = uintptr(pid)
	focusHandle = 0
	procEnumWindows.Call(focusEnumCB, 0)
	h := focusHandle
	if h == 0 {
		return false
	}
	procShowWindow.Call(h, 9) // SW_RESTORE
	procSetForegroundWindow.Call(h)
	return true
}

// launchAppWindow 以独立应用窗口打开控制台页面。
// 返回的 *appWindow 为 nil 且 ok=true 表示已回落到系统默认浏览器（无法跟踪窗口生命周期）。
func launchAppWindow(url, dataDir string) (*appWindow, bool) {
	exe := findAppBrowser()
	if exe == "" {
		fallback := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		setLaunchWindow(fallback)
		if err := fallback.Start(); err != nil {
			log.Printf("打开默认浏览器失败：%v", err)
			return nil, false
		}
		return nil, true
	}
	// 使用独立的浏览器配置目录，与用户日常 Edge/Chrome 隔离。
	// 目录名升级为 gui-profile-v2：旧目录未禁用隐式登录，可能残留 Edge 账号与同步状态。
	profile := filepath.Join(dataDir, "gui-profile-v2")
	_ = os.RemoveAll(filepath.Join(dataDir, "gui-profile"))
	if err := os.MkdirAll(profile, 0o700); err != nil {
		log.Printf("创建 GUI 配置目录失败：%v", err)
	}
	args := appWindowArgs(url, profile)
	cmd := exec.Command(exe, args...)
	setLaunchWindow(cmd)
	if err := cmd.Start(); err != nil {
		log.Printf("启动应用窗口失败，回落默认浏览器：%v", err)
		fallback := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		setLaunchWindow(fallback)
		if err := fallback.Start(); err != nil {
			return nil, false
		}
		return nil, true
	}
	log.Printf("desktop window launched via %s (pid=%d)", filepath.Base(exe), cmd.Process.Pid)
	return &appWindow{cmd: cmd, pid: cmd.Process.Pid, started: time.Now(), running: true}, true
}
