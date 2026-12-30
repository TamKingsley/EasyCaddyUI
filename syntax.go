package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// DirectiveDoc 是内置 Caddyfile 指令速查表条目（离线参考，供语法检查与文档面板使用）。
type DirectiveDoc struct {
	Name  string `json:"name"`
	Desc  string `json:"desc"`
	Group string `json:"group"`
	Kind  string `json:"kind"` // directive | sub | global | matcher
}

// DirectiveDocs 覆盖标准 Caddyfile 高频指令、反代子指令与全局选项。
var DirectiveDocs = []DirectiveDoc{
	// 路由与分组
	{"handle", "互斥指令组，命中后不再执行其他组", "路由与分组", "directive"},
	{"handle_path", "类似 handle，但自动剥离路径前缀", "路由与分组", "directive"},
	{"route", "把一组指令按书写顺序当单个单元执行", "路由与分组", "directive"},
	{"handle_errors", "自定义错误状态码的兜底路由", "路由与分组", "directive"},
	{"import", "引入可复用片段 (snippet) 或外部文件", "路由与分组", "directive"},
	// 请求改写
	{"rewrite", "内部重写请求 URI，客户端无感知", "请求改写", "directive"},
	{"uri", "细粒度操作 URI 路径与查询参数", "请求改写", "directive"},
	{"method", "内部修改 HTTP 请求方法", "请求改写", "directive"},
	{"try_files", "按磁盘文件是否存在依次回退", "请求改写", "directive"},
	{"root", "设置站点根目录路径", "请求改写", "directive"},
	{"request_header", "增删替换请求头（可用占位符）", "请求改写", "directive"},
	{"request_body", "读取、限制或改写请求体", "请求改写", "directive"},
	{"vars", "设置可在后续指令读取的自定义变量", "请求改写", "directive"},
	{"map", "把一个输入值映射为一个或多个输出值", "请求改写", "directive"},
	// 响应与内容
	{"header", "设置、删除、正则替换响应头", "响应与内容", "directive"},
	{"respond", "直接返回硬编码响应内容", "响应与内容", "directive"},
	{"redir", "返回 301/302/307/308 重定向", "响应与内容", "directive"},
	{"abort", "直接中止当前 HTTP 请求", "响应与内容", "directive"},
	{"error", "主动触发指定状态码错误", "响应与内容", "directive"},
	{"file_server", "生产级静态文件服务，含浏览界面", "响应与内容", "directive"},
	{"templates", "对响应执行模板渲染（Markdown 等）", "响应与内容", "directive"},
	{"encode", "响应压缩，支持 gzip 与 zstd", "响应与内容", "directive"},
	{"php_fastcgi", "通过 FastCGI 服务 PHP 站点", "响应与内容", "directive"},
	{"fs", "指定文件 I/O 使用的虚拟文件系统", "响应与内容", "directive"},
	// 代理与认证
	{"reverse_proxy", "核心反向代理：负载均衡、健康检查、头改写", "代理与认证", "directive"},
	{"basic_auth", "HTTP Basic 用户名密码认证", "代理与认证", "directive"},
	{"forward_auth", "把鉴权委托给 Authelia / Authentik 等外部服务", "代理与认证", "directive"},
	{"acme_server", "内置生产级 ACME 服务器，供内网自动签发证书", "代理与认证", "directive"},
	// TLS 与监听
	{"tls", "自定义证书、TLS 版本、ACME 邮箱与 DNS 挑战", "TLS 与监听", "directive"},
	{"bind", "自定义监听套接字地址", "TLS 与监听", "directive"},
	// 观测
	{"log", "开启访问日志，配置输出与 JSON 格式", "观测与指标", "directive"},
	{"log_skip", "按匹配器跳过指定请求的访问日志", "观测与指标", "directive"},
	{"log_append", "向访问日志追加请求 / 响应体等字段", "观测与指标", "directive"},
	{"log_level", "按匹配器调整单条访问日志级别", "观测与指标", "directive"},
	{"metrics", "暴露 Prometheus 指标端点", "观测与指标", "directive"},
	{"tracing", "接入 OpenTelemetry 链路追踪", "观测与指标", "directive"},
	// reverse_proxy 子指令
	{"lb_policy", "负载均衡策略（round_robin / least_conn / cookie 等）", "反代子指令", "sub"},
	{"health_uri", "主动健康检查路径", "反代子指令", "sub"},
	{"health_port", "主动健康检查端口", "反代子指令", "sub"},
	{"health_interval", "主动健康检查间隔", "反代子指令", "sub"},
	{"health_timeout", "主动健康检查超时", "反代子指令", "sub"},
	{"health_status", "主动健康检查期望状态码", "反代子指令", "sub"},
	{"fail_duration", "被动熔断窗口", "反代子指令", "sub"},
	{"max_fails", "被动熔断失败次数阈值", "反代子指令", "sub"},
	{"header_up", "改写发往上游的请求头", "反代子指令", "sub"},
	{"header_down", "改写返回客户端的响应头", "反代子指令", "sub"},
	{"trusted_proxies", "可信代理 CIDR，正确解析 X-Forwarded-*", "反代子指令", "sub"},
	{"lb_retries", "上游失败时最多重试次数", "反代子指令", "sub"},
	{"lb_try_duration", "等待可用上游的时长", "反代子指令", "sub"},
	{"lb_try_interval", "重试间隔", "反代子指令", "sub"},
	{"flush_interval", "流式刷新间隔（SSE / 大文件下载）", "反代子指令", "sub"},
	{"transport", "自定义传输层（超时、TLS、DNS、keepalive）", "反代子指令", "sub"},
	{"to", "反向代理的上游地址列表", "反代子指令", "sub"},
	// 日志子指令 / 过滤器
	{"output", "日志输出目标（file / stdout / stderr）", "日志子指令", "sub"},
	{"format", "日志格式（json / console / filter）", "日志子指令", "sub"},
	{"roll_size", "单文件轮转大小（如 100MiB）", "日志子指令", "sub"},
	{"roll_keep", "保留的历史轮转文件个数", "日志子指令", "sub"},
	{"roll_at", "每天固定时间点轮转（HH:MM）", "日志子指令", "sub"},
	{"roll_keep_for", "历史日志保留时长（如 90d）", "日志子指令", "sub"},
	{"roll_uncompressed", "关闭轮转日志的 gzip 压缩", "日志子指令", "sub"},
	{"wrap", "日志过滤器包装的底层编码器", "日志子指令", "sub"},
	{"fields", "日志过滤器：字段脱敏规则", "日志子指令", "sub"},
	// tls 子指令
	{"dns", "DNS-01 挑战提供商（需 xcaddy 插件）", "TLS 与监听", "sub"},
	{"resolvers", "DNS 挑战使用的解析器（需配合 dns）", "TLS 与监听", "sub"},
	{"protocols", "TLS 协议版本范围", "TLS 与监听", "sub"},
	{"client_auth", "mTLS 客户端证书认证", "TLS 与监听", "sub"},
	// basic_auth / forward_auth 子指令
	{"uri", "外部认证校验路径", "代理与认证", "sub"},
	{"copy_headers", "透传外部认证返回的用户信息头", "代理与认证", "sub"},
	{"realm", "Basic 认证提示域", "代理与认证", "sub"},
	// 匹配器
	{"host", "按 Host 请求头匹配域名", "请求匹配器", "matcher"},
	{"path", "按 URI 路径匹配（精确或通配符）", "请求匹配器", "matcher"},
	{"path_regexp", "按 RE2 正则匹配路径", "请求匹配器", "matcher"},
	{"method", "按 HTTP 方法（GET / POST …）匹配", "请求匹配器", "matcher"},
	{"query", "按查询字符串键值对匹配", "请求匹配器", "matcher"},
	{"header", "按请求头字段匹配，支持 * 通配", "请求匹配器", "matcher"},
	{"header_regexp", "按正则匹配请求头", "请求匹配器", "matcher"},
	{"file", "判断 URI 对应文件在磁盘上是否存在", "请求匹配器", "matcher"},
	{"client_ip", "按客户端 IP / CIDR 匹配（配合 trusted_proxies）", "请求匹配器", "matcher"},
	{"remote_ip", "按直连对端 IP 匹配，含 private_ranges", "请求匹配器", "matcher"},
	{"protocol", "按请求协议版本匹配", "请求匹配器", "matcher"},
	{"expression", "用 CEL 表达式做任意布尔逻辑组合", "请求匹配器", "matcher"},
	{"not", "对单个或一组匹配条件取反", "请求匹配器", "matcher"},
	// 全局选项
	{"email", "ACME 账户邮箱（证书到期提醒）", "全局选项", "global"},
	{"admin", "管理 API 开关、监听地址与来源校验", "全局选项", "global"},
	{"auto_https", "自动 HTTPS 开关与重定向策略", "全局选项", "global"},
	{"debug", "全局日志级别提升到 DEBUG", "全局选项", "global"},
	{"http_port", "HTTP 端口（端口转发场景）", "全局选项", "global"},
	{"https_port", "HTTPS 端口（端口转发场景）", "全局选项", "global"},
	{"default_bind", "默认绑定主机接口", "全局选项", "global"},
	{"order", "调整指令执行顺序", "全局选项", "global"},
	{"storage", "证书与状态的存储后端模块", "全局选项", "global"},
	{"persist_config", "是否持久化运行期配置到磁盘", "全局选项", "global"},
	{"grace_period", "优雅关闭等待时间", "全局选项", "global"},
	{"shutdown_delay", "退出前额外等待时间", "全局选项", "global"},
	{"servers", "服务器超时、keepalive、max_header_size 等", "全局选项", "global"},
	{"local_certs", "使用内部自签 CA 而非公共 CA", "全局选项", "global"},
	{"skip_install_trust", "跳过把内部 CA 安装到系统信任库", "全局选项", "global"},
	{"acme_ca", "自定义 ACME CA 目录地址", "全局选项", "global"},
	{"on_demand_tls", "按需 TLS 的 ask / permission 控制", "全局选项", "global"},
	{"key_type", "证书密钥算法（P256 / Ed25519 等）", "全局选项", "global"},
	{"ocsp_stapling", "OCSP 装订开关", "全局选项", "global"},
	{"metrics", "开启全局指标，按主机名拆分标签", "全局选项", "global"},
	// 占位符
	{"{env.VAR}", "读取进程环境变量", "占位符", "global"},
	{"{http.request.host}", "请求 Host 占位符", "占位符", "global"},
	{"{http.request.uri.path}", "请求路径占位符", "占位符", "global"},
	{"{http.request.remote.host}", "访客 IP 占位符", "占位符", "global"},
	{"{upstream_hostport}", "上游主机端口占位符", "占位符", "global"},
}

