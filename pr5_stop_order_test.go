package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// PR5 #8/#6：强制兜底退出后 Stop 返回 nil；多 server 解析顺序稳定。
func TestStopReturnsNilAfterManagedProcessExited(t *testing.T) {
	srv, app := newTestAppServer(t, "http://127.0.0.1:1")
	done := make(chan struct{})
	close(done)
	app.caddy.mu.Lock()
	app.caddy.cmd = &exec.Cmd{Process: &os.Process{Pid: 12345}}
	app.caddy.waitDone = done
	app.caddy.mu.Unlock()
	// admin 不可达（/stop 返回连接错误），但托管子进程已退出 → 应视为停止成功
	if err := app.caddy.Stop(); err != nil {
		t.Fatalf("Stop should return nil after managed process exited, got %v", err)
	}
	// 未运行且不可达时仍报错
	app.caddy.mu.Lock()
	app.caddy.cmd = nil
	app.caddy.waitDone = nil
	app.caddy.mu.Unlock()
	if err := app.caddy.Stop(); err == nil {
		t.Fatal("Stop with no process should return error")
	}
	// 避免未使用变量
	_ = srv
}

func TestSitesFromConfigStableOrderAcrossServers(t *testing.T) {
	raw := json.RawMessage(`{"apps":{"http":{"servers":{
		"srv2":{"listen":[":8443"],"routes":[{"match":[{"host":["c.example.com"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8003"}]}]}]},
		"srv0":{"listen":[":443"],"routes":[{"match":[{"host":["b.example.com"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8002"}]}]}]},
		"srv1":{"listen":[":8080"],"routes":[{"match":[{"host":["a.example.com"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"127.0.0.1:8001"}]}]}]}
	}}}}`)
	for i := 0; i < 20; i++ {
		got, err := SitesFromConfig(raw)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 3 {
			t.Fatalf("sites=%d, want 3", len(got))
		}
		// 按域名排序：若存在端口变体，仅校验域名主序稳定
		d0, d1, d2 := got[0].Domain, got[1].Domain, got[2].Domain
		if !strings.HasPrefix(d0, "a.example.com") || !strings.HasPrefix(d1, "b.example.com") || !strings.HasPrefix(d2, "c.example.com") {
			t.Fatalf("unstable order: %s, %s, %s", d0, d1, d2)
		}
	}
}
