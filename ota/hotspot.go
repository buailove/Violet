package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed hotspot.dex
var apDex []byte

type apConfig struct {
	Isolation *bool  `json:"isolation,omitempty"`
	Width     int    `json:"width"`
	Channel   int    `json:"channel"`
	Limit     int    `json:"limit"`
	SSID      string `json:"ssid"`
	Security  int    `json:"security"`
	Band      int    `json:"band"`
	Hidden    bool   `json:"hidden"`
	Running   bool   `json:"running"`
	Five      *bool  `json:"five,omitempty"`
	Sae       *bool  `json:"sae,omitempty"`
}
type apInput struct {
	Guest    int    `json:"guest,omitempty"`
	Isolate  int    `json:"isolate,omitempty"`
	Width    int    `json:"width"`
	Channel  int    `json:"channel"`
	Limit    int    `json:"limit"`
	Action   string `json:"action"`
	SSID     string `json:"ssid"`
	Security int    `json:"security"`
	Band     int    `json:"band"`
	Hidden   bool   `json:"hidden"`
	Password string `json:"password"`
}
type apResult struct {
	Cards []card70
	Air   []air70
	apConfig
	Error, Password, Backup, Target, Join string
	Unchanged                             bool
}

func bridgeAP(request any) (res apResult) {
	res.Error = "无法访问系统热点接口，请使用红米系统设置"
	b, err := json.Marshal(request)
	if err != nil {
		return
	}
	f, err := os.CreateTemp(".", "ap-*.dex")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	err = f.Chmod(0400)
	if err == nil {
		_, err = f.Write(apDex)
	}
	if f.Close() != nil || err != nil {
		return
	}
	timeout := 32 * time.Second
	if req, ok := request.(map[string]any); ok && req["action"] == "homeJoin" {
		timeout = 8 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, "/system/bin/app_process", "/system/bin", "VioletAP")
	c.Env = append(os.Environ(), "CLASSPATH=/data/adb/violet3/"+strings.TrimPrefix(f.Name(), "./"))
	c.Stdin = bytes.NewReader(append(b, '\n'))
	raw, e := c.Output()
	var out apResult
	if e != nil || len(raw) > 256*1024 || json.Unmarshal(raw, &out) != nil {
		return
	}
	return out
}
func (a apInput) valid() bool {
	if a.Isolate < 0 || a.Isolate > 2 {
		return false
	}
	if a.Guest != 0 && (a.Guest != 15 && a.Guest != 30 && a.Guest != 60 || len(a.Password) < 12 || a.Hidden) {
		return false
	}
	if a.Width != 0 && a.Width != 1 && a.Width != 20 && a.Width != 40 && a.Width != 80 {
		return false
	}
	if !channel70(a.Band, a.Channel, a.Limit) {
		return false
	}
	if len(a.SSID) > 32 || strings.TrimSpace(a.SSID) == "" || !utf8.ValidString(a.SSID) || strings.IndexFunc(a.SSID, unicode.IsControl) >= 0 {
		return false
	}
	if a.Security < 1 || a.Security > 3 || a.Band < 0 || a.Band > 3 {
		return false
	}
	if a.Password != "" {
		if len(a.Password) < 8 || len(a.Password) > 63 || strings.TrimSpace(a.Password) == "" {
			return false
		}
		for _, r := range a.Password {
			if r < 32 || r > 126 {
				return false
			}
		}
	}
	return true
}

type apTrial struct {
	sync.Mutex
	file, phase, note string
	deadline          time.Time
	guest             int
	run               func(any) apResult
}

var trial = apTrial{file: "hotspot.pending", run: bridgeAP}

