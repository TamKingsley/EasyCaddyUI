package main

import (
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reBcrypt      = regexp.MustCompile(`^\$2[aby]\$\d{2}\$[./A-Za-z0-9]{53}$`)
	reDuration    = regexp.MustCompile(`^(\d+(ms|s|m|h))+$`)
	reKeepFor     = regexp.MustCompile(`^(\d+(h|d))+$`)
	reEmail       = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
	reHeaderName  = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
	reSafePath    = regexp.MustCompile(`^/[A-Za-z0-9._~!$&'()*+,;=:@%/?{}\-]*$`)
	reStripPrefix = regexp.MustCompile(`^/[A-Za-z0-9._~!$&'()*+,;=:@%\-]*$`)
	reRedirTo     = regexp.MustCompile(`^[A-Za-z0-9._~:/?#\[\]@!$&'()*+,;=%{}\-]+$`)
	reForAuth     = regexp.MustCompile(`^https?://[A-Za-z0-9._\-:\[\]/]+$`)
	reDNSProvider = regexp.MustCompile(`^[a-z0-9_]{1,48}$`)
	reCookie      = regexp.MustCompile(`^[A-Za-z0-9_\-]{1,32}$`)
	reRollAt      = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	reAuthUser    = regexp.MustCompile(`^[A-Za-z0-9._@\-]{1,64}$`)
	rePlaceholder = regexp.MustCompile(`\{[A-Za-z0-9_.>]+\}`)
)

// validateHeaderLine 校验形如 "X-Real-IP {remote_host}" 的头改写行，防注入。
func validateHeaderLine(line string) error {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	if len(line) > 320 || strings.ContainsAny(line, "\r\n\"`\\;") {
		return fmt.Errorf("头字段包含非法字符：%q", line)
	}
	// 占位符 {xxx} 允许；其余花括号拒绝，避免破坏 Caddyfile 块结构
	rest := rePlaceholder.ReplaceAllString(line, "")
	if strings.ContainsAny(rest, "{}") {
		return fmt.Errorf("头字段包含非法花括号：%q", line)
	}
	fields := strings.Fields(line)
	if len(fields) < 2 || !reHeaderName.MatchString(fields[0]) {
		return fmt.Errorf("头字段格式应为「名称 值」：%q", line)
	}
	return nil
}

func validateIPList(list []string, label string) error {
	if len(cleanItems(list)) > 32 {
		return fmt.Errorf("%s 数量过多", label)
	}
	for _, item := range cleanItems(list) {
		if strings.Contains(item, "/") {
			if _, _, err := net.ParseCIDR(item); err != nil {
				return fmt.Errorf("%s 不是合法 CIDR：%q", label, item)
			}
		} else if net.ParseIP(item) == nil {
			return fmt.Errorf("%s 不是合法 IP：%q", label, item)
		}
	}
	return nil
}

