//go:build !windows

package main

// trayController 在非 Windows 平台不启用系统托盘。
type trayController struct{}

func startTray(hooks trayHooks) *trayController { return nil }

func (t *trayController) setTip(tip string)         {}
func (t *trayController) balloon(title, msg string) {}
func (t *trayController) stop()                     {}
