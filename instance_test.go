package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestInstanceInfoRoundTrip(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	t.Setenv("XDG_CACHE_HOME", base)

	if _, ok := readInstanceInfo(); ok {
		t.Fatal("expected no instance info initially")
	}
	want := instanceInfo{PID: 4242, URL: "http://127.0.0.1:8090", Addr: "127.0.0.1:8090", DataDir: "/tmp/data"}
	if err := writeInstanceInfo(want); err != nil {
		t.Fatalf("writeInstanceInfo: %v", err)
	}
	if wantPath := filepath.Join(base, "EasyCaddyUI", "instance.json"); filepath.Clean(instanceInfoPath()) != wantPath {
		t.Fatalf("instanceInfoPath = %s, want %s", instanceInfoPath(), wantPath)
	}
	got, ok := readInstanceInfo()
	if !ok || got.PID != want.PID || got.URL != want.URL || got.Addr != want.Addr {
		t.Fatalf("readInstanceInfo = %+v, ok=%v", got, ok)
	}
	// 其他进程退出时不得清理当前实例的状态文件。
	removeInstanceInfo(9999)
	if _, ok := readInstanceInfo(); !ok {
		t.Fatal("removeInstanceInfo removed another instance's info")
	}
	removeInstanceInfo(want.PID)
	if _, ok := readInstanceInfo(); ok {
		t.Fatal("removeInstanceInfo did not remove own info")
	}
}

func TestInstanceLockIsExclusiveAndReleases(t *testing.T) {
	id := fmt.Sprintf("EasyCaddyUI.Test.%d", os.Getpid())
	release, ok := acquireInstanceLock(id)
	if !ok {
		t.Fatal("first acquireInstanceLock should succeed")
	}
	if release2, ok2 := acquireInstanceLock(id); ok2 {
		release2()
		t.Fatal("second acquireInstanceLock should fail while first holds lock")
	}
	release()
	release, ok = acquireInstanceLock(id)
	if !ok {
		t.Fatal("acquireInstanceLock should succeed after release")
	}
	release()
}
