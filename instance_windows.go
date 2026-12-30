//go:build windows

package main

import (
	"log"
	"syscall"
	"unsafe"
)

const (
	errAlreadyExists = syscall.Errno(183) // ERROR_ALREADY_EXISTS
)

var procCreateMutexW = kernel32.NewProc("CreateMutexW")

// acquireInstanceLock 用命名互斥体实现整机单实例。
// 优先创建 Global 级互斥体以覆盖所有登录会话；当前账户没有创建全局对象的权限时退回 Local 级。
// 互斥体由内核持有，进程崩溃或被杀后自动释放，不会残留死锁。
func acquireInstanceLock(id string) (func(), bool) {
	var lastErr error
	for _, prefix := range []string{`Global\`, `Local\`} {
		name, err := syscall.UTF16PtrFromString(prefix + id)
		if err != nil {
			lastErr = err
			continue
		}
		h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
		if h == 0 {
			lastErr = callErr
			continue
		}
		if callErr == errAlreadyExists {
			_ = syscall.CloseHandle(syscall.Handle(h))
			return nil, false
		}
		handle := syscall.Handle(h)
		return func() { _ = syscall.CloseHandle(handle) }, true
	}
	// 极端情况下无法创建互斥体：宁可不锁也保证程序能启动，并记录日志。
	log.Printf("创建单实例互斥体失败，跳过互斥：%v", lastErr)
	return func() {}, true
}