// ValidateSite 对用户输入做严格白名单校验，防止 Caddyfile 注入。
func ValidateSite(s Site) error {
	if !validSiteDomain(s.Domain) {
		return fmt.Errorf("站点地址格式不合法：%q（支持域名、泛域名、localhost 或 IP，可带端口）", s.Domain)
	}
	hasStatic := strings.TrimSpace(s.StaticRoot) != ""
	hasRedir := strings.TrimSpace(s.RedirTo) != ""
	if hasStatic && hasRedir {
		return fmt.Errorf("静态托管与整站重定向不能同时启用，请只保留一种站点模式")
	}
	if (hasStatic || hasRedir) && len(s.Upstreams) > 0 {
		return fmt.Errorf("静态托管或整站重定向站点不能同时填写上游地址，请清空上游后再保存")
	}
	if !hasStatic && !hasRedir {
		if len(s.Upstreams) == 0 || len(s.Upstreams) > 16 {
			return fmt.Errorf("上游地址数量需在 1~16 之间（静态托管或整站重定向站点可留空）")
		}
	}
	if len(s.Upstreams) > 16 {
		return fmt.Errorf("上游地址数量需在 1~16 之间")
	}
	for _, u := range s.Upstreams {
		if !reUpstream.MatchString(u) || strings.Contains(u, "..") {
			return fmt.Errorf("上游地址包含非法字符：%q", u)
		}
	}
	if s.LBPolicy != "" && !rePolicy.MatchString(s.LBPolicy) {
		return fmt.Errorf("不支持的负载均衡策略：%q", s.LBPolicy)
	}
	if s.LBPolicy == "header" || s.LBPolicy == "query" {
		if s.LBKey == "" || !reLBKey.MatchString(s.LBKey) {
			return fmt.Errorf("%s 负载均衡策略需要填写合法的请求头/查询参数名", s.LBPolicy)
		}
	}
	if len(s.LBWeights) > 0 {
		if s.LBPolicy != "weighted_round_robin" {
			return fmt.Errorf("上游权重仅适用于 weighted_round_robin 策略")
		}
		if len(s.LBWeights) != len(s.Upstreams) {
			return fmt.Errorf("加权轮询权重数量需与上游数量一致")
		}
		for _, w := range s.LBWeights {
			if w < 0 {
				return fmt.Errorf("加权轮询权重需为非负整数")
			}
		}
	}
	if s.HealthURI != "" && (!strings.HasPrefix(s.HealthURI, "/") || strings.ContainsAny(s.HealthURI, " \t\r\n\"{}")) {
		return fmt.Errorf("健康检查路径不合法")
	}
	if s.HealthIntv != "" && !reDuration.MatchString(s.HealthIntv) {
		return fmt.Errorf("健康检查间隔格式不合法（示例 10s）")
	}
	if s.HealthPort < 0 || s.HealthPort > 65535 {
		return fmt.Errorf("健康检查端口需在 1~65535 之间")
	}
	if s.FailDuration != "" && !reDuration.MatchString(s.FailDuration) {
		return fmt.Errorf("被动熔断窗口格式不合法（示例 30s）")
	}
	if s.MaxFails < 0 || s.MaxFails > 1000 {
		return fmt.Errorf("max_fails 需在 0~1000 之间")
	}
	for _, h := range s.HeaderUp {
		if err := validateHeaderLine(h); err != nil {
			return err
		}
	}
	for _, h := range s.HeaderDown {
		if err := validateHeaderLine(h); err != nil {
			return err
		}
	}
	for _, h := range s.Header {
		if err := validateHeaderLine(h); err != nil {
			return err
		}
	}
	if err := validateIPList(s.TrustedProxies, "可信代理"); err != nil {
		return err
	}
	if err := validateIPList(s.IPAllow, "IP 白名单"); err != nil {
		return err
	}
	if err := validateIPList(s.IPDeny, "IP 黑名单"); err != nil {
		return err
	}
	if s.LBRetries < 0 || s.LBRetries > 20 {
		return fmt.Errorf("失败重试次数需在 0~20 之间")
	}
	if s.LBTryDuration != "" && !reDuration.MatchString(s.LBTryDuration) {
		return fmt.Errorf("重试时长格式不合法（示例 5s）")
	}
	if s.StickyCookie != "" && !reCookie.MatchString(s.StickyCookie) {
		return fmt.Errorf("粘性会话 Cookie 名称只允许字母、数字、下划线和连字符")
	}
	if s.StripPrefix != "" {
		if !reStripPrefix.MatchString(s.StripPrefix) || strings.HasSuffix(s.StripPrefix, "/") {
			return fmt.Errorf("剥离路径前缀需形如 /api（以 / 开头、不能以 / 结尾、不能含空格）")
		}
	}
	if s.RewriteTo != "" && !reSafePath.MatchString(s.RewriteTo) {
		return fmt.Errorf("内部重写目标不合法（需以 / 开头）")
	}
	if s.TryFiles != "" && !reSafePath.MatchString(s.TryFiles) {
		return fmt.Errorf("try_files 回退目标不合法（需以 / 开头）")
	}
	if hasRedir {
		if len(s.RedirTo) > 512 || !reRedirTo.MatchString(s.RedirTo) ||
			!(strings.HasPrefix(s.RedirTo, "http://") || strings.HasPrefix(s.RedirTo, "https://") || strings.HasPrefix(s.RedirTo, "/")) {
			return fmt.Errorf("重定向目标不合法（需以 http(s):// 或 / 开头）")
		}
	}
	if s.RedirCode != 0 && s.RedirCode != 301 && s.RedirCode != 302 && s.RedirCode != 307 && s.RedirCode != 308 {
		return fmt.Errorf("重定向状态码只支持 301 / 302 / 307 / 308")
	}
	if hasStatic {
		root := strings.TrimSpace(s.StaticRoot)
		if len(root) > 300 || strings.ContainsAny(root, "\r\n\"`") {
			return fmt.Errorf("静态站点根目录不合法")
		}
	}
	if (s.BasicAuthUser != "") != (s.BasicAuthHash != "" || s.BasicAuthPass != "") {
		return fmt.Errorf("基础认证需要同时填写用户名和密码")
	}
	if s.BasicAuthUser != "" && !reAuthUser.MatchString(s.BasicAuthUser) {
		return fmt.Errorf("基础认证用户名只允许字母、数字、点、下划线、@ 和连字符")
	}
	if s.BasicAuthHash != "" && !reBcrypt.MatchString(s.BasicAuthHash) {
		return fmt.Errorf("基础认证密码哈希不是合法的 bcrypt 格式")
	}
	if s.BasicAuthPass != "" && len(s.BasicAuthPass) < 4 {
		return fmt.Errorf("基础认证密码至少 4 位")
	}
	if s.ForwardAuthURL != "" {
		if !reForAuth.MatchString(s.ForwardAuthURL) {
			return fmt.Errorf("外部认证地址需为 http(s):// 开头的 URL")
		}
		if s.ForwardAuthURI != "" && !reSafePath.MatchString(s.ForwardAuthURI) {
			return fmt.Errorf("外部认证校验路径需以 / 开头")
		}
	}
	if s.ACMEEmail != "" && !reEmail.MatchString(s.ACMEEmail) {
		return fmt.Errorf("ACME 邮箱格式不合法")
	}
	if s.TLSMode != "" && s.TLSMode != "auto" && s.TLSMode != "internal" && s.TLSMode != "custom" {
		return fmt.Errorf("不支持的证书方式：%q", s.TLSMode)
	}
	if s.TLSMinVersion != "" && s.TLSMinVersion != "1.2" && s.TLSMinVersion != "1.3" {
		return fmt.Errorf("TLS 最低版本只支持 1.2 或 1.3")
	}
	for _, p := range []struct{ v, label string }{
		{s.TLSCertFile, "证书文件"}, {s.TLSKeyFile, "私钥文件"},
	} {
		if p.v == "" {
			continue
		}
		if len(p.v) > 300 || strings.ContainsAny(p.v, "\r\n\"`{}") {
			return fmt.Errorf("%s路径不合法", p.label)
		}
	}
	if s.TLSMode == "custom" && s.HTTPS && (s.TLSCertFile == "" || s.TLSKeyFile == "") {
		return fmt.Errorf("自定义证书需要同时填写证书文件和私钥文件")
	}
	if s.ACMEDNS != "" && !reDNSProvider.MatchString(s.ACMEDNS) {
		return fmt.Errorf("DNS-01 提供商名称只允许小写字母、数字和下划线")
	}
	if s.TLSResolvers != "" {
		if s.ACMEDNS == "" {
			return fmt.Errorf("DNS 解析器需与 DNS-01 挑战同时启用")
		}
		if err := validateIPList(strings.Fields(s.TLSResolvers), "DNS 解析器"); err != nil {
			return err
		}
	}
	if s.LogRollAt != "" && !reRollAt.MatchString(s.LogRollAt) {
		return fmt.Errorf("日志轮转时间需为 HH:MM（如 00:00）")
	}
	if s.LogKeepFor != "" && !reKeepFor.MatchString(s.LogKeepFor) {
		return fmt.Errorf("日志保留时长格式不合法（示例 90d 或 2160h）")
	}
	return nil
}

