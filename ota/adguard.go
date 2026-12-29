package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type agQuery struct {
	Action, User, Pass, URL, Old, Name, Revision, Before string
	Enabled                                              bool
	Servers                                              []string
}
type agMap = map[string]any
type agSession struct {
	base string
	q    agQuery
}

func (a agSession) call(ctx context.Context, path string, in, out any) error {
	var body []byte
	method := "GET"
	if in != nil {
		body, _ = json.Marshal(in)
		method = "POST"
	}
	r, e := http.NewRequestWithContext(ctx, method, a.base+path, bytes.NewReader(body))
	if e != nil {
		return errors.New("请求参数不正确")
	}
	if a.q.User != "" || a.q.Pass != "" {
		r.SetBasicAuth(a.q.User, a.q.Pass)
	}
	if in != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	c := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 18 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := c.Do(r)
	if e != nil {
		return errors.New("无法连接红米上的 AdGuard Home 或请求超时，请重新读取核对")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 401, 403, 302:
		return errors.New("请核对 AdGuard Home 的用户名和密码")
	case 404, 405:
		return errors.New("此版本不支持该接口")
	case 429:
		return errors.New("请求过于频繁，请稍后再试")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New("AdGuard Home 拒绝请求，请核对配置并重新读取")
	}
	if out != nil && json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out) != nil {
		return errors.New("返回数据过大或格式不兼容")
	}
	return nil
}

type agFilter struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
	Count   int    `json:"rules_count"`
	Updated string `json:"last_updated"`
}
type agDNS struct {
	Servers   []string `json:"upstream_dns"`
	File      string   `json:"upstream_dns_file"`
	Bootstrap []string `json:"bootstrap_dns"`
}
type agStats struct {
	Queries int64              `json:"num_dns_queries"`
	Blocked int64              `json:"num_blocked_filtering"`
	Avg     float64            `json:"avg_processing_time"`
	Top     []map[string]int64 `json:"top_blocked_domains"`
}
type agEntry struct {
	Time, Client, Reason, Status string
	Question                     struct{ Name, Type string }
}

