//go:build windows

package main

import (
	"log"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmNull          = 0x0000
	wmClose         = 0x0010
	wmDestroy       = 0x0002
	wmContextMenu   = 0x007B
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmApp           = 0x8000

	trayCallbackMsg = wmApp + 1
	trayIconID      = 1

	nimAdd    = 0x0
	nimModify = 0x1
	nimDelete = 0x2

	nifMessage = 0x1
	nifIcon    = 0x2
	nifTip     = 0x4
	nifInfo    = 0x10

	niifInfo = 0x1

	mfString    = 0x0
	mfSeparator = 0x800

	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100

	cmdOpenConsole = 1001
	cmdStartCaddy  = 1002
	cmdStopCaddy   = 1003
	cmdQuit        = 1004
)

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellNotify   = shell32.NewProc("Shell_NotifyIconW")
	procExtractIconEx = shell32.NewProc("ExtractIconExW")

	procGetMessageW      = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procLoadIconW        = user32.NewProc("LoadIconW")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procSetForegroundWin = user32.NewProc("SetForegroundWindow")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenuW      = user32.NewProc("AppendMenuW")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procRegisterWinMsg   = user32.NewProc("RegisterWindowMessageW")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

var (
	trayMsgTaskbarCreated uint32
	trayWndProcCB         = syscall.NewCallback(trayWndProc)
	activeTray            *trayController
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     syscall.Handle
	hIcon         syscall.Handle
	hCursor       syscall.Handle
	hbrBackground syscall.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       syscall.Handle
}

type winPoint struct {
	x int32
	y int32
}

type winMsg struct {
	hwnd     syscall.Handle
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       winPoint
	lPrivate uint32
}

// notifyIconDataW 对应 Windows NOTIFYICONDATAW（x64 下 976 字节）。
type notifyIconDataW struct {
	cbSize           uint32
	hWnd             syscall.Handle
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            syscall.Handle
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     syscall.Handle
}

type trayController struct {
	hwnd  syscall.Handle
	hIcon syscall.Handle
	hooks trayHooks
	done  chan struct{}
}

func copyUTF16(dst []uint16, s string) {
	for i := range dst {
		dst[i] = 0
	}
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		u = append(u, 0)
	}
	n := len(u)
	if n > len(dst) {
		n = len(dst)
	}
	copy(dst[:n], u[:n])
	dst[len(dst)-1] = 0
}

func loadTrayIcon() syscall.Handle {
	if exe, err := os.Executable(); err == nil {
		p, err2 := syscall.UTF16PtrFromString(exe)
		if err2 == nil {
			var large, small syscall.Handle
			n, _, _ := procExtractIconEx.Call(
				uintptr(unsafe.Pointer(p)), 0,
				uintptr(unsafe.Pointer(&large)), uintptr(unsafe.Pointer(&small)), 1)
			if n > 0 {
				if small != 0 {
					return small
				}
				if large != 0 {
					return large
				}
			}
		}
	}
	// IDI_APPLICATION = 32512
	h, _, _ := procLoadIconW.Call(0, 32512)
	return syscall.Handle(h)
}

func (t *trayController) baseNID(flags uint32) notifyIconDataW {
	nid := notifyIconDataW{
		hWnd:             t.hwnd,
		uID:              trayIconID,
		uFlags:           flags,
		uCallbackMessage: trayCallbackMsg,
		hIcon:            t.hIcon,
	}
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	return nid
}

func (t *trayController) notify(action uint32, nid *notifyIconDataW) bool {
	r, _, _ := procShellNotify.Call(uintptr(action), uintptr(unsafe.Pointer(nid)))
	return r != 0
}

func (t *trayController) addIcon(tip string) bool {
	nid := t.baseNID(nifMessage | nifIcon | nifTip)
	copyUTF16(nid.szTip[:], tip)
	return t.notify(nimAdd, &nid)
}

func (t *trayController) setTip(tip string) {
	if t == nil || t.hwnd == 0 {
		return
	}
	nid := t.baseNID(nifTip)
	copyUTF16(nid.szTip[:], tip)
	t.notify(nimModify, &nid)
}

func (t *trayController) balloon(title, msg string) {
	if t == nil || t.hwnd == 0 {
		return
	}
	nid := t.baseNID(nifInfo)
	copyUTF16(nid.szInfoTitle[:], title)
	copyUTF16(nid.szInfo[:], msg)
	nid.dwInfoFlags = niifInfo
	t.notify(nimModify, &nid)
}

func (t *trayController) removeIcon() {
	nid := t.baseNID(0)
	t.notify(nimDelete, &nid)
}