// GenerateCaddyfile 将站点模型转成 Caddyfile 文本，交给 Caddy /adapt 生成权威 JSON。
func GenerateCaddyfile(sites []Site, dataDir string) (string, error) {
	return GenerateCaddyfileWithOptions(sites, dataDir, GlobalOptions{})
}

// GenerateCaddyfileWithOptions 在站点之外还支持面板管理的全局块选项。
func GenerateCaddyfileWithOptions(sites []Site, dataDir string, opt GlobalOptions) (string, error) {
	accessLog := filepath.ToSlash(filepath.Join(dataDir, "access.log"))
	var b strings.Builder
	if opt.MetricsPerHost {
		b.WriteString("{\n    metrics {\n        per_host\n    }\n}\n\n")
	}
	for _, s := range sites {
		s.Domain = canonicalSiteDomain(s.Domain)
		if err := ValidateSite(s); err != nil {
			return "", err
		}
		addr := s.Domain
		if !s.HTTPS {
			addr = "http://" + addr
		}
		fmt.Fprintf(&b, "%s {\n", addr)
		writeSiteBody(&b, s, accessLog)
		b.WriteString("}\n\n")
	}
	if strings.TrimSpace(b.String()) == "" {
		return "# 暂无站点\n", nil
	}
	return b.String(), nil
}

