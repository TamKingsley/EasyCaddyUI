package main

import (
	"os"
	"strings"
	"testing"
)

// PR8 #14：证书匹配/导出支持带端口站点，导出文件名不含 Windows 非法字符。
func TestCertPortMatchingAndSafeFileName(t *testing.T) {
	if hostWithoutPort("example.com:8443") != "example.com" || hostWithoutPort("[::1]:8443") != "::1" {
		t.Fatalf("hostWithoutPort wrong: %q %q", hostWithoutPort("example.com:8443"), hostWithoutPort("[::1]:8443"))
	}
	cert := CertInfo{Domains: []string{"app.example.com", "*.wild.example.com"}}
	if !certMatchesDomain(cert, "app.example.com:8443") {
		t.Fatal("port suffix should be ignored when matching cert domain")
	}
	if !certMatchesDomain(cert, "api.wild.example.com:9443") {
		t.Fatal("port suffix should be ignored for wildcard cert matching")
	}
	name := safeCertFileName("app.example.com:8443")
	if strings.ContainsAny(name, `:*?"<>|/\`) || name != "app.example.com" {
		t.Fatalf("unsafe cert file name: %q", name)
	}
	if n := safeCertFileName("*.wild.example.com:443"); strings.ContainsAny(n, `:*?"<>|/\`) || n == "" {
		t.Fatalf("unsafe wildcard cert file name: %q", n)
	}
	if n := safeCertFileName(""); n != "certificate" {
		t.Fatalf("empty domain filename = %q", n)
	}
}

// PR8：前端证书匹配同样忽略站点端口。
func TestFrontendCertPortGuard(t *testing.T) {
	appJS, err := os.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := string(appJS)
	want := "domain.replace(/^\\[([^\\]]+)\\](?::\\d+)?$/, '$1').replace(/^([^:\\[\\]]+):\\d+$/, '$1')"
	if !strings.Contains(app, want) {
		t.Fatalf("web/app.js missing cert port strip: %q", want)
	}
}
