package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Only an existing root-owned Clash instance under /data/adb can select a path.
// Never accept a configuration path, controller address or YAML from a client.
func activeConfig() string {
	var ids []string
	for _, name := range []string{"clash", "mihomo"} {
		ids = append(ids, strings.Fields(cmd("pidof", name))...)
	}
	if len(ids) != 1 {
		return ""
	}
	pid, e := strconv.Atoi(ids[0])
	if e != nil || pid <= 1 {
		return ""
	}
	proc := "/proc/" + strconv.Itoa(pid)
	exe, e := os.Readlink(proc + "/exe")
	if e != nil || !strings.HasPrefix(exe, "/data/adb/") {
		return ""
	}
	if !rootFile(exe) {
		return ""
	}
	args := strings.Split(strings.TrimSuffix(read(proc+"/cmdline"), "\x00"), "\x00")
	dir, file := "", ""
	for i := 1; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-d=") {
			dir = args[i][3:]
			continue
		}
		if strings.HasPrefix(args[i], "-f=") {
			file = args[i][3:]
			continue
		}
		switch args[i] {
		case "-ext-ctl", "-ext-ui", "-secret", "-ext-ctl-unix", "-ext-ctl-pipe":
			i++
		case "-d", "-f":
			k := args[i]
			i++
			if i == len(args) {
				return ""
			}
			if k == "-d" {
				dir = args[i]
			} else {
				file = args[i]
			}
		default:
			if strings.HasPrefix(args[i], "-") {
				return ""
			}
		}
	}
	if file != "" && !filepath.IsAbs(file) {
		cwd, e := os.Readlink(proc + "/cwd")
		if e != nil {
			return ""
		}
		file = filepath.Join(cwd, file)
	}
	if file == "" && filepath.IsAbs(dir) {
		file = filepath.Join(dir, "config.yaml")
	}
	if !filepath.IsAbs(file) || !strings.HasPrefix(file, "/data/adb/") || !rootFile(file) {
		return ""
	}
	ext := filepath.Ext(file)
	if ext != ".yaml" && ext != ".yml" {
		return ""
	}
	return file
}
func rootFile(p string) bool {
	real, e := filepath.EvalSymlinks(p)
	if e != nil || real != p {
		return false
	}
	for f := p; f != "/data"; f = filepath.Dir(f) {
		if f == "/" {
			return false
		}
		st, e := os.Lstat(f)
		if e != nil || st.Sys().(*syscall.Stat_t).Uid != 0 || st.Mode().Perm()&0022 != 0 {
			return false
		}
		if f == p && (!st.Mode().IsRegular() || st.Sys().(*syscall.Stat_t).Nlink != 1) {
			return false
		}
	}
	return true
}

type providerInfo struct {
	VehicleType string
	Proxies     []json.RawMessage
	UpdatedAt   string
}
type subItem struct {
	Name, Host, Updated string
	Count, Interval     int
	Editable            bool
	Reason              string
	IntervalLocked      bool
}