func writeSiteBody(b *strings.Builder, s Site, accessLog string) {
	const ind = "    "
	writeACL(b, s, ind)
	if strings.TrimSpace(s.StaticRoot) != "" {
		fmt.Fprintf(b, "%sroot * %q\n", ind, strings.TrimSpace(s.StaticRoot))
		if s.RewriteTo != "" {
			fmt.Fprintf(b, "%srewrite * %s\n", ind, s.RewriteTo)
		}
		if s.TryFiles != "" {
			fmt.Fprintf(b, "%stry_files {path} %s\n", ind, s.TryFiles)
		}
		b.WriteString(ind + "file_server\n")
	} else {
		if s.RewriteTo != "" {
			fmt.Fprintf(b, "%srewrite * %s\n", ind, s.RewriteTo)
		}
		if s.TryFiles != "" {
			fmt.Fprintf(b, "%stry_files {path} %s\n", ind, s.TryFiles)
		}
		if s.RedirTo != "" {
			code := s.RedirCode
			if code == 0 {
				code = 308
			}
			fmt.Fprintf(b, "%sredir * %s %d\n", ind, s.RedirTo, code)
		}
		if len(s.Upstreams) > 0 {
			if s.StripPrefix != "" {
				fmt.Fprintf(b, "%shandle_path %s/* {\n", ind, s.StripPrefix)
				writeReverseProxy(b, s, "        ")
				b.WriteString(ind + "}\n")
			} else {
				writeReverseProxy(b, s, ind)
			}
		}
	}
	for _, h := range s.Header {
		fmt.Fprintf(b, "%sheader %s\n", ind, strings.TrimSpace(h))
	}
	if s.BasicAuthUser != "" {
		fmt.Fprintf(b, "%sbasic_auth {\n        %s %s\n    }\n", ind, s.BasicAuthUser, s.BasicAuthHash)
	}
	if s.ForwardAuthURL != "" {
		uri := s.ForwardAuthURI
		if uri == "" {
			uri = "/oauth2/auth"
		}
		fmt.Fprintf(b, "%sforward_auth %s {\n        uri %s\n    }\n", ind, s.ForwardAuthURL, uri)
	}
	if s.HSTS && s.HTTPS {
		fmt.Fprintf(b, "%sheader Strict-Transport-Security \"max-age=31536000; includeSubDomains\"\n", ind)
	}
	writeTLS(b, s, ind)
	if s.Metrics {
		b.WriteString(ind + "metrics\n")
	}
	if s.Compress {
		b.WriteString(ind + "encode zstd gzip\n")
	}
	writeLogBlock(b, s, accessLog)
}

// writeACL 生成按客户端 IP / 网段放行与拦截的规则。
// 白名单非空时，未命中的访客一律 403；黑名单中的地址始终 403。
// 使用 handle 块而不是顶层 respond，因为 Caddy 会按指令顺序重排路由，
// 顶层 respond 排在 handle_path 之后，会被剥离前缀的站点绕过。
func writeACL(b *strings.Builder, s Site, ind string) {
	allow := cleanItems(s.IPAllow)
	deny := cleanItems(s.IPDeny)
	if len(deny) > 0 {
		fmt.Fprintf(b, "%s@acl_deny remote_ip %s\n", ind, strings.Join(deny, " "))
		fmt.Fprintf(b, "%shandle @acl_deny {\n%s    respond \"Forbidden\" 403\n%s}\n", ind, ind, ind)
	}
	if len(allow) > 0 {
		fmt.Fprintf(b, "%s@acl_not_allowed not remote_ip %s\n", ind, strings.Join(allow, " "))
		fmt.Fprintf(b, "%shandle @acl_not_allowed {\n%s    respond \"Forbidden\" 403\n%s}\n", ind, ind, ind)
	}
}

