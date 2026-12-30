//go:build !windows

package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

func consoleWriter() io.Writer { return os.Stderr }

var silentFatal bool

func showFatal(msg string) {
	if !silentFatal {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func showInfo(title, msg string) {
	log.Printf("%s: %s", title, msg)
}

// confirmYesNo 在非 Windows 平台没有原生弹窗，默认允许继续。
func confirmYesNo(title, msg string) bool {
	log.Printf("%s: %s", title, msg)
	return true
}

func findAppBrowser() string {
	names := []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "chrome"}
	if runtime.GOOS == "darwin" {
		names = []string{"Google Chrome", "Microsoft Edge", "Chromium"}
		for _, n := range names {
			for _, base := range []string{"/Applications", filepath.Join(os.Getenv("HOME"), "Applications")} {
				p := filepath.Join(base, n+".app", "Contents", "MacOS", n)
				if st, err := os.Stat(p); err == nil && !st.IsDir() {
					return p
				}
			}
		}
		return ""
	}
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

func hasDisplay() bool {
	if runtime.GOOS == "darwin" {
		return true
	}
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

// appWindow 代表由面板托管的控制台窗口进程。
type appWindow struct {
	cmd     *exec.Cmd
	pid     int
	started time.Time
	mu      sync.Mutex
	running bool
}

func (w *appWindow) Wait() bool {
	if w == nil || w.cmd == nil {
		return false
	}
	_ = w.cmd.Wait()
	w.mu.Lock()
	w.running = false
	w.mu.Unlock()
	return true
}

func (w *appWindow) Running() bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.running
}

func (w *appWindow) Close() {
	if w == nil || w.cmd == nil || w.cmd.Process == nil {
		return
	}
	if w.Running() {
		_ = w.cmd.Process.Kill()
	}
}

func (w *appWindow) Focus() bool { return false }

// launchAppWindow 以 Chromium --app 无地址栏窗口打开面板；找不到浏览器则回落到默认浏览器。
func launchAppWindow(url, dataDir string) (*appWindow, bool) {
	if !hasDisplay() {
		log.Printf("no graphical display detected; running headless, open %s in a browser", url)
		return nil, false
	}
	openDefault := func() bool {
		var cmd *exec.Cmd
		if runtime.GOOS == "darwin" {
			cmd = exec.Command("open", url)
		} else {
			cmd = exec.Command("xdg-open", url)
		}
		if err := cmd.Start(); err != nil {
			log.Printf("open default browser failed: %v", err)
			return false
		}
		return true
	}
	exe := findAppBrowser()
	if exe == "" {
		return nil, openDefault()
	}
	profile := filepath.Join(dataDir, "gui-profile")
	_ = os.MkdirAll(profile, 0o700)
	args := []string{
		"--app=" + url,
		"--user-data-dir=" + profile,
		"--window-size=1320,860",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-background-mode",
	}
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		log.Printf("launch app window failed, fallback to browser: %v", err)
		return nil, openDefault()
	}
	log.Printf("desktop window launched via %s (pid=%d)", strings.TrimSpace(filepath.Base(exe)), cmd.Process.Pid)
	return &appWindow{cmd: cmd, pid: cmd.Process.Pid, started: time.Now(), running: true}, true
}