func subURL(link string) bool {
	u, e := url.Parse(link)
	if len(link) > 4096 || e != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || strings.ContainsAny(link, " \t\r\n\\") || u.Port() != "" && u.Port() != "443" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return len(h) <= 253 && net.ParseIP(h) == nil && regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*\.[a-z]{2,63}$`).MatchString(h) && !strings.HasSuffix(h, ".local") && !strings.HasSuffix(h, ".localhost")
}

type subController struct{ base, key string }

func (c subController) call(ctx context.Context, method, path string, data any, out any) error {
	b, _ := json.Marshal(data)
	if data == nil {
		b = nil
	}
	req, e := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(b))
	if e != nil {
		return e
	}
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := client.Do(req)
	if e != nil {
		return errors.New("无法连接红米 Clash 控制器，请检查 9090 端口")
	}
	defer r.Body.Close()
	if r.StatusCode == 401 || r.StatusCode == 403 {
		return errors.New("请检查上方 Clash API 密钥")
	}
	if r.StatusCode < 200 || r.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
		if strings.HasPrefix(path, "/proxies/") && strings.Contains(path, "/delay?") && r.StatusCode == http.StatusGatewayTimeout {
			return errNodeTimeout
		}
		return subFailure(r.StatusCode, string(body))
	}
	if out != nil && json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(out) != nil {
		return errors.New("订阅列表格式不支持或过大")
	}
	return nil
}
func (c subController) refresh(ctx context.Context, name string) error {
	return c.call(ctx, "PUT", "/providers/proxies/"+url.PathEscape(name), nil, nil)
}
func replaceSub(p string, old, newData []byte) error {
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() {
		return errors.New("config")
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".violet-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(newData); e == nil {
		e = f.Chmod(st.Mode().Perm() & 0600)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if ce != nil || e != nil {
		return errors.New("write")
	}
	if b, e := os.ReadFile(p); e != nil || !bytes.Equal(b, old) {
		return errors.New("changed")
	}
	return os.Rename(f.Name(), p)
}
func (c subController) apply(p, name string, old, next []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 36*time.Second)
	defer cancel()
	reload := func() error { return c.call(ctx, "PUT", "/configs?force=true", map[string]string{"path": p}, nil) }
	if replaceSub(p, old, next) != nil {
		return errors.New("配置无法写入或已变更，请重新读取")
	}
	reason := reload()
	stage := "重载配置"
	if reason == nil {
		stage = "更新订阅"
		reason = c.refresh(ctx, name)
	}
	if reason == nil {
		return nil
	}
	if replaceSub(p, next, old) != nil {
		return errors.New("恢复文件失败，请检查红米上的 Clash 配置")
	}
	if reload() != nil {
		return errors.New("已恢复原文件，重新载入失败，请在红米检查 Clash")
	}
	return errors.New(stage + "失败，已恢复原配置。" + reason.Error())
}
func subscriptions(w http.ResponseWriter, r *http.Request) {
	send := func(v any) { json.NewEncoder(w).Encode(v) }
	fail := func(s string) { send(map[string]string{"error": s}) }
	var q struct {
		Action, Secret, Name, Link, Revision string
		Interval                             int
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 16384))
	if e != nil || json.Unmarshal(b, &q) != nil || len(q.Secret) > 1024 || strings.ContainsAny(q.Secret, "\r\n") || !(q.Action == "list" || q.Action == "show" || q.Action == "save" || q.Action == "refresh") {
		fail("无效请求")
		return
	}
	if !updateLock.TryLock() {
		fail("另一项操作进行中，请稍后重试")
		return
	}
	defer updateLock.Unlock()
	if installing {
		fail("升级中，请稍后重试")
		return
	}
	c := subController{"http://127.0.0.1:9090", q.Secret}
	var data struct{ Providers map[string]providerInfo }
	if e = c.call(r.Context(), "GET", "/providers/proxies", nil, &data); e != nil {
		fail(e.Error())
		return
	}
	p := activeConfig()
	var raw []byte
	if st, e := os.Stat(p); e == nil && st.Size() <= 2<<20 {
		raw, _ = os.ReadFile(p)
	}
	if len(data.Providers) > 512 {
		fail("代理集合过多，请在红米检查配置")
		return
	}
	lines := strings.Split(string(raw), "\n")
	providers := readProviders(raw)
	items := []subItem{}
	for n, v := range data.Providers {
		if !strings.EqualFold(v.VehicleType, "http") || n == "." || n == ".." || strings.ContainsAny(n, "/\\?#%\r\n") || n == "" || len(n) > 256 {
			continue
		}
		if q.Action != "list" && n != q.Name {
			continue
		}
		x, why := providerEdit(providers[n], n)
		if p == "" {
			why = "无法定位可写的 Clash 配置，可能由其他应用管理"
		} else if len(raw) == 0 {
			why = "配置文件不可读或超过 2 MiB"
		} else if providers == nil {
			why = "未找到有效的 proxy-providers 配置段"
		}
		ok := why == ""
		if q.Action == "show" {
			if !ok || q.Revision != digest(raw) {
				fail("请重新读取配置")
				return
			}
			send(map[string]string{"link": x.link})
			return
		}
		if q.Action == "save" {
			if !ok || q.Revision != digest(raw) || p != activeConfig() {
				fail("配置已变化或不支持编辑，请重新读取")
				return
			}
			if x.intervalLocked && q.Interval != 0 && q.Interval != x.seconds {
				fail("此订阅使用共享或特殊间隔，请用管理客户端 2.5 或新版网页仅修改地址")
				return
			}
			if q.Interval == 0 && q.Link == "" {
				fail("请填写新地址或调整更新间隔")
				return
			}
			if q.Interval != 0 && q.Interval != x.seconds && (q.Interval < 300 || q.Interval > 604800) || q.Link != "" && !subURL(q.Link) {
				fail("请填写 HTTPS 公网域名链接和 300 至 604800 秒的间隔")
				return
			}
			next := x.patch(lines, q.Link, q.Interval)
			if len(next) == 0 {
				fail("无法保留原配置格式，未写入")
				return
			}
			if e = c.apply(p, n, raw, next); e != nil {
				fail(e.Error())
				return
			}
			send(map[string]bool{"ok": true})
			return
		}
		if q.Action == "refresh" {
			if e = c.refresh(r.Context(), n); e != nil {
				fail(e.Error())
				return
			}
			send(map[string]bool{"ok": true})
			return
		}
		items = append(items, subItem{n, x.host, v.UpdatedAt, len(v.Proxies), x.seconds, ok, why, x.intervalLocked})
	}
	if q.Action != "list" {
		fail("订阅不存在，请重新读取")
		return
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	send(map[string]any{"items": items, "revision": digest(raw)})
}

// Only return predefined diagnostics. Controller messages may contain API tokens.
func subFailure(code int, raw string) error {
	s := strings.ToLower(raw)
	hint := "请检查红米上的 Clash 运行日志"
	switch {
	case strings.Contains(s, "no such host") || strings.Contains(s, "dns lookup"):
		hint = "订阅域名解析失败"
	case strings.Contains(s, "timeout") || strings.Contains(s, "deadline exceeded"):
		hint = "访问订阅源超时"
	case strings.Contains(s, "x509") || strings.Contains(s, "certificate"):
		hint = "订阅源证书验证失败"
	case strings.Contains(s, "403") || strings.Contains(s, "401"):
		hint = "订阅源拒绝访问，请检查链接是否过期或需要授权"
	case strings.Contains(s, "yaml") || strings.Contains(s, "unmarshal") || strings.Contains(s, "no proxy") || strings.Contains(s, "no proxies"):
		hint = "订阅内容不兼容或未返回节点"
	case strings.Contains(s, "connection refused"):
		hint = "无法连接订阅源"
	case code == 404:
		hint = "找不到该集合，请重新读取订阅"
	case code == 405:
		hint = "当前 Clash 内核不支持该更新方式"
	case code == 503:
		hint = "内核未能更新订阅，请检查订阅源连接与内容"
	}
	return errors.New("Clash HTTP " + strconv.Itoa(code) + " · " + hint)
}
