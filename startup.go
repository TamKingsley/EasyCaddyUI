package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var (
	// errPanelAlreadyRunning 表示目标端口上已经有一个 EasyCaddyUI 面板在运行。
	errPanelAlreadyRunning = errors.New("easycaddyui panel already running")
	// errUserCanceledStartup 表示端口被占用且用户选择不换端口启动。
	errUserCanceledStartup = errors.New("user canceled startup")
)

type panelProbe struct {
	UIVersion string `json:"uiVersion"`
	Desktop   bool   `json:"desktop"`
}

// probePanelAt 检查 addr 上监听的是否是 EasyCaddyUI 面板（读取公开的 /api/auth/status）。
// 返回 uiVersion 与是否命中。
func probePanelAt(addr string) (string, bool) {
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get("http://" + hostPortForURL(addr) + "/api/auth/status")
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", false
	}
	var p panelProbe
	if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&p) != nil {
		return "", false
	}
	ver := strings.TrimSpace(p.UIVersion)
	if ver == "" {
		return "", false
	}
	return ver, true
}

// isAddrInUse 兼容不同平台的「端口已被占用」错误文本与 errno。
func isAddrInUse(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.EADDRINUSE) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "only one usage") ||
		strings.Contains(msg, "address already in use") ||
		strings.Contains(msg, "eaddrinuse")
}

type listenOutcome struct {
	ln          net.Listener
	addr        string
	existingURL string
	version     string
}

// nextFreeListener 从 startPort+1 起最多尝试 50 个端口，返回第一个可用的监听器与端口。
func nextFreeListener(host string, startPort int) (net.Listener, int) {
	for p := startPort + 1; p <= startPort+50 && p <= 65535; p++ {
		if l, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(p))); err == nil {
			return l, p
		}
	}
	return nil, 0
}

// resolvePanelListener 为面板获取监听器：
//   - 端口空闲：直接返回；
//   - 端口上是已有 EasyCaddyUI 面板：返回 errPanelAlreadyRunning（不再抛出 bind 错误）；
//   - 端口被其它程序占用：GUI 模式询问是否改用下一个空闲端口，无界面模式直接报错。
func resolvePanelListener(addr string, noGUI bool, confirm func(title, msg string) bool, probe func(addr string) (string, bool)) (*listenOutcome, error) {
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		return &listenOutcome{ln: ln, addr: addr}, nil
	}
	if !isAddrInUse(err) {
		return nil, err
	}
	existingURL := "http://" + hostPortForURL(addr)
	if ver, ok := probe(addr); ok {
		return &listenOutcome{existingURL: existingURL, version: ver}, errPanelAlreadyRunning
	}
	if noGUI {
		return nil, fmt.Errorf("端口已被其它程序占用：%w", err)
	}
	host, portStr, splitErr := net.SplitHostPort(addr)
	startPort, convErr := strconv.Atoi(portStr)
	if splitErr != nil || convErr != nil || startPort <= 0 || startPort >= 65535 {
		return nil, fmt.Errorf("端口已被其它程序占用：%w", err)
	}
	nextLn, nextPort := nextFreeListener(host, startPort)
	if nextLn == nil {
		return nil, fmt.Errorf("面板端口 %d 起连续 50 个端口均被占用", startPort)
	}
	msg := fmt.Sprintf("端口 %s 已被其它程序占用。\n\n是否改用端口 %d 启动 EasyCaddyUI？\n选择「否」将退出。", portStr, nextPort)
	if confirm("EasyCaddyUI", msg) {
		return &listenOutcome{ln: nextLn, addr: net.JoinHostPort(host, strconv.Itoa(nextPort))}, nil
	}
	_ = nextLn.Close()
	return nil, errUserCanceledStartup
}
