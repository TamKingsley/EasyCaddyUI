package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// PR7 #10/#13/#15：日志脱敏同时覆盖 client_ip；级别按状态码映射并读取轮转日志；P95 最近秩法。
func TestLogMaskCoversClientIP(t *testing.T) {
	cf, err := GenerateCaddyfile([]Site{{
		Domain: "a.example.com", Upstreams: []string{"127.0.0.1:8080"}, HTTPS: true, LogIPMask: true,
	}}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cf, "request>remote_ip ip_mask 16 32") || !strings.Contains(cf, "request>client_ip ip_mask 16 32") {
		t.Fatalf("log mask must cover both remote_ip and client_ip:\n%s", cf)
	}
}

func TestReadAccessLogTailLevelSemanticsAndRotation(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	line := func(ts time.Time, status int, host, uri string) string {
		b, _ := json.Marshal(map[string]any{
			"level": "info", "ts": float64(ts.UnixNano()) / 1e9, "msg": "handled request",
			"status": status, "duration": 0.01,
			"request": map[string]any{"host": host, "uri": uri, "method": "GET", "client_ip": "1.2.3.4", "remote_ip": "1.2.3.4"},
		})
		return string(b)
	}
	writeAccessLog(t, dir, []string{
		line(now.Add(-3*time.Minute), 200, "a.example.com", "/ok"),
		line(now.Add(-2*time.Minute), 404, "a.example.com", "/missing"),
		line(now.Add(-1*time.Minute), 500, "a.example.com", "/boom"),
	})
	all, total := ReadAccessLogTail(dir, 10, "", "")
	if total != 3 || len(all) != 3 {
		t.Fatalf("all: total=%d len=%d", total, len(all))
	}
	warn, _ := ReadAccessLogTail(dir, 10, "warn", "")
	if len(warn) != 2 {
		t.Fatalf("warn should include 4xx and 5xx, got %+v", warn)
	}
	for _, e := range warn {
		if e.Status < 400 {
			t.Fatalf("warn filter returned non-4xx/5xx entry: %+v", e)
		}
	}
	errs, _ := ReadAccessLogTail(dir, 10, "error", "")
	if len(errs) != 1 || errs[0].Status != 500 || errs[0].Level != "ERROR" {
		t.Fatalf("error filter wrong: %+v", errs)
	}
}

func TestPercentileNearestRank(t *testing.T) {
	vals := make([]float64, 20)
	for i := range vals {
		vals[i] = float64(i + 1) // 1..20
	}
	if got := percentileMS(vals, 0.95); got != 19000 {
		t.Fatalf("P95 of 1..20 = %v, want 19000 (19th element)", got)
	}
	if got := percentileMS(vals, 0.05); got != 1000 {
		t.Fatalf("P5 of 1..20 = %v, want 1000 (1st element)", got)
	}
	if got := percentileMS(vals, 1.0); got != 20000 {
		t.Fatalf("P100 = %v, want 20000", got)
	}
	small := []float64{4, 1, 3, 2}
	if got := percentileMS(small, 0.5); got != 2000 {
		t.Fatalf("P50 of 1..4 = %v, want 2000", got)
	}
}
