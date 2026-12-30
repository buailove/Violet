package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Replace only a complete matching key pair. Existing transfers keep their TLS session.
type listener78 struct {
	*http.Server
	cert  atomic.Pointer[tls.Certificate]
	ended atomic.Bool
}

func pair78(base string) *tls.Certificate {
	c, e := tls.LoadX509KeyPair(base+".pem", base+".key")
	if e != nil || len(c.Certificate) == 0 {
		return nil
	}
	if pin := read(base + ".txt"); pin != "" && !strings.EqualFold(pin, digest(c.Certificate[0])) {
		return nil
	}
	return &c
}
func (s *listener78) check(a string) *listener78 {
	if s == nil {
		return nil
	}
	if s.ended.Load() {
		s.Close()
		return nil
	}
	base := old + "cert-" + a
	pin := read(base + ".txt")
	if pin == "" || strings.EqualFold(pin, digest(s.cert.Load().Certificate[0])) {
		return s
	}
	if c := pair78(base); c != nil && strings.EqualFold(pin, digest(c.Certificate[0])) {
		s.cert.Store(c)
	}
	return s
}
func history78(path string) (Ledger, bool) {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return Ledger{}, true
	}
	if e != nil {
		return Ledger{}, false
	}
	var l Ledger
	if json.Unmarshal(b, &l) == nil && strings.TrimSpace(string(b)) != "null" {
		return l, true
	}
	dest := fmt.Sprintf("%s.invalid-%d", path, time.Now().UnixNano())
	if os.Rename(path, dest) != nil {
		return Ledger{}, false
	}
	fmt.Println("已隔离损坏的流量记录", dest)
	return Ledger{}, true
}
func quiet78(v program72, minute int) bool {
	r := v.Rules
	return v.Wake != 0 || r.Enabled && (r.Off < r.On && minute >= r.Off && minute < r.On || r.Off > r.On && (minute >= r.Off || minute < r.On))
}
func choose78(r apResult, ap string, known bool, count int, expected string) string {
	if r.Error != "" || r.Security < 1 || r.Security > 3 || r.SSID == "" || digest([]byte(r.SSID)) != expected {
		return "skip"
	}
	if !r.Running && ap == "" {
		return "wake"
	}
	if r.Running && ap62.MatchString(ap) && known && count == 0 {
		return "refresh"
	}
	return "skip"
}

const id78 = "/proc/sys/kernel/random/boot_id"

func boot78(now time.Time, ap string, known bool, n int) {
	h := &hub70
	if !h.TryLock() {
		return
	}
	defer h.Unlock()
	if h.Plan.Boot78 == nil || !*h.Plan.Boot78 {
		return
	}
	id := read(id78)
	if id == "" || h.BootID == id {
		return
	}
	sec, err := strconv.ParseFloat(strings.SplitN(read("/proc/uptime"), " ", 2)[0], 64)
	if err != nil || sec < 90 || sec > 600 || cmd("getprop", "sys.boot_completed") != "1" || (cmd("cmd", "user", "is-user-unlocked", "0") != "true" && cmd("cmd", "activity", "get-started-user-state", "0") != "RUNNING_UNLOCKED") {
		return
	}
	if !updateLock.TryLock() {
		return
	}
	defer updateLock.Unlock()
	if installing || !trial.TryLock() {
		return
	}
	defer trial.Unlock()
	if trial.phase != "" {
		return
	}
	v := h.record70
	v.BootID = id
	if !persist70(v) {
		return
	}
	temp, e := strconv.Atoi(read("/sys/class/power_supply/battery/temp"))
	if e != nil || temp >= 400 || temp < 0 || quiet78(summary72(), now.Hour()*60+now.Minute()) || cmd("settings", "get", "global", "airplane_mode_on") != "0" {
		event70("开机恢复 · 因温度、飞行模式或暂停计划跳过")
		return
	}
	call := func(a string) apResult { return bridgeAP(map[string]any{"action": a}) }
	r := call("read")
	action := choose78(r, ap, known, n, v.BootName)
	if action == "skip" {
		event70("开机恢复 · 已有连接、配置变化或状态不明，保持现状")
		return
	}
	if action == "refresh" {
		list, ok := stations(ap)
		if !ok || len(list) > 0 || field(apRe, cmd("dumpsys", "tethering")) != ap {
			event70("开机恢复 · 接入状态变化，跳过")
			return
		}
		call("sleep72")
	}
	// wake72 only starts a stopped AP. Always attempt wake after a partial stop.
	if !call("wake72").Running {
		time.Sleep(3 * time.Second)
		if !call("wake72").Running {
			event70("开机恢复 · 未确认开启，请在红米检查热点")
			return
		}
	}
	event70("开机恢复 · 已确认热点开启")
}

// Missing ping output is not evidence of a failed network.
func outage78(q quality60) bool { return !q.Online && q.Ping < 0 && q.Loss == 100 }
