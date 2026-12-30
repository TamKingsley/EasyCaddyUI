package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// instanceInfo 记录当前持有单实例锁的面板地址，供第二次启动时定位已有面板。
type instanceInfo struct {
	PID       int    `json:"pid"`
	URL       string `json:"url"`
	Addr      string `json:"addr"`
	DataDir   string `json:"data_dir"`
	NoGUI     bool   `json:"no_gui"`
	StartedAt string `json:"started_at"`
}

// instanceLockID 是系统级单实例锁的名称（Windows 命名互斥体 / Unix 文件锁）。
const instanceLockID = "EasyCaddyUI.SingleInstance"

func instanceInfoPath() string {
	dir, err := os.UserCacheDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "EasyCaddyUI", "instance.json")
}

func writeInstanceInfo(info instanceInfo) error {
	p := instanceInfoPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(info)
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func readInstanceInfo() (instanceInfo, bool) {
	var info instanceInfo
	b, err := os.ReadFile(instanceInfoPath())
	if err != nil {
		return info, false
	}
	if json.Unmarshal(b, &info) != nil || info.URL == "" {
		return info, false
	}
	return info, true
}

// removeInstanceInfo 只清理属于当前进程的状态文件，避免退出时误删新实例写入的信息。
func removeInstanceInfo(pid int) {
	if info, ok := readInstanceInfo(); ok && info.PID != 0 && info.PID != pid {
		return
	}
	_ = os.Remove(instanceInfoPath())
}

// acquireSingleInstance 获取整机单实例锁；返回 false 表示已有实例在运行。
func acquireSingleInstance() (func(), bool) {
	return acquireInstanceLock(instanceLockID)
}

func nowRFC3339() string {
	return time.Now().Format(time.RFC3339)
}