func buildDirectiveSets() (directives, subs, globals, matchers, all map[string]bool) {
	directives, subs, globals, matchers, all = map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, d := range DirectiveDocs {
		all[d.Name] = true
		switch d.Kind {
		case "directive":
			directives[d.Name] = true
		case "sub":
			subs[d.Name] = true
		case "matcher":
			matchers[d.Name] = true
		default:
			globals[d.Name] = true
		}
	}
	// 额外接受的子指令/标准指令（未在速查表中单独列出的低频项）
	for _, n := range []string{"acme_dns", "dns_challenge", "unhealthy_status", "unhealthy_latency", "unhealthy_request_count", "error_status", "prefix", "method", "max_header_size", "log_credentials", "trusted_proxies_strict"} {
		all[n] = true
		subs[n] = true
	}
	return
}

var (
	dirDirectives, dirSubs, dirGlobals, dirMatchers, dirAll = buildDirectiveSets()
)

// SyntaxIssue 描述静态检查发现的问题（行号从 1 开始）。
type SyntaxIssue struct {
	Line int    `json:"line"`
	Msg  string `json:"msg"`
}

// SyntaxResult 是 POST /api/config/check 的静态检查结果。
type SyntaxResult struct {
	OK         bool          `json:"ok"`
	Format     string        `json:"format"`
	Errors     []SyntaxIssue `json:"errors"`
	Warnings   []SyntaxIssue `json:"warnings"`
	Directives int           `json:"directives"`
	Lines      int           `json:"lines"`
}

