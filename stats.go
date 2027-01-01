package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// accessRecord 是 JSON access log 中一行访问记录的精简形式。
type accessRecord struct {
	TS       float64
	Status   int
	Duration float64 // 秒
	Size     int
	Host     string
	Path     string
	Method   string
	IP       string
	UA       string
	Level    string
	Msg      string
	Raw      string
	IsAccess bool
}

type rawAccessLine struct {
	Level    string   `json:"level"`
	TS       float64  `json:"ts"`
	Msg      string   `json:"msg"`
	Status   *int     `json:"status"`
	Duration *float64 `json:"duration"`
	Size     int      `json:"size"`
	Request  *struct {
		Host     string              `json:"host"`
		URI      string              `json:"uri"`
		Method   string              `json:"method"`
		RemoteIP string              `json:"remote_ip"`
		ClientIP string              `json:"client_ip"`
		Headers  map[string][]string `json:"headers"`
	} `json:"request"`
}

func parseAccessLine(line string) (accessRecord, bool) {
	line = strings.TrimSpace(line)
	if line == "" || !strings.HasPrefix(line, "{") {
		return accessRecord{}, false
	}
	var raw rawAccessLine
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		return accessRecord{}, false
	}
	rec := accessRecord{
		TS: raw.TS, Level: raw.Level, Msg: raw.Msg, Size: raw.Size,
		Raw: line, IsAccess: raw.Status != nil && raw.Request != nil,
	}
	if raw.Status != nil {
		rec.Status = *raw.Status
	}
	if raw.Duration != nil {
		rec.Duration = *raw.Duration
	}
	if raw.Request != nil {
		rec.Host = raw.Request.Host
		rec.Method = raw.Request.Method
		rec.IP = raw.Request.ClientIP
		if rec.IP == "" {
			rec.IP = raw.Request.RemoteIP
		}
		uri := raw.Request.URI
		if i := strings.IndexAny(uri, "?#"); i >= 0 {
			uri = uri[:i]
		}
		if uri == "" {
			uri = "/"
		}
		rec.Path = uri
		if ua := raw.Request.Headers["User-Agent"]; len(ua) > 0 {
			rec.UA = ua[0]
		}
	}
	return rec, true
}

// accessLogFiles 返回 data 目录下的访问日志（含轮转文件，按时间从旧到新）。
func accessLogFiles(dataDir string) []string {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if n == "access.log" || strings.HasPrefix(n, "access-") || strings.HasPrefix(n, "access.log.") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	// access.log 是最新写入的文件，放在最后。
	sort.SliceStable(names, func(i, j int) bool {
		if names[i] == "access.log" {
			return false
		}
		if names[j] == "access.log" {
			return true
		}
		return names[i] < names[j]
	})
	out := make([]string, 0, len(names))
	for _, n := range names {
		p := filepath.Join(dataDir, n)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 0 {
			out = append(out, p)
		}
	}
	return out
}

func openLogFile(p string) (io.ReadCloser, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(strings.ToLower(p), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			return nil, err
		}
		return &gzipReadCloser{gz: gz, f: f}, nil
	}
	return f, nil
}

type gzipReadCloser struct {
	gz *gzip.Reader
	f  *os.File
}

func (g *gzipReadCloser) Read(p []byte) (int, error) { return g.gz.Read(p) }
func (g *gzipReadCloser) Close() error {
	_ = g.gz.Close()
	return g.f.Close()
}

const maxCachedRecords = 300000

type accessCache struct {
	mu      sync.Mutex
	fp      string
	records []accessRecord
	files   []string
	scanned int
}

var logCache = &accessCache{}

func filesFingerprint(files []string) string {
	var b strings.Builder
	for _, p := range files {
		if st, err := os.Stat(p); err == nil {
			fmt.Fprintf(&b, "%s|%d|%d;", p, st.Size(), st.ModTime().UnixNano())
		}
	}
	return b.String()
}