func agRevision(v any) string { b, _ := json.Marshal(v); return digest(b) }
func (a agSession) run(ctx context.Context) (any, error) {
	q := a.q
	stale := errors.New("配置已变化，请重新读取后再编辑")
	switch q.Action {
	case "stats":
		var s agStats
		e := a.call(ctx, "stats", nil, &s)
		if len(s.Top) > 5 {
			s.Top = s.Top[:5]
		}
		return s, e
	case "logs":
		path := "querylog?limit=30"
		if q.Before != "" {
			if _, e := time.Parse(time.RFC3339Nano, q.Before); e != nil {
				return nil, errors.New("日志时间无效")
			}
			path += "&older_than=" + url.QueryEscape(q.Before)
		}
		var result struct {
			Data   []agEntry
			Oldest string
		}
		e := a.call(ctx, path, nil, &result)
		if len(result.Data) > 30 {
			result.Data = result.Data[:30]
		}
		return result, e
	case "dns", "test", "save":
		var d agDNS
		if e := a.call(ctx, "dns_info", nil, &d); e != nil {
			return nil, e
		}
		if q.Action == "dns" {
			return agMap{"servers": d.Servers, "locked": d.File != "", "revision": agRevision(d)}, nil
		}
		if d.File != "" {
			return nil, errors.New("上游由外部文件管理，未修改")
		}
		if q.Revision != agRevision(d) {
			return nil, stale
		}
		if len(q.Servers) == 0 || len(q.Servers) > 32 {
			return nil, errors.New("请保留 1 至 32 条上游地址")
		}
		for _, s := range q.Servers {
			if strings.TrimSpace(s) == "" || len(s) > 2048 || strings.ContainsAny(s, "\x00\r\n") {
				return nil, errors.New("请每行填写一个上游")
			}
		}
		var tests map[string]string
		if e := a.call(ctx, "test_upstream_dns", agMap{"upstream_dns": q.Servers, "bootstrap_dns": d.Bootstrap}, &tests); e != nil {
			return nil, e
		}
		if len(tests) == 0 {
			return nil, errors.New("未返回测试结果，未保存")
		}
		for _, v := range tests {
			if !strings.EqualFold(v, "OK") {
				return nil, errors.New("有上游测试未通过，未保存。请核对地址及红米网络")
			}
		}
		if q.Action == "test" {
			return agMap{"ok": true}, nil
		}
		var check agDNS
		if a.call(ctx, "dns_info", nil, &check) != nil || agRevision(check) != q.Revision {
			return nil, stale
		}
		if e := a.call(ctx, "dns_config", agMap{"upstream_dns": q.Servers}, nil); e != nil {
			return nil, e
		}
		var after agDNS
		if a.call(ctx, "dns_info", nil, &after) != nil || agRevision(after.Servers) != agRevision(q.Servers) {
			return nil, errors.New("已提交，回读未确认，请重新读取上游")
		}
		return agMap{"servers": after.Servers, "revision": agRevision(after), "locked": after.File != ""}, nil
	case "filters", "add", "edit", "remove", "refresh":
		if q.Action == "refresh" {
			var result struct{ Updated int }
			e := a.call(ctx, "filtering/refresh", agMap{"whitelist": false}, &result)
			return result, e
		}
		var f struct {
			Filters  []agFilter
			Enabled  bool
			Interval int
		}
		if e := a.call(ctx, "filtering/status", nil, &f); e != nil {
			return nil, e
		}
		if q.Action == "filters" {
			return agMap{"filters": f.Filters, "enabled": f.Enabled, "interval": f.Interval, "revision": agRevision(f.Filters)}, nil
		}
		if q.Revision != agRevision(f.Filters) {
			return nil, stale
		}
		found := false
		for _, v := range f.Filters {
			if v.URL == q.Old {
				found = true
			}
			if v.URL == q.URL && (q.Action == "add" || q.Action == "edit" && q.URL != q.Old) {
				return nil, errors.New("此地址已在列表中")
			}
		}
		if q.Action != "add" && (!found || !(strings.HasPrefix(q.Old, "https://") || strings.HasPrefix(q.Old, "http://"))) {
			return nil, errors.New("请选择已有网络订阅")
		}
		if q.Action == "remove" {
			return agMap{"ok": true}, a.call(ctx, "filtering/remove_url", agMap{"url": q.Old, "whitelist": false}, nil)
		}
		if strings.TrimSpace(q.Name) == "" || len(q.Name) > 256 || ((q.Action == "add" || q.URL != q.Old) && !subURL(q.URL)) {
			return nil, errors.New("请填写名称和有效的 HTTPS 域名链接")
		}
		if q.Action == "add" {
			return agMap{"ok": true}, a.call(ctx, "filtering/add_url", agMap{"name": q.Name, "url": q.URL, "whitelist": false}, nil)
		}
		return agMap{"ok": true}, a.call(ctx, "filtering/set_url", agMap{"url": q.Old, "whitelist": false, "data": agMap{"name": q.Name, "url": q.URL, "enabled": q.Enabled}}, nil)
	}
	return nil, errors.New("不支持的操作")
}
func adguard(w http.ResponseWriter, r *http.Request) {
	enc := json.NewEncoder(w)
	var q agQuery
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if e != nil || json.Unmarshal(b, &q) != nil || len(q.User)+len(q.Pass) > 2048 || strings.Contains(q.User, ":") {
		enc.Encode(agMap{"error": "请求参数无效"})
		return
	}
	if !updateLock.TryLock() {
		enc.Encode(agMap{"error": "其他操作正在进行，请稍后重试"})
		return
	}
	defer updateLock.Unlock()
	if installing {
		enc.Encode(agMap{"error": "服务正在升级"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 52*time.Second)
	defer cancel()
	result, e := (agSession{"http://127.0.0.1:3000/control/", q}).run(ctx)
	if e != nil {
		result = agMap{"error": e.Error()}
	}
	enc.Encode(result)
}