func writeReverseProxy(b *strings.Builder, s Site, ind string) {
	sub := ind + "    "
	fmt.Fprintf(b, "%sreverse_proxy %s {\n", ind, strings.Join(s.Upstreams, " "))
	if s.StickyCookie != "" {
		fmt.Fprintf(b, "%slb_policy cookie %s\n", sub, s.StickyCookie)
	} else if s.LBPolicy != "" && s.LBPolicy != "cookie" {
		switch s.LBPolicy {
		case "weighted_round_robin":
			weights := s.LBWeights
			if len(weights) != len(s.Upstreams) {
				weights = make([]int, len(s.Upstreams))
				for i := range weights {
					weights[i] = 1
				}
			}
			args := make([]string, len(weights))
			for i, w := range weights {
				args[i] = fmt.Sprint(w)
			}
			fmt.Fprintf(b, "%slb_policy weighted_round_robin %s\n", sub, strings.Join(args, " "))
		case "header", "query":
			if s.LBKey != "" {
				fmt.Fprintf(b, "%slb_policy %s %s\n", sub, s.LBPolicy, s.LBKey)
			}
		default:
			fmt.Fprintf(b, "%slb_policy %s\n", sub, s.LBPolicy)
		}
	}
	if s.HealthURI != "" {
		fmt.Fprintf(b, "%shealth_uri %s\n", sub, s.HealthURI)
		if s.HealthPort > 0 {
			fmt.Fprintf(b, "%shealth_port %d\n", sub, s.HealthPort)
		}
		intv := s.HealthIntv
		if intv == "" {
			intv = "10s"
		}
		fmt.Fprintf(b, "%shealth_interval %s\n", sub, intv)
	}
	if s.FailDuration != "" {
		fmt.Fprintf(b, "%sfail_duration %s\n", sub, s.FailDuration)
	}
	if s.MaxFails > 0 {
		fmt.Fprintf(b, "%smax_fails %d\n", sub, s.MaxFails)
	}
	for _, h := range s.HeaderUp {
		if h = strings.TrimSpace(h); h != "" {
			fmt.Fprintf(b, "%sheader_up %s\n", sub, h)
		}
	}
	for _, h := range s.HeaderDown {
		if h = strings.TrimSpace(h); h != "" {
			fmt.Fprintf(b, "%sheader_down %s\n", sub, h)
		}
	}
	if len(s.TrustedProxies) > 0 {
		items := make([]string, 0, len(s.TrustedProxies))
		for _, p := range s.TrustedProxies {
			if p = strings.TrimSpace(p); p != "" {
				items = append(items, p)
			}
		}
		if len(items) > 0 {
			fmt.Fprintf(b, "%strusted_proxies %s\n", sub, strings.Join(items, " "))
		}
	}
	if s.LBRetries > 0 {
		fmt.Fprintf(b, "%slb_retries %d\n", sub, s.LBRetries)
	}
	if s.LBTryDuration != "" {
		fmt.Fprintf(b, "%slb_try_duration %s\n", sub, s.LBTryDuration)
	}
	b.WriteString(ind + "}\n")
}

// tlsProtocolList 把「最低 TLS 版本」翻译成 Caddy protocols 列表。
func tlsProtocolList(min string) string {
	switch min {
	case "1.2":
		return "tls1.2 tls1.3"
	case "1.3":
		return "tls1.3"
	}
	return ""
}

// writeTLS 生成站点级 tls 指令：自动 ACME / 内部自签 internal / 自定义证书，
// 并可选叠加最低 TLS 版本。HTTP 站点不生成任何 tls 指令。
func writeTLS(b *strings.Builder, s Site, ind string) {
	if !s.HTTPS {
		return
	}
	protocols := tlsProtocolList(s.TLSMinVersion)
	switch s.TLSMode {
	case "internal":
		if protocols == "" {
			b.WriteString(ind + "tls internal\n")
			return
		}
		fmt.Fprintf(b, "%stls internal {\n        protocols %s\n    }\n", ind, protocols)
		return
	case "custom":
		if s.TLSCertFile == "" || s.TLSKeyFile == "" {
			return
		}
		if protocols == "" {
			fmt.Fprintf(b, "%stls %q %q\n", ind, s.TLSCertFile, s.TLSKeyFile)
			return
		}
		fmt.Fprintf(b, "%stls %q %q {\n        protocols %s\n    }\n", ind, s.TLSCertFile, s.TLSKeyFile, protocols)
		return
	}
	// 默认（"" / auto）：ACME 自动证书，可选邮箱、DNS-01 与协议版本。
	email := strings.TrimSpace(s.ACMEEmail)
	dns := strings.TrimSpace(s.ACMEDNS)
	if email == "" && dns == "" && protocols == "" {
		return
	}
	if dns == "" && protocols == "" {
		fmt.Fprintf(b, "%stls %s\n", ind, email)
		return
	}
	if email != "" {
		fmt.Fprintf(b, "%stls %s {\n", ind, email)
	} else {
		fmt.Fprintf(b, "%stls {\n", ind)
	}
	if dns != "" {
		fmt.Fprintf(b, "        dns %s\n", dns)
		if s.TLSResolvers != "" {
			fmt.Fprintf(b, "        resolvers %s\n", strings.Join(strings.Fields(s.TLSResolvers), " "))
		}
	}
	if protocols != "" {
		fmt.Fprintf(b, "        protocols %s\n", protocols)
	}
	b.WriteString("    }\n")
}

func writeLogBlock(b *strings.Builder, s Site, accessLog string) {
	path := accessLog
	if path == "" {
		path = "access.log"
	}
	fmt.Fprintf(b, "    log {\n        output file %q {\n            roll_size 100MiB\n            roll_keep 5\n", path)
	if s.LogRollAt != "" {
		fmt.Fprintf(b, "            roll_at %s\n", s.LogRollAt)
	}
	if s.LogKeepFor != "" {
		fmt.Fprintf(b, "            roll_keep_for %s\n", s.LogKeepFor)
	}
	if s.LogUncompressed {
		b.WriteString("            roll_uncompressed\n")
	}
	b.WriteString("        }\n")
	if s.LogIPMask {
		b.WriteString("        format filter {\n            wrap json\n            fields {\n                request>remote_ip ip_mask 16 32\n                request>client_ip ip_mask 16 32\n            }\n        }\n    }\n")
	} else {
		b.WriteString("        format json\n    }\n")
	}
}

