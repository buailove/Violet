package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

type familyWiFi struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Security string `json:"security"`
}
type homePolicy struct {
	sync.Mutex
	file          string
	chosen        familyWiFi
	next, attempt time.Time
	note          string
	weak          int
	pause         time.Time
}

var home = homePolicy{file: "home49.json"}
var saved49 = regexp.MustCompile(`^([0-9]+)[ \t]+(.+?)[ \t]+([^ \t]+)$`)
var safe49 = regexp.MustCompile(`(?i)^(?:WPA2?[-_]?PSK|PSK|SAE|WPA3[-_]?SAE)\^?(?:/(?:WPA2?[-_]?PSK|PSK|SAE|WPA3[-_]?SAE)\^?)*$`)

func (f familyWiFi) valid() bool {
	return f.ID >= 0 && strings.TrimSpace(f.Name) != "" && len(f.Name) <= 32 && strings.IndexFunc(f.Name, unicode.IsControl) < 0 && safe49.MatchString(f.Security)
}
func savedNetworks(raw string) []familyWiFi {
	result := []familyWiFi{}
	for _, line := range strings.Split(raw, "\n") {
		m := saved49.FindStringSubmatch(strings.TrimSpace(line))
		if len(m) != 4 {
			continue
		}
		id, err := strconv.Atoi(m[1])
		v := familyWiFi{id, m[2], m[3]}
		if err == nil && v.valid() {
			result = append(result, v)
		}
	}
	return result
}
func wifi49(raw string) (bool, string) {
	enabled := false
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "Wifi is enabled" {
			enabled = true
		}
		if name, ok := strings.CutPrefix(line, "Wifi is connected to "); ok {
			if len(name) >= 2 && name[0] == '"' && name[len(name)-1] == '"' {
				name = name[1 : len(name)-1]
			}
			return true, name
		}
	}
	return enabled, ""
}
func (h *homePolicy) load() {
	var f familyWiFi
	if json.Unmarshal([]byte(read(h.file)), &f) == nil && f.valid() {
		h.chosen = f
		h.note = "等待下一次网络检查"
	}
}
func (h *homePolicy) save(f familyWiFi) error {
	if f.valid() {
		b, _ := json.Marshal(f)
		if err := os.WriteFile(h.file+".new", b, 0600); err != nil {
			return err
		}
		if err := os.Rename(h.file+".new", h.file); err != nil {
			return err
		}
	} else if err := os.Remove(h.file); err != nil && !os.IsNotExist(err) {
		return err
	}
	h.chosen = f
	h.weak = 0
	h.pause = time.Time{}
	h.attempt = time.Time{}
	h.next = time.Time{}
	h.note = ""
	return nil
}
func (h *homePolicy) view() map[string]any {
	return map[string]any{"enabled": h.chosen.valid(), "profile": h.chosen, "note": h.note}
}
func (h *homePolicy) status() map[string]any { h.Lock(); defer h.Unlock(); return h.view() }
func (h *homePolicy) handle(w http.ResponseWriter, r *http.Request) {
	send := func(x any) { json.NewEncoder(w).Encode(x) }
	fail := func(msg string) { send(map[string]string{"error": msg}) }
	var q struct {
		Action    string
		Profile   familyWiFi
		AllowData bool
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil || d.Decode(&struct{}{}) != io.EOF {
		w.WriteHeader(400)
		return
	}
	if q.Action == "diagnose" {
		select {
		case running51 <- struct{}{}:
			defer func() { <-running51 }()
		default:
			fail("正在诊断，请稍后重试")
			return
		}
		t := cmd("dumpsys", "tethering")
		if t == "" {
			fail("未能读取红米热点状态，请稍后重试")
			return
		}
		r63 := inspect51(field(apRe, t), t, true, cmd)
		if ap62.MatchString(r63.AP) {
			forwarded63.sample(r63.AP, nil)
			r63.Observed = forwarded63.evidence(r63.AP)
		}
		send(r63)
		return
	}
	h.Lock()
	defer h.Unlock()
	if q.Action == "disable" {
		if h.save(familyWiFi{}) != nil {
			fail("无法保存设置")
			return
		}
		send(h.view())
		return
	}
	if q.Action != "list" && q.Action != "enable" {
		w.WriteHeader(400)
		return
	}
	on, ssid := wifi49(cmd("cmd", "wifi", "status"))
	list := savedNetworks(cmd("cmd", "wifi", "list-networks"))
	if q.Action == "list" {
		out := h.view()
		out["networks"] = list
		out["current"] = ssid
		out["wifi"] = on
		send(out)
		return
	}
	if !on {
		fail("请在红米打开 Wi-Fi 后重试")
		return
	}
	found := false
	for _, f := range list {
		if f == q.Profile {
			found = true
		}
	}
	if !found || !q.AllowData {
		fail("请选择红米已保存的家庭网络并确认允许使用移动数据")
		return
	}
	if cmd("settings", "get", "global", "airplane_mode_on") != "0" || !ready(cmd("getprop", "gsm.sim.state")) {
		fail("请先关闭飞行模式并确认红米有可用 SIM 卡")
		return
	}
	prev := h.chosen
	if h.save(q.Profile) != nil {
		fail("无法保存设置")
		return
	}
	if dataSetting(cmd("getprop", "gsm.sim.state"), cmd) != "1" && !runFor(6, "/system/bin/svc", "data", "enable") {
		h.save(prev)
		fail("红米无法开启移动数据，请检查系统设置")
		return
	}
	h.note = "已开启，正在等待红米检查网络"
	send(h.view())
}
func (h *homePolicy) check(now time.Time, up string, sim bool, data string, run func(string, ...string) string, join func(any) apResult) {
	h.Lock()
	defer h.Unlock()
	f := h.chosen
	if !f.valid() {
		return
	}
	if run("settings", "get", "global", "airplane_mode_on") != "0" {
		h.weak = 0
		h.note = "飞行模式或系统状态未知，暂停切换"
		return
	}
	raw := run("cmd", "wifi", "status")
	on, ssid := wifi49(raw)
	cfg := options60()
	if !cfg.Weak || ssid != f.Name || data != "1" || !sim {
		h.weak = 0
	}
	if cfg.Weak && ssid == f.Name && data == "1" && sim && now.After(h.pause) {
		rss, err := strconv.Atoi(field(rssi60, raw))
		if err == nil && rss >= -110 && rss < cfg.Threshold-5 {
			h.weak++
		} else {
			h.weak = 0
		}
		if h.weak >= 3 {
			h.weak = 0
			h.pause = now.Add(5 * time.Minute)
			result := join(map[string]any{"action": "weakLeave", "networkId": f.ID, "ssid": f.Name, "threshold": cfg.Threshold})
			if result.Join == "left" {
				h.note = "家庭信号持续偏弱，已请求系统改用备用网络"
				h.attempt = h.pause
				return
			}
		}
	}

	switch {
	case ssid == f.Name:
		if strings.HasPrefix(up, "wlan") || strings.HasPrefix(up, "swlan") {
			h.note = "家庭 Wi-Fi 正在为热点提供网络"
		} else {
			h.note = "已连家庭 Wi-Fi，热点上游由系统选择"
		}
		h.next = time.Time{}
		if !sim || data == "0" {
			h.note += " · 移动备用不可用"
		}
		return
	case !on:
		h.note = "未检测到 Wi-Fi 已开启，请在红米检查"
		return
	}
	prefix := ""
	switch {
	case !sim:
		prefix = "无可用 SIM 卡"
	case data == "0":
		prefix = "移动数据已关闭"
	case re.MatchString(up) || strings.HasPrefix(up, "ccmni"):
		prefix = "正在使用移动网络"
	case ssid != "":
		prefix = "当前连接其他 Wi-Fi"
	default:
		prefix = "等待系统选择上游"
	}
	h.note = prefix + " · 等待家庭 Wi-Fi"
	if now.Before(h.next) {
		return
	}
	h.next = now.Add(2 * time.Minute)
	found := false
	for _, x := range savedNetworks(run("cmd", "wifi", "list-networks")) {
		if f == x {
			found = true
		}
	}
	if !found {
		h.note = "家庭配置已变化，请重新选择网络"
		return
	}
	// Inspect only recent scan results. Keep the active upstream if the home AP is weak.
	if now.Before(h.attempt) {
		h.note = prefix + " · 正在等待重试"
		return
	}
	run("cmd", "wifi", "start-scan")
	a := join(map[string]any{"action": "homeJoin", "threshold": cfg.Threshold, "networkId": f.ID, "ssid": f.Name})
	switch a.Join {
	case "requested":
		h.attempt = now.Add(5 * time.Minute)
		h.note = "已请求连接家庭 Wi-Fi，等待系统确认"
	case "connected":
		h.note = "已连接，等待上游更新"
	case "weak":
		h.note = prefix + " · 家庭信号较弱"
	case "absent":
	default:
		h.note = prefix + " · " + a.Error
	}
}
func (h *homePolicy) tick(up string, sim bool, data string) {
	if !h.TryLock() {
		return
	}
	enabled := h.chosen.valid()
	h.Unlock()
	if !enabled {
		return
	}
	if !trial.TryLock() {
		return
	}
	defer trial.Unlock()
	if trial.phase != "" {
		return
	}
	if !updateLock.TryLock() {
		return
	}
	defer updateLock.Unlock()
	if installing {
		return
	}
	h.check(time.Now(), up, sim, data, cmd, func(q any) apResult {
		time.Sleep(3500 * time.Millisecond)
		return bridgeAP(q)
	})
}

var rssi60 = regexp.MustCompile(`(?i)\brssi[:= ]+(-[0-9]+)`)