func (t *apTrial) state() map[string]any {
	n := int(time.Until(t.deadline).Seconds())
	if n < 0 || t.phase != "trial" && t.phase != "guest" {
		n = 0
	}
	return map[string]any{"phase": t.phase, "note": t.note, "seconds": n}
}
func (t *apTrial) backup(old string) error {
	if old == "" {
		return errors.New("missing")
	}
	f, e := os.OpenFile(t.file+".tmp", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(old)
	if e == nil {
		e = f.Sync()
	}
	if f.Close() != nil || e != nil {
		return errors.New("backup")
	}
	return os.Rename(f.Name(), t.file)
}
func (t *apTrial) restore() {
	t.phase = "restoring"
	old := read(t.file)
	if old != "" {
		a := t.run(map[string]string{"action": "restore", "backup": old})
		if a.Error == "" && a.Running && os.Remove(t.file) == nil {
			t.phase = ""
			t.note = "已恢复原热点设置，请使用原名称和密码连接"
			return
		}
	}
	t.phase = "failed"
	t.note = "恢复未完成，请检查红米系统热点并重试恢复"
}
func (t *apTrial) expire(now time.Time) {
	t.Lock()
	defer t.Unlock()
	if (t.phase == "trial" || t.phase == "guest") && !now.Before(t.deadline) {
		t.restore()
	}
}
func (t *apTrial) start() {
	os.Remove(t.file + ".tmp")
	if _, e := os.Stat(t.file); !os.IsNotExist(e) {
		t.phase = "restoring"
		go func() { t.Lock(); defer t.Unlock(); t.restore() }()
	}
	go func() {
		for {
			time.Sleep(time.Second)
			t.expire(time.Now())
		}
	}()
}
func (t *apTrial) apply(old, next string) {
	time.Sleep(1600 * time.Millisecond)
	t.Lock()
	defer t.Unlock()
	a := t.run(map[string]string{"action": "apply", "backup": old, "target": next})
	if a.Unchanged && os.Remove(t.file) == nil {
		t.phase = ""
		t.note = "系统拒绝写入或配置已变化，未应用新设置。请重新读取"
		return
	}
	if a.Error != "" || !a.Running {
		t.restore()
		return
	}
	if t.guest > 0 {
		t.phase = "guest"
		t.deadline = time.Now().Add(time.Duration(t.guest) * time.Minute)
		t.note = "限时访客热点 · 可提前结束，到期尝试恢复原热点"
		return
	}
	t.phase = "trial"
	t.deadline = time.Now().Add(180 * time.Second)
	t.note = "请验证新热点能正常上网，再确认保留"
}
func (t *apTrial) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	send := func(v any) { json.NewEncoder(w).Encode(v) }
	fail := func(s string) { send(map[string]string{"error": s}) }
	var q apInput
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil {
		w.WriteHeader(400)
		return
	}
	if !t.TryLock() {
		send(map[string]string{"phase": "busy", "note": "红米正在处理热点设置，请稍候"})
		return
	}
	defer t.Unlock()
	if q.Action == "state" {
		send(t.state())
		return
	}
	if q.Action == "restore" && (t.phase == "trial" || t.phase == "guest" || t.phase == "failed") {
		t.phase = "restoring"
		send(t.state())
		go func() { time.Sleep(time.Second); t.Lock(); defer t.Unlock(); t.restore() }()
		return
	}
	if q.Action == "keep" && t.phase == "trial" && time.Now().Before(t.deadline) {
		a := t.run(apInput{Action: "read"})
		if !a.Running || a.Error != "" || !time.Now().Before(t.deadline) || os.Remove(t.file) != nil {
			fail("未能确认热点，仍将尝试恢复")
			return
		}
		t.phase = ""
		t.note = "已保留新热点设置"
		send(t.state())
		return
	}
	if t.phase != "" {
		send(t.state())
		return
	}
	switch q.Action {
	case "read", "share":
		a := t.run(apInput{Action: q.Action})
		if a.Error != "" {
			fail(a.Error)
			return
		}
		if q.Action == "read" {
			send(a.apConfig)
			return
		}
		if a.Password == "" || strings.Trim(a.Password, "*") == "" {
			fail("系统未提供密码，请在红米上查看")
			return
		}
		send(map[string]any{"ssid": a.SSID, "security": a.Security, "hidden": a.Hidden, "password": a.Password})
	case "save":
		if summary72().Wake != 0 {
			fail("定时暂停期间不能修改热点，请等待恢复")
			return
		}
		if !q.valid() {
			fail("请检查热点名称、密码、频段和加密方式")
			return
		}
		if !updateLock.TryLock() {
			fail("正在检查升级，请稍后再试")
			return
		}
		defer updateLock.Unlock()
		if installing {
			fail("升级期间不能修改热点")
			return
		}
		q.Action = "prepare"
		a := t.run(q)
		if a.Error != "" {
			fail(a.Error)
			return
		}
		if a.Target == "" || t.backup(a.Backup) != nil {
			fail("无法备份，未修改热点")
			return
		}
		t.guest = q.Guest
		t.phase = "applying"
		t.note = "即将重新启动热点，请连接新网络后确认保留"
		if t.guest > 0 {
			t.note = "正在切换到限时访客热点，结束后会尝试恢复原热点"
		}
		send(t.state())
		go t.apply(a.Backup, a.Target)
	default:
		fail("本次试用已结束，请刷新设置")
	}
}
