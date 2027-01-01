package main

// directiveDocsEN 是 DirectiveDocs 的英文补全（按 name|kind 区分同名条目，如 method 同时是指令与匹配器）。
// 中文为默认语言，英文模式下前端优先展示 group_en / desc_en，缺省回退中文原文。
var directiveDocsEN = map[string][2]string{
	"handle|directive":                  {"Routing & grouping", "Mutually exclusive directive group; once matched, other groups are skipped"},
	"handle_path|directive":             {"Routing & grouping", "Like handle, but strips the matched path prefix automatically"},
	"route|directive":                   {"Routing & grouping", "Runs a group of directives in written order as one unit"},
	"handle_errors|directive":           {"Routing & grouping", "Fallback routes for custom error status codes"},
	"import|directive":                  {"Routing & grouping", "Includes a reusable snippet or an external file"},
	"rewrite|directive":                 {"Request rewriting", "Rewrites the request URI internally, invisible to clients"},
	"uri|directive":                     {"Request rewriting", "Fine-grained manipulation of URI path and query"},
	"method|directive":                  {"Request rewriting", "Rewrites the HTTP request method internally"},
	"try_files|directive":               {"Request rewriting", "Falls back in order based on file existence on disk"},
	"root|directive":                    {"Request rewriting", "Sets the site root directory path"},
	"request_header|directive":          {"Request rewriting", "Adds, removes or replaces request headers (placeholders allowed)"},
	"request_body|directive":            {"Request rewriting", "Reads, limits or rewrites the request body"},
	"vars|directive":                    {"Request rewriting", "Sets custom variables readable by later directives"},
	"map|directive":                     {"Request rewriting", "Maps one input value to one or more output values"},
	"header|directive":                  {"Response & content", "Sets, deletes or regex-replaces response headers"},
	"respond|directive":                 {"Response & content", "Returns a hard-coded response directly"},
	"redir|directive":                   {"Response & content", "Returns a 301/302/307/308 redirect"},
	"abort|directive":                   {"Response & content", "Aborts the current HTTP request immediately"},
	"error|directive":                   {"Response & content", "Triggers an error with the given status code"},
	"file_server|directive":             {"Response & content", "Production-grade static file server with a browsing UI"},
	"templates|directive":               {"Response & content", "Renders responses through templates (Markdown etc.)"},
	"encode|directive":                  {"Response & content", "Response compression with gzip and zstd"},
	"php_fastcgi|directive":             {"Response & content", "Serves PHP sites over FastCGI"},
	"fs|directive":                      {"Response & content", "Selects the virtual filesystem used for file I/O"},
	"reverse_proxy|directive":           {"Proxy & auth", "Core reverse proxy: load balancing, health checks, header rewriting"},
	"basic_auth|directive":              {"Proxy & auth", "HTTP Basic username/password authentication"},
	"forward_auth|directive":            {"Proxy & auth", "Delegates auth to external services like Authelia / Authentik"},
	"acme_server|directive":             {"Proxy & auth", "Built-in production ACME server for internal certificate issuance"},
	"tls|directive":                     {"TLS & listeners", "Custom certificates, TLS versions, ACME email and DNS challenge"},
	"bind|directive":                    {"TLS & listeners", "Sets a custom listen socket address"},
	"log|directive":                     {"Observability & metrics", "Enables access logging with output and JSON format"},
	"log_skip|directive":                {"Observability & metrics", "Skips access log entries for matching requests"},
	"log_append|directive":              {"Observability & metrics", "Appends fields such as request/response bodies to access logs"},
	"log_level|directive":               {"Observability & metrics", "Adjusts the level of individual access log entries by matcher"},
	"metrics|directive":                 {"Observability & metrics", "Exposes a Prometheus metrics endpoint"},
	"tracing|directive":                 {"Observability & metrics", "Exports OpenTelemetry traces"},
	"lb_policy|sub":                     {"reverse_proxy subdirectives", "Load balancing policy (round_robin / least_conn / cookie etc.)"},
	"health_uri|sub":                    {"reverse_proxy subdirectives", "Active health check path"},
	"health_port|sub":                   {"reverse_proxy subdirectives", "Active health check port"},
	"health_interval|sub":               {"reverse_proxy subdirectives", "Active health check interval"},
	"health_timeout|sub":                {"reverse_proxy subdirectives", "Active health check timeout"},
	"health_status|sub":                 {"reverse_proxy subdirectives", "Expected status code for active health checks"},
	"fail_duration|sub":                 {"reverse_proxy subdirectives", "Passive failure window"},
	"max_fails|sub":                     {"reverse_proxy subdirectives", "Failure threshold for passive circuit breaking"},
	"header_up|sub":                     {"reverse_proxy subdirectives", "Rewrites request headers sent to the upstream"},
	"header_down|sub":                   {"reverse_proxy subdirectives", "Rewrites response headers returned to the client"},
	"trusted_proxies|sub":               {"reverse_proxy subdirectives", "Trusted proxy CIDRs for correct X-Forwarded-* parsing"},
	"lb_retries|sub":                    {"reverse_proxy subdirectives", "Maximum retries when an upstream fails"},
	"lb_try_duration|sub":               {"reverse_proxy subdirectives", "How long to wait for an available upstream"},
	"lb_try_interval|sub":               {"reverse_proxy subdirectives", "Retry interval"},
	"flush_interval|sub":                {"reverse_proxy subdirectives", "Streaming flush interval (SSE / large downloads)"},
	"transport|sub":                     {"reverse_proxy subdirectives", "Custom transport (timeouts, TLS, DNS, keepalive)"},
	"to|sub":                            {"reverse_proxy subdirectives", "Upstream address list for the reverse proxy"},
	"output|sub":                        {"log subdirectives", "Log output target (file / stdout / stderr)"},
	"format|sub":                        {"log subdirectives", "Log format (json / console / filter)"},
	"roll_size|sub":                     {"log subdirectives", "Rotation size per file (e.g. 100MiB)"},
	"roll_keep|sub":                     {"log subdirectives", "Number of rotated files to keep"},
	"roll_at|sub":                       {"log subdirectives", "Rotate daily at a fixed time (HH:MM)"},
	"roll_keep_for|sub":                 {"log subdirectives", "Retention of rotated logs (e.g. 90d)"},
	"roll_uncompressed|sub":             {"log subdirectives", "Disables gzip compression of rotated logs"},
	"wrap|sub":                          {"log subdirectives", "Underlying encoder wrapped by a log filter"},
	"fields|sub":                        {"log subdirectives", "Log filter: field redaction rules"},
	"dns|sub":                           {"TLS & listeners", "DNS-01 challenge provider (requires an xcaddy plugin)"},
	"resolvers|sub":                     {"TLS & listeners", "Resolvers used for the DNS challenge (used with dns)"},
	"protocols|sub":                     {"TLS & listeners", "Allowed TLS protocol versions"},
	"client_auth|sub":                   {"TLS & listeners", "mTLS client certificate authentication"},
	"uri|sub":                           {"Proxy & auth", "External auth verification path"},
	"copy_headers|sub":                  {"Proxy & auth", "Copies user info headers returned by external auth"},
	"realm|sub":                         {"Proxy & auth", "Basic auth realm prompt"},
	"host|matcher":                      {"Request matchers", "Matches the Host header"},
	"path|matcher":                      {"Request matchers", "Matches the URI path (exact or wildcard)"},
	"path_regexp|matcher":               {"Request matchers", "Matches the path with an RE2 regular expression"},
	"method|matcher":                    {"Request matchers", "Matches the HTTP method (GET / POST …)"},
	"query|matcher":                     {"Request matchers", "Matches query string key/value pairs"},
	"header|matcher":                    {"Request matchers", "Matches request header fields with * wildcard"},
	"header_regexp|matcher":             {"Request matchers", "Matches request headers with a regular expression"},
	"file|matcher":                      {"Request matchers", "Checks whether the file for the URI exists on disk"},
	"client_ip|matcher":                 {"Request matchers", "Matches client IP / CIDR (with trusted_proxies)"},
	"remote_ip|matcher":                 {"Request matchers", "Matches the direct peer IP, supports private_ranges"},
	"protocol|matcher":                  {"Request matchers", "Matches the request protocol version"},
	"expression|matcher":                {"Request matchers", "Arbitrary boolean logic with CEL expressions"},
	"not|matcher":                       {"Request matchers", "Negates a single matcher or a group of matchers"},
	"email|global":                      {"Global options", "ACME account email (certificate expiry notices)"},
	"admin|global":                      {"Global options", "Admin API on/off, listen address and origin checks"},
	"auto_https|global":                 {"Global options", "Auto HTTPS switch and redirect policy"},
	"debug|global":                      {"Global options", "Raises the global log level to DEBUG"},
	"http_port|global":                  {"Global options", "HTTP port (for port-forwarding setups)"},
	"https_port|global":                 {"Global options", "HTTPS port (for port-forwarding setups)"},
	"default_bind|global":               {"Global options", "Default bind host interface"},
	"order|global":                      {"Global options", "Adjusts directive execution order"},
	"storage|global":                    {"Global options", "Storage backend module for certificates and state"},
	"persist_config|global":             {"Global options", "Whether to persist runtime config to disk"},
	"grace_period|global":               {"Global options", "Graceful shutdown wait time"},
	"shutdown_delay|global":             {"Global options", "Extra delay before exit"},
	"servers|global":                    {"Global options", "Server timeouts, keepalive, max_header_size etc."},
	"local_certs|global":                {"Global options", "Uses an internal self-signed CA instead of a public CA"},
	"skip_install_trust|global":         {"Global options", "Skips installing the internal CA into system trust stores"},
	"acme_ca|global":                    {"Global options", "Custom ACME CA directory URL"},
	"on_demand_tls|global":              {"Global options", "ask / permission controls for on-demand TLS"},
	"key_type|global":                   {"Global options", "Certificate key algorithm (P256 / Ed25519 etc.)"},
	"ocsp_stapling|global":              {"Global options", "OCSP stapling switch"},
	"metrics|global":                    {"Global options", "Enables global metrics with per-host labels"},
	"{env.VAR}|global":                  {"Placeholders", "Reads a process environment variable"},
	"{http.request.host}|global":        {"Placeholders", "Request Host placeholder"},
	"{http.request.uri.path}|global":    {"Placeholders", "Request path placeholder"},
	"{http.request.remote.host}|global": {"Placeholders", "Client IP placeholder"},
	"{upstream_hostport}|global":        {"Placeholders", "Upstream host:port placeholder"},
}

// directiveDocOut 是返回给前端的条目：在原始字段基础上附带可选英文文案。
type directiveDocOut struct {
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Group   string `json:"group"`
	Kind    string `json:"kind"`
	DescEN  string `json:"desc_en,omitempty"`
	GroupEN string `json:"group_en,omitempty"`
}

// LocalizedDirectiveDocs 返回附带英文文案的指令速查表。
func LocalizedDirectiveDocs() []directiveDocOut {
	out := make([]directiveDocOut, 0, len(DirectiveDocs))
	for _, d := range DirectiveDocs {
		item := directiveDocOut{Name: d.Name, Desc: d.Desc, Group: d.Group, Kind: d.Kind}
		if en, ok := directiveDocsEN[d.Name+"|"+d.Kind]; ok {
			item.GroupEN, item.DescEN = en[0], en[1]
		}
		out = append(out, item)
	}
	return out
}