// mergeAdvanced 用面板镜像补齐无法从 Caddy 原生 JSON 还原的高级字段。
func mergeAdvanced(dst *Site, src Site) {
	if dst.StripPrefix == "" {
		dst.StripPrefix = src.StripPrefix
	}
	if dst.RewriteTo == "" {
		dst.RewriteTo = src.RewriteTo
	}
	if dst.TryFiles == "" {
		dst.TryFiles = src.TryFiles
	}
	if dst.RedirTo == "" {
		dst.RedirTo = src.RedirTo
		dst.RedirCode = src.RedirCode
	}
	if dst.StaticRoot == "" {
		dst.StaticRoot = src.StaticRoot
	}
	if len(dst.Header) == 0 {
		dst.Header = src.Header
	}
	if dst.BasicAuthUser == "" {
		dst.BasicAuthUser = src.BasicAuthUser
		dst.BasicAuthHash = src.BasicAuthHash
	}
	if len(dst.IPAllow) == 0 {
		dst.IPAllow = src.IPAllow
	}
	if len(dst.IPDeny) == 0 {
		dst.IPDeny = src.IPDeny
	}
	if dst.ForwardAuthURL == "" {
		dst.ForwardAuthURL = src.ForwardAuthURL
		dst.ForwardAuthURI = src.ForwardAuthURI
	}
	if dst.ACMEEmail == "" {
		dst.ACMEEmail = src.ACMEEmail
	}
	if dst.TLSMode == "" {
		dst.TLSMode = src.TLSMode
	}
	if dst.TLSCertFile == "" {
		dst.TLSCertFile = src.TLSCertFile
	}
	if dst.TLSKeyFile == "" {
		dst.TLSKeyFile = src.TLSKeyFile
	}
	if dst.TLSMinVersion == "" {
		dst.TLSMinVersion = src.TLSMinVersion
	}
	if src.HSTS {
		dst.HSTS = true
		// HSTS 由专用开关生成，不重复显示在「响应头改写」里
		dst.HeaderDown = stripHeaderNamed(dst.HeaderDown, "Strict-Transport-Security")
	}
	if dst.ACMEDNS == "" {
		dst.ACMEDNS = src.ACMEDNS
	}
	if dst.TLSResolvers == "" {
		dst.TLSResolvers = src.TLSResolvers
	}
	if !dst.Metrics {
		dst.Metrics = src.Metrics
	}
	if !dst.LogIPMask {
		dst.LogIPMask = src.LogIPMask
	}
	if dst.LogRollAt == "" {
		dst.LogRollAt = src.LogRollAt
	}
	if dst.LogKeepFor == "" {
		dst.LogKeepFor = src.LogKeepFor
	}
	if !dst.LogUncompressed {
		dst.LogUncompressed = src.LogUncompressed
	}
	// 解析不到的可选开关（如仅由 UI 记忆的压缩）也从镜像补齐
	if len(dst.HeaderUp) == 0 {
		dst.HeaderUp = src.HeaderUp
	}
	if len(dst.HeaderDown) == 0 {
		dst.HeaderDown = src.HeaderDown
	}
	if len(dst.TrustedProxies) == 0 {
		dst.TrustedProxies = src.TrustedProxies
	}
	if dst.FailDuration == "" {
		dst.FailDuration = src.FailDuration
	}
	if dst.MaxFails == 0 {
		dst.MaxFails = src.MaxFails
	}
	if dst.LBRetries == 0 {
		dst.LBRetries = src.LBRetries
	}
	if dst.LBTryDuration == "" {
		dst.LBTryDuration = src.LBTryDuration
	}
	if dst.StickyCookie == "" {
		dst.StickyCookie = src.StickyCookie
	}
	if dst.HealthPort == 0 {
		dst.HealthPort = src.HealthPort
	}
}

// parsedSourceSite 保存从高级源码单个站点块中解析出的字段（限定在该站点块内，
// 避免多站点时 A 站删除的指令被 B 站同名指令误保留，也能跟上用户对指令值的修改）。
type parsedSourceSite struct {
	StripPrefix     string
	RewriteTo       string
	TryFiles        string
	Header          []string
	ForwardAuthURL  string
	ForwardAuthURI  string
	ACMEEmail       string
	ACMEDNS         string
	TLSResolvers    string
	TLSMode         string
	TLSCertFile     string
	TLSKeyFile      string
	TLSMinVersion   string
	HSTS            bool
	Metrics         bool
	LogIPMask       bool
	LogRollAt       string
	LogKeepFor      string
	LogUncompressed bool
}