// showMenu 在鼠标位置弹出托盘菜单。
func (t *trayController) showMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	appendItem := func(id uintptr, text string) {
		u, _ := syscall.UTF16PtrFromString(text)
		procAppendMenuW.Call(menu, mfString, id, uintptr(unsafe.Pointer(u)))
	}
	running := false
	if t.hooks.Status != nil {
		running = t.hooks.Status()
	}
	appendItem(cmdOpenConsole, "打开控制台")
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	if running {
		appendItem(cmdStopCaddy, "停止 Caddy")
	} else {
		appendItem(cmdStartCaddy, "启动 Caddy")
	}
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	appendItem(cmdQuit, "退出 EasyCaddyUI")

	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWin.Call(uintptr(t.hwnd))
	cmd, _, _ := procTrackPopupMenu.Call(
		menu, tpmRightButton|tpmReturnCmd, uintptr(pt.x), uintptr(pt.y), 0, uintptr(t.hwnd), 0)
	procPostMessageW.Call(uintptr(t.hwnd), wmNull, 0, 0)
	if cmd == 0 {
		return
	}
	t.dispatch(uint32(cmd))
}

// dispatch 在后台 goroutine 执行菜单动作，避免阻塞托盘消息循环。
func (t *trayController) dispatch(cmd uint32) {
	switch cmd {
	case cmdOpenConsole:
		if t.hooks.OpenConsole != nil {
			go t.hooks.OpenConsole()
		}
	case cmdStartCaddy:
		if t.hooks.StartCaddy != nil {
			go t.hooks.StartCaddy()
		}
	case cmdStopCaddy:
		if t.hooks.StopCaddy != nil {
			go t.hooks.StopCaddy()
		}
	case cmdQuit:
		if t.hooks.Quit != nil {
			go t.hooks.Quit()
		}
	}
}

func trayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	t := activeTray
	if t != nil {
		if trayMsgTaskbarCreated != 0 && uint32(msg) == trayMsgTaskbarCreated {
			// 资源管理器重启后重新注册托盘图标。
			t.addIcon("EasyCaddyUI")
			return 0
		}
		switch uint32(msg) {
		case trayCallbackMsg:
			switch uint32(lParam) & 0xFFFF {
			case wmLButtonUp, wmLButtonDblClk:
				if t.hooks.OpenConsole != nil {
					go t.hooks.OpenConsole()
				}
			case wmRButtonUp, wmContextMenu:
				t.showMenu()
			}
			return 0
		case wmClose:
			procDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			procPostQuitMessage.Call(0)
			return 0
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func (t *trayController) initWindow() error {
	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("EasyCaddyUITrayWindow")
	title, _ := syscall.UTF16PtrFromString("EasyCaddyUI")
	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   trayWndProcCB,
		hInstance:     syscall.Handle(hInst),
		lpszClassName: className,
	}
	// 忽略注册失败（类已存在时继续创建窗口）。
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	const wsExToolWindow = 0x00000080
	hwnd, _, callErr := procCreateWindowExW.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0, 0, 0, hInst, 0)
	if hwnd == 0 {
		return callErr
	}
	t.hwnd = syscall.Handle(hwnd)
	t.hIcon = loadTrayIcon()

	name, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	r, _, _ := procRegisterWinMsg.Call(uintptr(unsafe.Pointer(name)))
	trayMsgTaskbarCreated = uint32(r)
	return nil
}

// startTray 在当前进程创建系统托盘图标并启动消息循环；失败返回 nil。
func startTray(hooks trayHooks) *trayController {
	t := &trayController{hooks: hooks, done: make(chan struct{})}
	ready := make(chan bool, 1)
	go func() {
		runtime.LockOSThread()
		if err := t.initWindow(); err != nil {
			log.Printf("系统托盘初始化失败：%v", err)
			ready <- false
			return
		}
		activeTray = t
		if t.addIcon("EasyCaddyUI") {
			log.Printf("托盘图标已添加")
		} else {
			log.Printf("托盘图标注册失败（Shell_NotifyIcon 返回 false）")
		}
		ready <- true
		var msg winMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
		t.removeIcon()
		activeTray = nil
		close(t.done)
	}()
	if !<-ready {
		return nil
	}
	return t
}

// stop 移除托盘图标并结束消息循环。
func (t *trayController) stop() {
	if t == nil || t.hwnd == 0 {
		return
	}
	procPostMessageW.Call(uintptr(t.hwnd), wmClose, 0, 0)
	select {
	case <-t.done:
	case <-time.After(1500 * time.Millisecond):
		log.Printf("等待托盘退出超时")
	}
}
