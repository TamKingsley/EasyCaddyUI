//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
)

// acquireInstanceLock 用文件锁实现单实例；进程退出后内核自动释放锁。
func acquireInstanceLock(id string) (func(), bool) {
	p := filepath.Join(os.TempDir(), id+".lock")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o666)
	if err != nil {
		// 锁文件可能由其他用户创建而当前用户只读：只读句柄同样可以加 flock。
		f, err = os.Open(p)
		if err != nil {
			return func() {}, true
		}
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, false
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}, true
}
