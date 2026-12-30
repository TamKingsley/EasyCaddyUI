//go:build windows

package main

import (
	"os/exec"
	"testing"
)

// GUI 构建（-H=windowsgui）没有控制台，子进程必须带 CREATE_NO_WINDOW，
// 否则每次 exec 都会在桌面上弹出一扇黑色控制台窗口。
func TestSetNoWindowCreatesNoConsole(t *testing.T) {
	cmd := exec.Command("cmd.exe", "/c", "exit 0")
	setNoWindow(cmd)
	if cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr must be set")
	}
	const createNoWindow = 0x08000000
	if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatalf("CreationFlags = %#x, want CREATE_NO_WINDOW", cmd.SysProcAttr.CreationFlags)
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("HideWindow must be true")
	}
}

// 启动 msedge --app 窗口时不能设 HideWindow，否则浏览器首个窗口会被 SW_HIDE 隐藏。
func TestSetLaunchWindowKeepsWindowVisible(t *testing.T) {
	cmd := exec.Command("msedge.exe", "--app=http://127.0.0.1:8090")
	setLaunchWindow(cmd)
	if cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr must be set")
	}
	const createNoWindow = 0x08000000
	if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatalf("CreationFlags = %#x, want CREATE_NO_WINDOW", cmd.SysProcAttr.CreationFlags)
	}
	if cmd.SysProcAttr.HideWindow {
		t.Fatal("HideWindow must be false for GUI window launchers (SW_HIDE would hide the app window)")
	}
}