// prefixCore 判断 token 是否可能是指令（排除路径、@匹配器、占位符、数字等）。
func looksLikeDirectiveName(tok string) bool {
	if tok == "" || strings.HasPrefix(tok, "@") || strings.HasPrefix(tok, "/") || strings.HasPrefix(tok, "{") ||
		strings.HasPrefix(tok, "$") || strings.HasPrefix(tok, "(") || strings.HasPrefix(tok, "[") || strings.HasPrefix(tok, "*") {
		return false
	}
	if strings.ContainsAny(tok, ":") || strings.Contains(tok, ".") || strings.Contains(tok, "=") {
		return false
	}
	return true
}

// CheckCaddyfileSyntax 对 Caddyfile 做离线静态检查：花括号 / 引号配对、顶层结构、指令拼写。
// 它不是 Caddy 的完整解析器，真实校验仍以 POST /adapt 为准。
func CheckCaddyfileSyntax(src string) SyntaxResult {
	res := SyntaxResult{Format: "caddyfile", Errors: []SyntaxIssue{}, Warnings: []SyntaxIssue{}}
	trimmed := strings.TrimSpace(src)
	res.Lines = strings.Count(src, "\n") + 1
	if trimmed == "" || strings.HasPrefix(trimmed, "#") && !strings.Contains(trimmed, "\n") {
		res.OK = true
		return res
	}
	if strings.HasPrefix(trimmed, "{") && json.Valid([]byte(trimmed)) {
		res.Format = "json"
		res.OK = true
		return res
	}

	type frame struct {
		line  int
		head  string // 块头第一个 token（site / reverse_proxy / tls / log ...）
		depth int
	}
	var stack []frame
	inBacktick := false
	for idx, rawLine := range strings.Split(src, "\n") {
		lineNo := idx + 1
		line := rawLine
		// 逐字符扫描：处理注释、引号、花括号
		inDouble := false
		clean := strings.Builder{}
		for i := 0; i < len(line); i++ {
			c := line[i]
			if inBacktick {
				if c == '`' {
					inBacktick = false
				}
				clean.WriteByte(c)
				continue
			}
			if inDouble {
				clean.WriteByte(c)
				if c == '\\' && i+1 < len(line) {
					i++
					clean.WriteByte(line[i])
					continue
				}
				if c == '"' {
					inDouble = false
				}
				continue
			}
			if c == '`' {
				inBacktick = true
				clean.WriteByte(c)
				continue
			}
			if c == '"' {
				inDouble = true
				clean.WriteByte(c)
				continue
			}
			if c == '#' {
				break
			}
			clean.WriteByte(c)
		}
		if inDouble {
			res.Errors = append(res.Errors, SyntaxIssue{Line: lineNo, Msg: "双引号未闭合"})
		}
		text := strings.TrimSpace(clean.String())
		if text == "" {
			continue
		}
		// 去掉末尾的 { 用于分析
		opens := strings.HasSuffix(text, "{")
		body := text
		if opens {
			body = strings.TrimSpace(strings.TrimSuffix(text, "{"))
		}
		// 处理以 } 开头的行（包括 "} else {"）
		if strings.HasPrefix(text, "}") {
			if len(stack) == 0 {
				res.Errors = append(res.Errors, SyntaxIssue{Line: lineNo, Msg: "多余的右花括号 }"})
				continue
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			rest := strings.TrimSpace(strings.TrimPrefix(text, "}"))
			if rest == "" {
				_ = top
				continue
			}
			if rest == "else {" || rest == "else" {
				if rest == "else" {
					res.Errors = append(res.Errors, SyntaxIssue{Line: lineNo, Msg: "else 后面缺少 {"})
				}
				stack = append(stack, top)
				continue
			}
			// 同一行还有内容：继续当普通行处理
			body = strings.TrimSuffix(rest, "{")
			body = strings.TrimSpace(body)
			opens = strings.HasSuffix(rest, "{")
		}
		if body == "" {
			if opens {
				stack = append(stack, frame{line: lineNo})
			}
			continue
		}
		fields := splitCaddyTokens(body)
		if len(fields) == 0 {
			if opens {
				stack = append(stack, frame{line: lineNo})
			}
			continue
		}
		first := fields[0]
		// 判断上下文
		parentHead := ""
		depth := len(stack)
		if depth > 0 {
			parentHead = stack[len(stack)-1].head
		}
		if depth == 0 {
			// 顶层：全局选项块 {、站点地址块、片段 (name) {、import
			if opens {
				stack = append(stack, frame{line: lineNo, head: "site"})
				continue
			}
			if first == "import" {
				continue
			}
			// 顶层裸全局选项（不带大括号，如 "email x@y.com"）也是合法的
			if dirGlobals[first] || first == "auto_https" || first == "admin" || first == "debug" {
				continue
			}
			res.Errors = append(res.Errors, SyntaxIssue{Line: lineNo, Msg: fmt.Sprintf("顶层配置应以站点地址开头并以 { 结束：%s", first)})
			continue
		}
		// 块内
		if strings.HasPrefix(first, "@") {
			// 命名匹配器定义 / 使用
			continue
		}
		if parentHead == "reverse_proxy" {
			if !dirSubs[first] && !dirDirectives[first] && !dirAll[first] {
				res.Warnings = append(res.Warnings, SyntaxIssue{Line: lineNo, Msg: fmt.Sprintf("reverse_proxy 内出现未知子指令 %q（可能是插件指令）", first)})
			} else {
				res.Directives++
			}
			if opens {
				stack = append(stack, frame{line: lineNo, head: "sub:" + first})
			}
			continue
		}
		if parentHead == "log" || parentHead == "sub:log" || parentHead == "format" || parentHead == "output" || parentHead == "sub:format" || parentHead == "sub:output" || parentHead == "sub:fields" || parentHead == "fields" {
			if opens {
				stack = append(stack, frame{line: lineNo, head: first})
			}
			continue
		}
		if parentHead == "tls" || parentHead == "sub:tls" || parentHead == "basic_auth" || parentHead == "sub:basic_auth" || parentHead == "forward_auth" || parentHead == "sub:forward_auth" {
			if opens {
				stack = append(stack, frame{line: lineNo, head: first})
			}
			continue
		}
		if parentHead == "site" || strings.HasPrefix(parentHead, "handle") || parentHead == "route" || parentHead == "sub:route" || parentHead == "handle_errors" {
			if !dirDirectives[first] && !dirAll[first] && !looksLikeDirectiveName(first) {
				// 路径样式等，不提示
			} else if !dirDirectives[first] && !dirAll[first] && looksLikeDirectiveName(first) {
				res.Warnings = append(res.Warnings, SyntaxIssue{Line: lineNo, Msg: fmt.Sprintf("未知指令 %q（可能是插件指令或拼写错误）", first)})
			} else {
				res.Directives++
			}
			if opens {
				stack = append(stack, frame{line: lineNo, head: first})
			}
			continue
		}
		if opens {
			stack = append(stack, frame{line: lineNo, head: first})
		}
	}
	if inBacktick {
		res.Errors = append(res.Errors, SyntaxIssue{Line: res.Lines, Msg: "反引号 ` 未闭合"})
	}
	for _, f := range stack {
		res.Errors = append(res.Errors, SyntaxIssue{Line: f.line, Msg: "花括号 { 未闭合"})
	}
	res.OK = len(res.Errors) == 0
	return res
}

// splitCaddyTokens 按空白拆分一行，保留引号与占位符整体（用于取首 token 与参数计数）。
func splitCaddyTokens(line string) []string {
	var out []string
	var cur strings.Builder
	inDouble := false
	inSingle := false
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '"' && !inSingle:
			inDouble = !inDouble
		case c == '\'' && !inDouble:
			inSingle = !inSingle
		case (c == ' ' || c == '\t') && !inDouble && !inSingle:
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}
