package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// CertInfo 描述一张由 Caddy（CertMagic）托管的自动 HTTPS 证书。
type CertInfo struct {
	Domains   []string `json:"domains"`
	Primary   string   `json:"primary"`
	Issuer    string   `json:"issuer"`
	NotBefore string   `json:"not_before"`
	NotAfter  string   `json:"not_after"`
	DaysLeft  int      `json:"days_left"`
	AutoRenew bool     `json:"auto_renew"`
	LocalCA   bool     `json:"local_ca"`
	Expired   bool     `json:"expired"`
	File      string   `json:"file"` // 相对 storage 目录的路径
	certFile  string
}

// CertsResult 是 GET /api/certs 的返回结构。
type CertsResult struct {
	StorageDir  string     `json:"storage_dir"`
	StorageDirs []string   `json:"storage_dirs"`
	Items       []CertInfo `json:"items"`
	Missing     []string   `json:"missing"`
	UpdatedAt   string     `json:"updated_at"`
}

// caddyStorageDirs 返回可能存放 Caddy 证书/状态的目录（按优先级去重）。
func caddyStorageDirs(cfg *Config, settings Settings) []string {
	var dirs []string
	seen := map[string]bool{}
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			return
		}
		abs = filepath.Clean(abs)
		key := strings.ToLower(abs)
		if !seen[key] {
			seen[key] = true
			dirs = append(dirs, abs)
		}
	}
	if settings.StorageDir != "" {
		add(settings.StorageDir)
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		add(filepath.Join(xdg, "caddy"))
	}
	if cfg != nil && cfg.DataDir != "" {
		add(filepath.Join(cfg.DataDir, "caddy-data"))
	}
	switch runtime.GOOS {
	case "windows":
		if base, err := os.UserConfigDir(); err == nil {
			add(filepath.Join(base, "Caddy"))
		}
	case "darwin":
		if home, err := os.UserHomeDir(); err == nil {
			add(filepath.Join(home, "Library", "Application Support", "Caddy"))
		}
	default:
		if home, err := os.UserHomeDir(); err == nil {
			add(filepath.Join(home, ".local", "share", "caddy"))
		}
	}
	return dirs
}

func issuerLabel(cert *x509.Certificate) (label string, local bool) {
	org := strings.Join(cert.Issuer.Organization, " ")
	cn := cert.Issuer.CommonName
	joined := strings.ToLower(org + " " + cn)
	if strings.Contains(joined, "let's encrypt") || strings.Contains(joined, "letsencrypt") {
		if cn != "" && !strings.Contains(strings.ToLower(cn), "let") {
			return "Let's Encrypt " + cn, false
		}
		return "Let's Encrypt", false
	}
	if strings.Contains(joined, "caddy") || strings.Contains(joined, "smallstep") || strings.Contains(joined, "local ca") {
		return "Caddy Local CA", true
	}
	if org != "" && cn != "" && !strings.EqualFold(org, cn) {
		return org + " " + cn, false
	}
	if cn != "" {
		return cn, false
	}
	if org != "" {
		return org, false
	}
	return "Unknown", false
}

