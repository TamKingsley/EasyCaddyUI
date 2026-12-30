//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

func setNoWindow(cmd *exec.Cmd) {
	// CREATE_NO_WINDOW：控制台子进程不创建控制台窗口；
	// HideWindow：GUI 子进程启动时也不闪现初始窗口。
	// 两者同时设置，确保 GUI 构建（-H=windowsgui）下点击任何按钮都不会闪黑框。
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
	}
}

// setLaunchWindow 用于需要显示自身窗口的 GUI 子进程（Edge / Chrome --app 应用窗口、
// rundll32 调起默认浏览器）：只设 CREATE_NO_WINDOW（对 GUI 子系统进程无副作用），
// 不设 HideWindow —— 否则 STARTF_USESHOWWINDOW=SW_HIDE 会把浏览器的第一个窗口隐藏，
// 表现为「程序启动了但看不到管理窗口」。
func setLaunchWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x08000000,
	}
}
