package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

const chunk77 int64 = 4 << 20

var key77 = regexp.MustCompile("^[a-f0-9]{32}$")

type transfer77 struct {
	token, name string
	photo       bool
	total, pos  int64
	digest      hash.Hash
	last        int64
	lastHash    [32]byte
	reply       map[string]any
	timer       *time.Timer
}

func (d *drive76) clear77() {
	if d.partial != nil {
		d.partial.timer.Stop()
		d.partial = nil
		os.RemoveAll(filepath.Join(d.dir, ".parts77"))
	}
}
func (d *drive76) expire77(t *transfer77) {
	if t.timer != nil {
		t.timer.Stop()
	}
	var next *time.Timer
	next = time.AfterFunc(5*time.Minute, func() {
		d.Lock()
		defer d.Unlock()
		if d.partial == t && t.timer == next {
			d.clear77()
		}
	})
	t.timer = next
}
func (d *drive76) chunk(w http.ResponseWriter, r *http.Request, free int64, rows []entry76) {
	send := func(v any) { json.NewEncoder(w).Encode(v) }
	fail := func(s string) { send(map[string]string{"error": s}) }
	q := r.URL.Query()
	name, token := q.Get("name"), q.Get("key")
	photo := q.Get("photo") == "1"
	off, e := strconv.ParseInt(q.Get("offset"), 10, 64)
	total, e2 := strconv.ParseInt(q.Get("total"), 10, 64)
	n := r.ContentLength
	if e != nil || e2 != nil || off < 0 || total <= off || n != min(chunk77, total-off) || !validName76(name) || !key77.MatchString(token) {
		fail("分片参数无效")
		return
	}
	t := d.partial
	temp := filepath.Join(d.dir, ".parts77")
	if t != nil && t.token != token && t.pos == t.total {
		d.clear77()
		t = nil
	}
	if t == nil {
		if off != 0 {
			fail("续传已过期，请重新选择文件")
			return
		}
		if total > free || len(rows) >= 1000 {
			fail("红米可用空间不足或已达到 1000 个文件上限")
			return
		}
		if os.Mkdir(temp, 0700) != nil {
			fail("无法暂存，请重新开启共享")
			return
		}
		t = &transfer77{token: token, name: name, total: total, photo: photo, digest: sha256.New(), last: -1}
		d.partial = t
		d.expire77(t)
	}
	if token != t.token || name != t.name || total != t.total || photo != t.photo {
		fail("已有上传，请稍后重试。中断后 5 分钟自动清理")
		return
	}
	if off != t.pos && off != t.last {
		fail("分片位置不匹配")
		return
	}
	ctl := http.NewResponseController(w)
	ctl.SetReadDeadline(time.Now().Add(2 * time.Minute))
	ctl.SetWriteDeadline(time.Now().Add(3 * time.Minute))
	data, err := io.ReadAll(io.LimitReader(r.Body, n+1))
	if err != nil || int64(len(data)) != n || r.Context().Err() != nil {
		fail("分片中断")
		return
	}
	sum := sha256.Sum256(data)
	if off == t.last {
		if sum != t.lastHash {
			fail("重复分片内容不一致")
			return
		}
		send(t.reply)
		return
	}
	if total-off > free || len(rows) >= 1000 {
		d.clear77()
		fail("存储空间不足或已达到文件上限")
		return
	}
	f, err := os.OpenFile(filepath.Join(temp, "data"), os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		d.clear77()
		fail("无法写入")
		return
	}
	_, err = f.WriteAt(data, off)
	if err == nil && off+n == total {
		err = f.Sync()
	}
	if f.Close() != nil || err != nil {
		d.clear77()
		fail("写入失败")
		return
	}
	t.digest.Write(data)
	t.pos += n
	t.last = off
	t.lastHash = sum
	t.reply = map[string]any{"next": t.pos}
	d.expire77(t)
	if t.pos == total {
		prefix := "f"
		if photo {
			prefix = "p"
		}
		id := fmt.Sprintf("%s%x", prefix, t.digest.Sum(nil))
		for _, v := range rows {
			if v.ID == id {
				os.RemoveAll(temp)
				t.reply["file"] = v
				t.reply["duplicate"] = true
				send(t.reply)
				return
			}
		}
		v := entry76{id, name, total, time.Now().UnixMilli(), photo}
		b, _ := json.Marshal(v)
		if os.WriteFile(filepath.Join(temp, "info"), b, 0600) != nil || os.Rename(temp, filepath.Join(d.dir, id)) != nil {
			d.clear77()
			fail("保存失败")
			return
		}
		t.reply["file"] = v
	}
	send(t.reply)
}

// Refresh idle deadlines for active downloads, independent of the file length.
func stream77(w http.ResponseWriter, f io.Reader) {
	ctl := http.NewResponseController(w)
	for {
		ctl.SetWriteDeadline(time.Now().Add(2 * time.Minute))
		if _, e := io.CopyN(w, f, chunk77); e != nil {
			return
		}
	}
}