func trimCaddyToken(s string) string {
	return strings.Trim(strings.TrimSpace(s), `"`)
}

// parseSourceSiteBlocks 按顶层花括号切分 Caddyfile，返回 域名 -> 站点块解析结果。
func parseSourceSiteBlocks(src string) map[string]parsedSourceSite {
	out := map[string]parsedSourceSite{}
	lines := strings.Split(src, "\n")
	depth := 0
	key := ""
	var blockLines []string
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if depth == 0 {
			if !strings.Contains(line, "{") {
				continue
			}
			i := strings.IndexByte(line, '{')
			header := strings.TrimSpace(line[:i])
			rest := strings.TrimSpace(line[i+1:])
			depth = 1
			key = ""
			blockLines = nil
			if header != "" {
				h := header
				h = strings.TrimPrefix(h, "http://")
				h = strings.TrimPrefix(h, "https://")
				key = strings.ToLower(trimCaddyToken(h))
			}
			if rest != "" {
				blockLines = append(blockLines, rest)
			}
			continue
		}
		blockLines = append(blockLines, line)
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth <= 0 {
			// blockLines 最后一行可能是 "}"，解析时会自动忽略/弹栈
			if key != "" {
				out[key] = parseSourceSiteBlock(blockLines)
			}
			key = ""
			blockLines = nil
			depth = 0
		}
	}
	return out
}

func parseSourceSiteBlock(lines []string) parsedSourceSite {
	var b parsedSourceSite
	stack := []string{}
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasPrefix(t, "}") {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		ctx := ""
		if len(stack) > 0 {
			ctx = stack[len(stack)-1]
		}
		switch ctx {
		case "forward_auth":
			if strings.HasPrefix(t, "uri ") {
				b.ForwardAuthURI = trimCaddyToken(strings.TrimPrefix(t, "uri "))
			}
		case "log":
			switch {
			case strings.Contains(t, "ip_mask"):
				b.LogIPMask = true
			case strings.HasPrefix(t, "roll_at "):
				b.LogRollAt = strings.TrimSpace(strings.TrimPrefix(t, "roll_at "))
			case strings.HasPrefix(t, "roll_keep_for "):
				b.LogKeepFor = strings.TrimSpace(strings.TrimPrefix(t, "roll_keep_for "))
			case strings.HasPrefix(t, "roll_uncompressed"):
				b.LogUncompressed = true
			}
		case "tls":
			switch {
			case strings.HasPrefix(t, "protocols "):
				p := strings.Fields(strings.TrimPrefix(t, "protocols "))
				if containsToken(p, "tls1.2") {
					b.TLSMinVersion = "1.2"
				} else if containsToken(p, "tls1.3") {
					b.TLSMinVersion = "1.3"
				}
			case strings.HasPrefix(t, "dns "):
				f := strings.Fields(strings.TrimPrefix(t, "dns "))
				if len(f) > 0 {
					b.ACMEDNS = trimCaddyToken(f[0])
				}
			case strings.HasPrefix(t, "resolvers "):
				b.TLSResolvers = strings.TrimSpace(strings.TrimPrefix(t, "resolvers "))
			}
		default:
			switch {
			case strings.HasPrefix(t, "handle_path "):
				f := strings.Fields(strings.TrimPrefix(t, "handle_path "))
				if len(f) > 0 {
					p := trimCaddyToken(f[0])
					p = strings.TrimSuffix(p, "/*")
					b.StripPrefix = p
				}
			case strings.HasPrefix(t, "rewrite "):
				f := strings.Fields(strings.TrimPrefix(t, "rewrite "))
				if len(f) >= 2 {
					b.RewriteTo = trimCaddyToken(f[len(f)-1])
				}
			case strings.HasPrefix(t, "try_files "):
				f := strings.Fields(strings.TrimPrefix(t, "try_files "))
				if len(f) >= 3 {
					b.TryFiles = strings.Join(f[2:], " ")
				}
			case strings.HasPrefix(t, "header "):
				rest := strings.TrimSpace(strings.TrimPrefix(t, "header "))
				if strings.HasPrefix(strings.ToLower(rest), "strict-transport-security") {
					b.HSTS = true
				} else if rest != "" {
					b.Header = append(b.Header, rest)
				}
			case strings.HasPrefix(t, "forward_auth "):
				f := strings.Fields(strings.TrimPrefix(t, "forward_auth "))
				if len(f) >= 1 {
					b.ForwardAuthURL = trimCaddyToken(f[0])
				}
			case t == "metrics" || strings.HasPrefix(t, "metrics "):
				b.Metrics = true
			case t == "tls" || strings.HasPrefix(t, "tls ") || strings.HasPrefix(t, "tls{"):
				rest := strings.TrimSpace(strings.TrimPrefix(t, "tls"))
				rest = strings.TrimSpace(strings.TrimSuffix(rest, "{"))
				f := strings.Fields(rest)
				if len(f) >= 1 {
					first := trimCaddyToken(f[0])
					switch {
					case first == "internal":
						b.TLSMode = "internal"
					case strings.Contains(first, "@"):
						b.ACMEEmail = first
					case len(f) >= 2:
						b.TLSMode = "custom"
						b.TLSCertFile = first
						b.TLSKeyFile = trimCaddyToken(f[1])
					}
				}
			}
		}
		// 进入子块时压栈：只对需要读取内部指令的上下文继续跟踪，
		// 其它嵌套块（handle_path / reverse_proxy / basic_auth 等）压入 ignore 防止内部行被误当作站点级指令。
		if strings.HasSuffix(t, "{") {
			push := "ignore"
			switch ctx {
			case "forward_auth", "log", "tls":
				push = ctx
			default:
				switch {
				case t == "log" || strings.HasPrefix(t, "log {"):
					push = "log"
				case strings.HasPrefix(t, "tls ") || t == "tls{":
					push = "tls"
				case strings.HasPrefix(t, "forward_auth "):
					push = "forward_auth"
				}
			}
			stack = append(stack, push)
		}
	}
	return b
}