// ScanCerts 扫描 Caddy 存储目录下的证书文件并解析元数据。
func ScanCerts(cfg *Config, settings Settings, now time.Time) CertsResult {
	dirs := caddyStorageDirs(cfg, settings)
	res := CertsResult{
		StorageDirs: dirs,
		Items:       []CertInfo{},
		Missing:     []string{},
		UpdatedAt:   now.Format(time.RFC3339),
	}
	firstExisting := ""
	seenCert := map[string]bool{}
	for _, dir := range dirs {
		st, err := os.Stat(dir)
		if err != nil || !st.IsDir() {
			continue
		}
		if firstExisting == "" {
			firstExisting = dir
		}
		root := filepath.Join(dir, "certificates")
		if _, err := os.Stat(root); err != nil {
			// 用户可能直接填了 certificates 目录
			if filepath.Base(dir) == "certificates" {
				root = dir
			} else {
				continue
			}
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			name := d.Name()
			if !strings.HasSuffix(strings.ToLower(name), ".crt") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(dir, path)
			rel = filepath.ToSlash(rel)
			for {
				var block *pem.Block
				block, data = pem.Decode(data)
				if block == nil {
					break
				}
				if block.Type != "CERTIFICATE" {
					continue
				}
				cert, err := x509.ParseCertificate(block.Bytes)
				if err != nil || cert.IsCA {
					continue
				}
				key := strings.ToLower(cert.SerialNumber.String()) + "|" + cert.NotAfter.UTC().Format(time.RFC3339)
				if seenCert[key] {
					continue
				}
				seenCert[key] = true
				domains := append([]string(nil), cert.DNSNames...)
				if len(domains) == 0 && cert.Subject.CommonName != "" {
					domains = []string{cert.Subject.CommonName}
				}
				if len(domains) == 0 {
					continue
				}
				primary := domains[0]
				for _, dn := range domains {
					if !strings.HasPrefix(dn, "*.") && !strings.HasPrefix(dn, "*") {
						primary = dn
						break
					}
				}
				issuer, local := issuerLabel(cert)
				days := int(math.Floor(cert.NotAfter.Sub(now).Hours() / 24))
				info := CertInfo{
					Domains: domains, Primary: primary, Issuer: issuer,
					NotBefore: cert.NotBefore.Format("2006-01-02"), NotAfter: cert.NotAfter.Format("2006-01-02"),
					DaysLeft: days, AutoRenew: true, LocalCA: local, Expired: days < 0,
					File: rel, certFile: path,
				}
				res.Items = append(res.Items, info)
			}
			return nil
		})
	}
	res.StorageDir = firstExisting
	sort.Slice(res.Items, func(i, j int) bool {
		if res.Items[i].DaysLeft != res.Items[j].DaysLeft {
			return res.Items[i].DaysLeft < res.Items[j].DaysLeft
		}
		return res.Items[i].Primary < res.Items[j].Primary
	})
	return res
}

// hostWithoutPort 去掉站点地址里的可选端口（如 example.com:8443 → example.com），
// 便于证书域名匹配与导出文件名生成。
func hostWithoutPort(domain string) string {
	d := strings.TrimSpace(domain)
	if host, _, _, ok := splitSiteDomain(d); ok && host != "" {
		return host
	}
	return d
}

// certMatchesDomain 支持精确域名与泛域名匹配（*.example.com），自动忽略站点端口。
func certMatchesDomain(cert CertInfo, domain string) bool {
	domain = strings.ToLower(hostWithoutPort(domain))
	for _, dn := range cert.Domains {
		d := strings.ToLower(hostWithoutPort(dn))
		if d == domain {
			return true
		}
		if strings.HasPrefix(d, "*.") {
			suffix := d[1:] // ".example.com"
			if strings.HasSuffix(domain, suffix) && strings.Count(domain, ".") == strings.Count(suffix, ".") {
				return true
			}
		}
	}
	return false
}

// safeCertFileName 生成跨平台合法的证书导出文件名（Windows 禁止 : * ? " < > | 等字符）。
func safeCertFileName(domain string) string {
	name := hostWithoutPort(domain)
	repl := strings.NewReplacer(
		":", "_", "*", "_", "[", "", "]", "",
		"/", "_", "\\", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_",
	)
	name = strings.Trim(repl.Replace(name), "._")
	if name == "" {
		name = "certificate"
	}
	return name
}

// ExportCertPEM 返回匹配域名的证书 PEM（仅公钥证书链，不导出私钥）。
func ExportCertPEM(cfg *Config, settings Settings, domain string, now time.Time) ([]byte, error) {
	res := ScanCerts(cfg, settings, now)
	var out []byte
	added := map[string]bool{}
	for _, c := range res.Items {
		if certMatchesDomain(c, hostWithoutPort(domain)) && !added[c.certFile] {
			added[c.certFile] = true
			b, err := os.ReadFile(c.certFile)
			if err == nil {
				out = append(out, b...)
				if len(out) > 0 && out[len(out)-1] != '\n' {
					out = append(out, '\n')
				}
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("未找到 %s 的证书（Caddy 存储目录：%s）", domain, res.StorageDir)
	}
	return out, nil
}
