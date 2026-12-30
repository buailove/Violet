package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxFile76 int64 = 256 << 20

const reserve76 int64 = 1 << 30

type entry76 struct {
	ID, Name   string
	Size, Time int64
	Photo      bool
}
type drive76 struct {
	sync.Mutex
	dir     string
	on      bool
	partial *transfer77
}

var disk76 = drive76{dir: "shared76"}
var id76 = regexp.MustCompile("^[fp][a-f0-9]{64}$")

func local76(addr, peer, lines string) bool {
	host, _, e := net.SplitHostPort(peer)
	ip := net.ParseIP(host)
	if e != nil || ip.To4() == nil || !ip.IsPrivate() || host == addr {
		return false
	}
	for _, l := range strings.Split(lines, "\n") {
		f := strings.Fields(l)
		if len(f) < 4 || f[2] != "inet" {
			continue
		}
		own, n, e := net.ParseCIDR(f[3])
		if e == nil && own.String() == addr && n.Contains(ip) {
			return true
		}
	}
	return false
}
func hotspot76(address string, r *http.Request) bool {
	host, _, e := net.SplitHostPort(address)
	ap := currentAP64()
	return e == nil && host == read(old+"address") && ap != "" && local76(host, r.RemoteAddr, cmd("ip", "-4", "-o", "addr", "show", "dev", ap))
}
func validName76(s string) bool {
	return utf8.ValidString(s) && s == strings.TrimSpace(s) && s != "" && s != "." && s != ".." && len(s) <= 220 && !strings.ContainsAny(s, "/\\") && strings.IndexFunc(s, func(c rune) bool { return unicode.IsControl(c) || unicode.Is(unicode.Cf, c) }) < 0
}
func (d *drive76) scan() ([]entry76, int64, int64, error) {
	rows := []entry76{}
	var used int64
	items, e := os.ReadDir(d.dir)
	if e != nil {
		return nil, 0, 0, e
	}
	for _, item := range items {
		id := item.Name()
		if !item.IsDir() || !id76.MatchString(id) {
			continue
		}
		p := filepath.Join(d.dir, id)
		var v entry76
		b, err := os.ReadFile(filepath.Join(p, "info"))
		st, se := os.Lstat(filepath.Join(p, "data"))
		if err != nil || se != nil || !st.Mode().IsRegular() || json.Unmarshal(b, &v) != nil || v.ID != id || v.Size != st.Size() || !validName76(v.Name) {
			return nil, 0, 0, os.ErrInvalid
		}
		used += v.Size
		rows = append(rows, v)
	}
	var stat syscall.Statfs_t
	if e = syscall.Statfs(d.dir, &stat); e != nil {
		return nil, 0, 0, e
	}
	free := max(int64(0), int64(stat.Bavail)*int64(stat.Bsize)-reserve76)
	sort.Slice(rows, func(i, j int) bool { return rows[i].Time > rows[j].Time })
	return rows, used, free, nil
}
func (d *drive76) serve(w http.ResponseWriter, r *http.Request) {
	send := func(v any) { json.NewEncoder(w).Encode(v) }
	fail := func(s string) { send(map[string]string{"error": s}) }
	if !d.TryLock() {
		fail("有文件正在传输，请稍后重试")
		return
	}
	defer d.Unlock()
	action := r.URL.Path
	if action == "/drive/off" {
		d.clear77()
		d.on = false
	}
	if action == "/drive/on" {
		if e := os.Mkdir(d.dir, 0700); e != nil && !os.IsExist(e) {
			fail("无法创建共享目录")
			return
		}
		st, e := os.Lstat(d.dir)
		if e != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
			fail("共享目录权限异常")
			return
		}
		if !d.on && os.RemoveAll(filepath.Join(d.dir, ".parts77")) != nil {
			fail("无法清理临时文件")
			return
		}
		// No other transfer can be active while this lock is held.
		for _, n := range []string{".partial", ".removed"} {
			if os.RemoveAll(filepath.Join(d.dir, n)) != nil {
				fail("无法清理未完成的文件")
				return
			}
		}
		d.on = true
	}
	if !d.on {
		if action == "/drive/list" || action == "/drive/off" {
			send(map[string]bool{"on": false})
		} else {
			fail("请先开启文件共享")
		}
		return
	}
	if r.URL.Path == "/drive/chunk" && d.partial != nil && d.partial.pos < d.partial.total && r.URL.Query().Get("offset") != "0" {
		// Avoid rescanning the entire directory for each chunk.
		if off, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64); err == nil && off >= 0 && d.partial.total-off > chunk77 {
			var stat syscall.Statfs_t
			if syscall.Statfs(d.dir, &stat) != nil {
				fail("无法核对剩余容量")
				return
			}
			d.chunk(w, r, max(int64(0), int64(stat.Bavail)*int64(stat.Bsize)-reserve76), nil)
			return
		}
	}
	rows, used, free, e := d.scan()
	if e != nil {
		fail("读取失败，请检查红米存储")
		return
	}
	if action == "/drive/chunk" {
		d.chunk(w, r, free, rows)
		return
	}
	if action == "/drive/list" || action == "/drive/on" {
		send(map[string]any{"on": true, "files": rows, "used": used, "chunk": chunk77, "free": free})
		return
	}
	q := r.URL.Query()
	if action == "/drive/remove" {
		var request struct{ ID, Confirm string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&request) != nil {
			fail("需要确认删除")
			return
		}
		q.Set("id", request.ID)
		q.Set("confirm", request.Confirm)
	}
	if action == "/drive/put" {
		name := q.Get("name")
		photo := q.Get("photo") == "1"
		if !validName76(name) {
			fail("文件名无效或过长")
			return
		}
		n := r.ContentLength
		if n < 0 || n > maxFile76 {
			fail("请用新版客户端分片上传大文件")
			return
		}
		if n > free || len(rows) >= 1000 {
			fail("空间不足或已达到 1000 个文件上限")
			return
		}
		temp := filepath.Join(d.dir, ".partial")
		if os.Mkdir(temp, 0700) != nil {
			fail("无法暂存，请重新开启共享")
			return
		}
		defer os.RemoveAll(temp)
		f, e := os.OpenFile(filepath.Join(temp, "data"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			fail("无法写入文件")
			return
		}
		ctl := http.NewResponseController(w)
		ctl.SetReadDeadline(time.Now().Add(10 * time.Minute))
		ctl.SetWriteDeadline(time.Now().Add(11 * time.Minute))
		h := sha256.New()
		written, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(r.Body, n+1))
		if e == nil {
			e = f.Sync()
		}
		if f.Close() != nil || e != nil || written != n || r.Context().Err() != nil {
			fail("上传中断，未保存")
			return
		}
		prefix := "f"
		if photo {
			prefix = "p"
		}
		id := fmt.Sprintf("%s%x", prefix, h.Sum(nil))
		dst := filepath.Join(d.dir, id)
		for _, v := range rows {
			if v.ID == id {
				send(map[string]any{"duplicate": true, "file": v})
				return
			}
		}
		v := entry76{id, name, n, time.Now().UnixMilli(), photo}
		b, _ := json.Marshal(v)
		if os.WriteFile(filepath.Join(temp, "info"), b, 0600) != nil || os.Rename(temp, dst) != nil {
			fail("保存失败")
			return
		}
		send(map[string]any{"file": v})
		return
	}
	for _, v := range rows {
		if v.ID != q.Get("id") {
			continue
		}
		dir := filepath.Join(d.dir, v.ID)
		switch action {
		case "/drive/get":
			f, e := os.Open(filepath.Join(dir, "data"))
			if e != nil {
				fail("文件不可读")
				return
			}
			defer f.Close()

			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment")
			w.Header().Set("Content-Length", strconv.FormatInt(v.Size, 10))
			stream77(w, f)
			return
		case "/drive/remove":
			if q.Get("confirm") != "yes" {
				fail("需要确认删除")
				return
			}
			trash := filepath.Join(d.dir, ".removed")
			if os.Rename(dir, trash) != nil || os.RemoveAll(trash) != nil {
				fail("删除未完成，请刷新")
				return
			}
			send(map[string]bool{"removed": true})
			return
		}
	}
	fail("文件不存在，请刷新")
}