func (c *accessCache) load(dataDir string) ([]accessRecord, []string, int) {
	files := accessLogFiles(dataDir)
	fp := filesFingerprint(files)
	c.mu.Lock()
	defer c.mu.Unlock()
	if fp == c.fp && c.records != nil {
		return c.records, c.files, c.scanned
	}
	var records []accessRecord
	scanned := 0
	for _, p := range files {
		rc, err := openLogFile(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(rc)
		sc.Buffer(make([]byte, 64*1024), 2*1024*1024)
		for sc.Scan() {
			scanned++
			if rec, ok := parseAccessLine(sc.Text()); ok {
				records = append(records, rec)
			}
		}
		rc.Close()
	}
	if len(records) > maxCachedRecords {
		records = records[len(records)-maxCachedRecords:]
	}
	c.fp, c.records, c.files, c.scanned = fp, records, files, scanned
	return c.records, c.files, c.scanned
}

// StatsBucket 是趋势图里的一个时间桶。
type StatsBucket struct {
	Label    string  `json:"label"`
	Requests int     `json:"requests"`
	Errors   int     `json:"errors"`
	P95MS    float64 `json:"p95_ms"`
}

type StatsSite struct {
	Host     string  `json:"host"`
	Requests int     `json:"requests"`
	Errors   int     `json:"errors"`
	P95MS    float64 `json:"p95_ms"`
	Share    float64 `json:"share"`
}

type StatsPath struct {
	Path     string  `json:"path"`
	Requests int     `json:"requests"`
	Errors   int     `json:"errors"`
	P95MS    float64 `json:"p95_ms"`
}

type StatsClass struct {
	Class string  `json:"class"`
	Count int     `json:"count"`
	Share float64 `json:"share"`
}

type StatsCode struct {
	Code  int `json:"code"`
	Count int `json:"count"`
}

// StatsResult 是 GET /api/stats 的返回结构。
type StatsResult struct {
	Range        string        `json:"range"`
	From         string        `json:"from"`
	To           string        `json:"to"`
	Total        int           `json:"total"`
	ErrorCount   int           `json:"error_count"`
	ErrorRate    float64       `json:"error_rate"`
	Status2xx    int           `json:"status_2xx"`
	Status3xx    int           `json:"status_3xx"`
	Status4xx    int           `json:"status_4xx"`
	Status5xx    int           `json:"status_5xx"`
	Status2xxPct float64       `json:"status_2xx_share"`
	P95MS        float64       `json:"p95_ms"`
	AvgMS        float64       `json:"avg_ms"`
	TotalBytes   int64         `json:"total_bytes"`
	Buckets      []StatsBucket `json:"buckets"`
	Classes      []StatsClass  `json:"classes"`
	TopPaths     []StatsPath   `json:"top_paths"`
	Sites        []StatsSite   `json:"sites"`
	StatusCodes  []StatsCode   `json:"status_codes"`
	LogFiles     int           `json:"log_files"`
	LogBytes     int64         `json:"log_bytes"`
	ScannedLines int           `json:"scanned_lines"`
	UpdatedAt    string        `json:"updated_at"`
}

func percentileMS(durations []float64, p float64) float64 {
	if len(durations) == 0 {
		return 0
	}
	cp := append([]float64(nil), durations...)
	sort.Float64s(cp)
	// 最近秩法：P(p) 取排序后第 ceil(n*p) 个元素（1-based），对应下标 ceil(n*p)-1。
	idx := int(math.Ceil(float64(len(cp))*p)) - 1
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	if idx < 0 {
		idx = 0
	}
	return cp[idx] * 1000
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}

// ComputeStats 按时间窗口聚合访问日志。range 支持 24h / 7d / 30d。
func ComputeStats(dataDir, rng string, now time.Time) StatsResult {
	if rng != "7d" && rng != "30d" {
		rng = "24h"
	}
	records, files, scanned := logCache.load(dataDir)
	loc := now.Location()

	type bucketMeta struct {
		start time.Time
		end   time.Time
		label string
	}
	var metas []bucketMeta
	var from time.Time
	switch rng {
	case "24h":
		startHour := now.Truncate(time.Hour)
		from = startHour.Add(-23 * time.Hour)
		for i := 0; i < 24; i++ {
			s := startHour.Add(time.Duration(i-23) * time.Hour)
			metas = append(metas, bucketMeta{start: s, end: s.Add(time.Hour), label: s.Format("15:04")})
		}
	case "7d":
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		from = today.AddDate(0, 0, -6)
		for i := 0; i < 7; i++ {
			s := from.AddDate(0, 0, i)
			metas = append(metas, bucketMeta{start: s, end: s.AddDate(0, 0, 1), label: s.Format("01-02")})
		}
	default: // 30d
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		from = today.AddDate(0, 0, -29)
		for i := 0; i < 30; i++ {
			s := from.AddDate(0, 0, i)
			metas = append(metas, bucketMeta{start: s, end: s.AddDate(0, 0, 1), label: s.Format("01-02")})
		}
	}
	end := now.Add(time.Minute)

	bucketDur := make([][]float64, len(metas))
	bucketReq := make([]int, len(metas))
	bucketErr := make([]int, len(metas))

	var total, c2, c3, c4, c5 int
	var totalBytes int64
	var allDur []float64
	var sumDur float64

	type siteAgg struct {
		req, err int
		dur      []float64
	}
	sites := map[string]*siteAgg{}
	type pathAgg struct {
		req, err int
		dur      []float64
	}
	paths := map[string]*pathAgg{}
	codes := map[int]int{}

	fromUnix := float64(from.Unix())
	endUnix := float64(end.Unix())

	for _, r := range records {
		if !r.IsAccess {
			continue
		}
		if r.TS < fromUnix || r.TS > endUnix {
			continue
		}
		ts := time.Unix(0, int64(r.TS*1e9)).In(loc)
		total++
		allDur = append(allDur, r.Duration)
		sumDur += r.Duration
		totalBytes += int64(r.Size)
		switch {
		case r.Status >= 200 && r.Status < 300:
			c2++
		case r.Status >= 300 && r.Status < 400:
			c3++
		case r.Status >= 400 && r.Status < 500:
			c4++
		case r.Status >= 500:
			c5++
		}
		codes[r.Status]++
		for i := range metas {
			if !ts.Before(metas[i].start) && ts.Before(metas[i].end) {
				bucketReq[i]++
				bucketDur[i] = append(bucketDur[i], r.Duration)
				if r.Status >= 500 {
					bucketErr[i]++
				}
				break
			}
		}
		host := r.Host
		if host == "" {
			host = "(unknown)"
		}
		sa := sites[host]
		if sa == nil {
			sa = &siteAgg{}
			sites[host] = sa
		}
		sa.req++
		sa.dur = append(sa.dur, r.Duration)
		if r.Status >= 500 {
			sa.err++
		}
		p := r.Path
		if len(p) > 80 {
			p = p[:80]
		}
		pa := paths[p]
		if pa == nil {
			pa = &pathAgg{}
			paths[p] = pa
		}
		pa.req++
		pa.dur = append(pa.dur, r.Duration)
		if r.Status >= 500 {
			pa.err++
		}
	}

	res := StatsResult{
		Range: rng, From: from.Format(time.RFC3339), To: end.Format(time.RFC3339),
		Total: total, ErrorCount: c5,
		Status2xx: c2, Status3xx: c3, Status4xx: c4, Status5xx: c5,
		P95MS:      round2(percentileMS(allDur, 0.95)),
		TotalBytes: totalBytes, LogFiles: len(files),
		ScannedLines: scanned, UpdatedAt: now.Format(time.RFC3339),
	}
	if total > 0 {
		res.ErrorRate = round2(float64(c5) / float64(total) * 100)
		res.Status2xxPct = round2(float64(c2) / float64(total) * 100)
		res.AvgMS = round2(sumDur / float64(total) * 1000)
	}
	for _, f := range files {
		if st, err := os.Stat(f); err == nil {
			res.LogBytes += st.Size()
		}
	}

	res.Buckets = make([]StatsBucket, 0, len(metas))
	for i, m := range metas {
		res.Buckets = append(res.Buckets, StatsBucket{
			Label: m.label, Requests: bucketReq[i], Errors: bucketErr[i],
			P95MS: round2(percentileMS(bucketDur[i], 0.95)),
		})
	}
	res.Classes = []StatsClass{
		{Class: "2xx", Count: c2},
		{Class: "3xx", Count: c3},
		{Class: "4xx", Count: c4},
		{Class: "5xx", Count: c5},
	}
	for i := range res.Classes {
		if total > 0 {
			res.Classes[i].Share = round2(float64(res.Classes[i].Count) / float64(total) * 100)
		}
	}
	res.TopPaths = make([]StatsPath, 0, len(paths))
	for p, a := range paths {
		res.TopPaths = append(res.TopPaths, StatsPath{Path: p, Requests: a.req, Errors: a.err, P95MS: round2(percentileMS(a.dur, 0.95))})
	}
	sort.Slice(res.TopPaths, func(i, j int) bool {
		if res.TopPaths[i].Requests != res.TopPaths[j].Requests {
			return res.TopPaths[i].Requests > res.TopPaths[j].Requests
		}
		return res.TopPaths[i].Path < res.TopPaths[j].Path
	})
	if len(res.TopPaths) > 10 {
		res.TopPaths = res.TopPaths[:10]
	}
	res.Sites = make([]StatsSite, 0, len(sites))
	for h, a := range sites {
		share := 0.0
		if total > 0 {
			share = round2(float64(a.req) / float64(total) * 100)
		}
		res.Sites = append(res.Sites, StatsSite{Host: h, Requests: a.req, Errors: a.err, P95MS: round2(percentileMS(a.dur, 0.95)), Share: share})
	}
	sort.Slice(res.Sites, func(i, j int) bool {
		if res.Sites[i].Requests != res.Sites[j].Requests {
			return res.Sites[i].Requests > res.Sites[j].Requests
		}
		return res.Sites[i].Host < res.Sites[j].Host
	})
	res.StatusCodes = make([]StatsCode, 0, len(codes))
	for c, n := range codes {
		res.StatusCodes = append(res.StatusCodes, StatsCode{Code: c, Count: n})
	}
	sort.Slice(res.StatusCodes, func(i, j int) bool {
		if res.StatusCodes[i].Count != res.StatusCodes[j].Count {
			return res.StatusCodes[i].Count > res.StatusCodes[j].Count
		}
		return res.StatusCodes[i].Code < res.StatusCodes[j].Code
	})
	if len(res.StatusCodes) > 10 {
		res.StatusCodes = res.StatusCodes[:10]
	}
	return res
}

// AccessLogEntry 是日志查看接口返回的单条记录。
type AccessLogEntry struct {
	Time       string  `json:"time"`
	TS         float64 `json:"ts"`
	Level      string  `json:"level"`
	Msg        string  `json:"msg"`
	Status     int     `json:"status,omitempty"`
	Method     string  `json:"method,omitempty"`
	Host       string  `json:"host,omitempty"`
	URI        string  `json:"uri,omitempty"`
	ClientIP   string  `json:"client_ip,omitempty"`
	DurationMS float64 `json:"duration_ms,omitempty"`
	Size       int     `json:"size,omitempty"`
	Raw        string  `json:"raw,omitempty"`
}

// effectiveLogLevel 返回日志记录用于筛选/展示的级别。
// Caddy access log 的 level 固定为 info，因此访问日志按状态码映射：
// 5xx → error，4xx → warn，其余 → info；非访问日志行沿用原始 level。
func effectiveLogLevel(rec accessRecord) string {
	if rec.IsAccess {
		switch {
		case rec.Status >= 500:
			return "ERROR"
		case rec.Status >= 400:
			return "WARN"
		default:
			return "INFO"
		}
	}
	lv := strings.ToUpper(strings.TrimSpace(rec.Level))
	if lv == "" {
		return "INFO"
	}
	return lv
}

func logLevelRank(lv string) int {
	switch strings.ToLower(strings.TrimSpace(lv)) {
	case "debug":
		return 0
	case "info":
		return 1
	case "warn", "warning":
		return 2
	case "error":
		return 3
	case "fatal", "panic":
		return 4
	}
	return 1
}

// ReadAccessLogTail 读取访问日志（含轮转文件）最近若干条，支持按最低级别和关键字过滤。
// 复用 stats 的日志缓存（按文件指纹判断是否失效），避免前端轮询时反复全量扫描大日志。
func ReadAccessLogTail(dataDir string, limit int, level, query string) ([]AccessLogEntry, int) {
	if limit <= 0 || limit > 5000 {
		limit = 200
	}
	out := []AccessLogEntry{}
	records, files, scanned := logCache.load(dataDir)
	if len(files) == 0 {
		return out, 0
	}
	level = strings.ToLower(strings.TrimSpace(level))
	query = strings.ToLower(strings.TrimSpace(query))
	minRank := 0
	useLevel := level != "" && level != "all"
	if useLevel {
		minRank = logLevelRank(level)
	}
	for _, rec := range records {
		line := rec.Raw
		if query != "" && !strings.Contains(strings.ToLower(line), query) {
			continue
		}
		lv := effectiveLogLevel(rec)
		if useLevel && logLevelRank(lv) < minRank {
			continue
		}
		e := AccessLogEntry{
			Level: lv, Msg: rec.Msg, Status: rec.Status, Method: rec.Method,
			Host: rec.Host, ClientIP: rec.IP, Size: rec.Size, TS: rec.TS,
			DurationMS: round2(rec.Duration * 1000),
		}
		if rec.TS > 0 {
			e.Time = time.Unix(0, int64(rec.TS*1e9)).Format("2006-01-02 15:04:05")
		}
		if rec.IsAccess {
			if uri := extractURI(line); uri != "" {
				e.URI = uri
			}
		} else {
			// 非访问日志行保留原文，便于排障
			e.Raw = truncateStr(rec.Raw, 600)
		}
		out = append(out, e)
	}
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, scanned
}

func extractURI(rawLine string) string {
	var probe struct {
		Request *struct {
			URI string `json:"uri"`
		} `json:"request"`
	}
	if json.Unmarshal([]byte(rawLine), &probe) == nil && probe.Request != nil {
		return probe.Request.URI
	}
	return ""
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// accessLogPath 返回当前面板约定的访问日志主文件路径。
func accessLogPath(dataDir string) string {
	return filepath.Join(dataDir, "access.log")
}

// FormatBytes 把字节数格式化成可读字符串（前端也自行格式化，这里用于导出/日志）。
func FormatBytes(n int64) string {
	if n < 1024 {
		return strconv.FormatInt(n, 10) + " B"
	}
	units := []string{"KB", "MB", "GB", "TB"}
	v := float64(n)
	for _, u := range units {
		v /= 1024
		if v < 1024 {
			return strconv.FormatFloat(v, 'f', 1, 64) + " " + u
		}
	}
	return strconv.FormatFloat(v, 'f', 1, 64) + " PB"
}