func containsToken(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// MergeSitesWithSource 用于高级源码保存：从源码对应站点块解析未由 JSON 还原的字段，
// 源码里已删除或已修改的指令以源码为准，绝不再从旧镜像复活或覆盖。
func MergeSitesWithSource(live, mirror []Site, src string) []Site {
	if live == nil {
		live = []Site{}
	}
	blocks := parseSourceSiteBlocks(src)
	for i := range live {
		b, ok := blocks[strings.ToLower(live[i].Domain)]
		if !ok {
			continue
		}
		s := &live[i]
		s.StripPrefix = b.StripPrefix
		s.RewriteTo = b.RewriteTo
		s.TryFiles = b.TryFiles
		s.Header = append([]string(nil), b.Header...)
		s.ForwardAuthURL = b.ForwardAuthURL
		s.ForwardAuthURI = b.ForwardAuthURI
		s.ACMEEmail = b.ACMEEmail
		s.ACMEDNS = b.ACMEDNS
		s.TLSResolvers = b.TLSResolvers
		s.TLSMode = b.TLSMode
		s.TLSCertFile = b.TLSCertFile
		s.TLSKeyFile = b.TLSKeyFile
		s.TLSMinVersion = b.TLSMinVersion
		s.HSTS = b.HSTS
		if b.HSTS {
			s.HeaderDown = stripHeaderNamed(s.HeaderDown, "Strict-Transport-Security")
		}
		s.Metrics = s.Metrics || b.Metrics
		s.LogIPMask = b.LogIPMask
		s.LogRollAt = b.LogRollAt
		s.LogKeepFor = b.LogKeepFor
		s.LogUncompressed = b.LogUncompressed
	}
	_ = mirror
	return live
}

// stripHeaderNamed 从 "名称 值" 形式的行为表里移除指定响应头。
func stripHeaderNamed(lines []string, name string) []string {
	if len(lines) == 0 {
		return lines
	}
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		fields := strings.Fields(ln)
		if len(fields) > 0 && strings.EqualFold(fields[0], name) {
			continue
		}
		out = append(out, ln)
	}
	return out
}

// MergeSitesWithMirror 把实时配置解析结果与本地镜像合并：
// 实时配置决定域名 / 上游 / 策略等基础字段，镜像只补齐无法由 JSON 还原的高级字段。
func MergeSitesWithMirror(live, mirror []Site) []Site {
	if live == nil {
		live = []Site{}
	}
	byDomain := make(map[string]Site, len(mirror))
	for _, m := range mirror {
		byDomain[strings.ToLower(m.Domain)] = m
	}
	for i := range live {
		if m, ok := byDomain[strings.ToLower(live[i].Domain)]; ok {
			mergeAdvanced(&live[i], m)
			// 静态托管 / 整站重定向站点：上游可能只存在于镜像
			if len(live[i].Upstreams) == 0 && len(m.Upstreams) > 0 && live[i].StaticRoot == "" && live[i].RedirTo == "" {
				live[i].Upstreams = m.Upstreams
			}
		}
	}
	return live
}
