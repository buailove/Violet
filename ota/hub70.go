package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type card70 struct {
	Slot, ID, Network, Carriers int
	Name                        string
	Default, Ready, Data        bool
	Level                       *int
	Used                        *int64
}
type air70 struct{ MHz, Dbm int }
type plan70 struct {
	Boot78                                   *bool
	Heal, Restart, Auto, Return, USB, Notify bool
	Primary, Mode                            int
	Quota                                    [2]int
	IDs                                      [2]int
}

func (p plan70) valid() bool {
	if p.Primary < 1 || p.Primary > 2 || p.Mode < 0 || p.Mode > 3 || p.Restart && !p.Heal {
		return false
	}
	for _, v := range p.Quota {
		if v < 0 || v > 99999 {
			return false
		}
	}
	return true
}

type record70 struct {
	BootName, BootID string
	Plan             plan70
	Events           []string
	Last, Reboot     int64
}

var hub70 struct {
	sync.Mutex
	record70
	lastProbe              string
	failures, weak, stable int
	lastScan               time.Time
	plugged, init          bool
	seen                   map[string]bool
	signal                 []string
}

func load70() {
	var v record70
	if json.Unmarshal([]byte(read("hub70.json")), &v) == nil && v.Plan.valid() {
		hub70.record70 = v
	} else {
		hub70.Plan.Primary = 1
	}
}
func persist70(v record70) bool {
	b, _ := json.Marshal(v)
	if writePrivate("hub70.json", b) != nil {
		return false
	}
	hub70.record70 = v
	return true
}
func event70(msg string) {
	v := hub70.record70
	v.Events = append([]string{time.Now().In(time.FixedZone("CN", 28800)).Format("01-02 15:04:05") + " · " + msg}, v.Events...)
	if len(v.Events) > 24 {
		v.Events = v.Events[:24]
	}
	persist70(v)
}
func start70(now time.Time, day int) int64 {
	s := time.Date(now.Year(), now.Month(), day, 0, 0, 0, 0, now.Location())
	if now.Before(s) {
		s = s.AddDate(0, -1, 0)
	}
	return s.UnixMilli()
}
func mobile70() apResult {
	return bridgeAP(map[string]any{"action": "mobile70", "start": start70(time.Now().In(time.FixedZone("CN", 28800)), options60().Day)})
}
func pair70(cards []card70) (a, b card70, ok bool) {
	if len(cards) != 2 {
		return
	}
	a, b = cards[0], cards[1]
	if b.Default {
		a, b = b, a
	}
	ok = a.Default && !b.Default && a.Slot != b.Slot && a.ID != b.ID && a.Slot >= 1 && a.Slot <= 2 && b.Slot >= 1 && b.Slot <= 2 && a.ID >= 0 && b.ID >= 0
	return
}
func exhausted70(c card70, p plan70) bool {
	n := p.Quota[c.Slot-1]
	return n > 0 && c.Used != nil && *c.Used >= int64(n)<<30
}
func decide70(p plan70, a, b card70, weak, stable, fail int) string {
	if !p.Auto || !b.Ready || p.IDs[a.Slot-1] != a.ID || p.IDs[b.Slot-1] != b.ID || exhausted70(b, p) || p.Quota[b.Slot-1] > 0 && b.Used == nil {
		return ""
	}
	if exhausted70(a, p) {
		return "套餐达到设定值"
	}
	if fail >= 3 && b.Level != nil && *b.Level >= 2 {
		return "外网连续无响应"
	}
	if weak >= 3 {
		return "备用卡信号持续较好"
	}
	if p.Return && b.Slot == p.Primary && stable >= 5 && fail == 0 {
		return "主卡信号稳定"
	}
	return ""
}
func swap70(a, b card70, why string) string {
	v := hub70.record70
	v.Last = time.Now().Unix()
	if !persist70(v) {
		return "无法保存冷却时间，已取消"
	}
	r := bridgeAP(map[string]any{"action": "switch70", "slot": b.Slot, "id": b.ID, "from": a.ID})
	msg := fmt.Sprintf("%s · 切换 SIM %d 未确认", why, b.Slot)
	if r.Join == "changed" {
		msg = fmt.Sprintf("%s · 已切换到 SIM %d", why, b.Slot)
	} else if r.Error != "" {
		msg += " · 请刷新后核对默认上网卡"
	}
	hub70.weak = 0
	hub70.stable = 0
	event70(msg)
	return msg
}
func usbState70() (string, bool, bool) {
	p := read("/sys/class/android_usb/android0/state")
	state := cmd("getprop", "sys.usb.state")
	link := p == "CONNECTED" || p == "CONFIGURED"
	if p == "" {
		p = "连接状态未知"
	}
	active := false
	for _, k := range strings.Split(state, ",") {
		if k == "rndis" || k == "ncm" {
			active = true
		}
	}
	return p + " · " + state, link, active
}
func usb70(on bool) string {
	r := bridgeAP(map[string]any{"action": "usb70", "on": on})
	if r.Join != "requested" {
		return "USB 请求未确认 · " + r.Error
	}
	for i := 0; i < 5; i++ {
		time.Sleep(500 * time.Millisecond)
		s, _, active := usbState70()
		if active == on {
			return "USB 功能已回读 · " + s + "，请在电脑核对联网"
		}
	}
	return "已请求，USB 状态未确认，请检查数据线或系统授权"
}
func survey70(rows []air70) string {
	channels := []int{1, 6, 11, 36, 40, 44, 48, 149, 153, 157, 161}
	costs := make([]int, len(channels))
	n, m := 0, 0
	for _, r := range rows {
		if r.Dbm >= 0 || r.Dbm < -120 {
			continue
		}
		if r.MHz >= 2412 && r.MHz <= 2484 {
			n++
		} else if r.MHz >= 5000 && r.MHz <= 5900 {
			m++
		} else {
			continue
		}
		for i, ch := range channels {
			f := 5000 + ch*5
			if i < 3 {
				f = 2407 + ch*5
			}
			d := int(math.Abs(float64(f - r.MHz)))
			if d < 25 {
				costs[i] += (25 - d) * (121 + r.Dbm)
			}
		}
	}
	best := func(i, j, count int) string {
		if count == 0 {
			return "无近期结果"
		}
		b := i
		for k := i + 1; k < j; k++ {
			if costs[k] < costs[b] {
				b = k
			}
		}
		return fmt.Sprintf("%d 个信号 · 建议信道 %d", count, channels[b])
	}
	return "2.4 GHz " + best(0, 3, n) + " / 5 GHz " + best(3, len(channels), m)
}
func power70() string {
	root := "/sys/class/power_supply/battery/"
	val := func(k string) int64 { n, _ := strconv.ParseInt(read(root+k), 10, 64); return n }
	full, design := val("charge_full"), val("charge_full_design")
	label := read(root + "health")
	if label == "" {
		label = "状态未知"
	}
	if design > 0 && full > 0 && full <= design*12/10 {
		label += fmt.Sprintf(" · 满充容量约为设计值 %.0f%%", 100*float64(full)/float64(design))
	}
	if n := val("cycle_count"); n > 0 {
		label += fmt.Sprintf(" · %d 次循环", n)
	}
	for _, k := range []string{"bypass_charging", "bypass_mode", "charge_bypass"} {
		if _, e := os.Stat(root + k); e == nil {
			return label + " · 检测到旁路节点，未写入"
		}
	}
	return label + " · 未发现常见旁路节点"
}
func control70(action string, p plan70, slot, id int) any {
	fail := func(s string) any { return map[string]string{"error": s} }
	h := &hub70
	if !h.TryLock() {
		return fail("维护中，稍后重试")
	}
	defer h.Unlock()
	var msg string
	if action == "swap70" || action == "usbOn70" || action == "usbOff70" {
		if !updateLock.TryLock() {
			return fail("更新中")
		}
		defer updateLock.Unlock()
		if installing || !trial.TryLock() {
			return fail("升级或热点试用中")
		}
		defer trial.Unlock()
		if trial.phase != "" {
			return fail("请先完成热点试用")
		}
	}
	switch action {
	case "status70":
	case "plan70":
		if p.Heal && !options60().Probe {
			return fail("请在系统页先打开外网检测并保存")
		}
		if !p.valid() {
			return fail("请检查主卡、套餐和恢复设置")
		}
		if p.Auto || p.Quota[0]+p.Quota[1] > 0 {
			a, b, ok := pair70(mobile70().Cards)
			if !ok {
				return fail("设置双卡策略需要两张可读取的 SIM")
			}
			p.IDs[a.Slot-1] = a.ID
			p.IDs[b.Slot-1] = b.ID
		}
		v := h.record70
		if p.Boot78 == nil {
			p.Boot78 = h.Plan.Boot78
		}
		if p.Boot78 != nil && *p.Boot78 && (h.Plan.Boot78 == nil || !*h.Plan.Boot78) {
			if !trial.TryLock() {
				return fail("热点正在调整，请稍后保存")
			}
			defer trial.Unlock()
			if trial.phase != "" {
				return fail("请先结束热点试用")
			}
			r := bridgeAP(map[string]any{"action": "read"})
			if r.Error != "" || !r.Running || r.SSID == "" || r.Security < 1 || r.Security > 3 || read(id78) == "" {
				return fail("请先开启加密热点并核对名称")
			}
			v.BootID = read(id78)
			v.BootName = digest([]byte(r.SSID))
		}
		v.Plan = p
		if !persist70(v) {
			return fail("未能保存配置")
		}
		h.weak = 0
		h.stable = 0
		h.seen = nil
		h.init = false
		h.failures = 0
		msg = "已保存"
	case "swap70":
		a, b, ok := pair70(mobile70().Cards)
		if !ok || b.Slot != slot || b.ID != id || !b.Ready {
			return fail("目标卡状态已变化或无服务，请刷新")
		}
		msg = swap70(a, b, "手动")
	case "usbOn70", "usbOff70":
		msg = usb70(action == "usbOn70")
		event70(msg)
	case "scan70":
		runFor(3, "/system/bin/cmd", "wifi", "start-scan")
		time.Sleep(1500 * time.Millisecond)
		r := bridgeAP(map[string]any{"action": "scan70"})
		if r.Error != "" {
			return fail(r.Error)
		}
		return map[string]string{"Message": survey70(r.Air)}
	case "apn70", "radio70", "settings70":
		page := map[string]string{"apn70": "android.settings.APN_SETTINGS", "radio70": "android.settings.DATA_ROAMING_SETTINGS", "settings70": "android.settings.TETHER_SETTINGS"}[action]
		if !runFor(5, "/system/bin/am", "start", "-a", page) {
			return fail("系统不支持该设置入口")
		}
		return map[string]string{"Message": "已请求在红米上打开系统设置，请在红米屏幕操作"}
	default:
		return fail("未知操作")
	}
	if action != "status70" {
		return map[string]string{"Message": msg}
	}
	r, message := normalize71(mobile70())
	if len(r.Cards) == 0 {
		r.Error = slotSummary71(cmd("getprop", "gsm.sim.state"), cmd("getprop", "gsm.sim.operator.alpha"), cmd("getprop", "gsm.network.type"))
	}
	u, _, _ := usbState70()
	return map[string]any{"Plan": h.Plan, "Events": h.Events, "Signal": h.signal, "Cards": r.Cards, "MobileError": r.Error, "USB": u + " · " + wired70(), "Power": power70(), "Message": message}
}
func channel70(b, c, limit int) bool {
	if limit < 0 || limit > 32 && limit != 99 {
		return false
	}
	if c == 0 {
		return true
	}
	if b == 1 {
		return c >= 1 && c <= 13
	}
	return b == 2 && (c >= 36 && c <= 48 && c%4 == 0 || c >= 149 && c <= 165 && (c-149)%4 == 0)
}
func latest70() (string, bool) {
	if !hub70.TryLock() {
		return "", false
	}
	defer hub70.Unlock()
	if hub70.Plan.Notify {
		for _, event := range hub70.Events {
			if strings.Contains(event, " · 新出现设备 · ") {
				return event, true
			}
		}
	}
	return "", true
}
func cellular70(up string) bool { return physical52.MatchString(up) && !strings.Contains(up, "wlan") }
func mode70() int {
	h := &hub70
	if !h.TryLock() {
		return 0
	}
	defer h.Unlock()
	return h.Plan.Mode
}
func eta70(extra map[string]any) string {
	if extra["Status"] != "Discharging" {
		return "仅在放电时估算"
	}
	m, _ := extra["Fifteen"].(map[string]any)
	w, _ := m["Watts"].(float64)
	q, _ := strconv.ParseFloat(read("/sys/class/power_supply/battery/charge_counter"), 64)
	v, _ := strconv.ParseFloat(read("/sys/class/power_supply/battery/voltage_now"), 64)
	window := 15
	if w < 0.05 {
		m, _ = extra["Five"].(map[string]any)
		w, _ = m["Watts"].(float64)
		window = 5
	}
	if w < 0.05 || q <= 0 || q > 10000000 || v < 2500000 || v > 5000000 {
		return "等待有效电荷和至少 5 分钟功率"
	}
	return fmt.Sprintf("近 %d 分钟估算 · 剩余约 %.1f 小时", window, q*v/1e12/w)
}
func rebootOK70(p plan70, fail int, now, last, prev int64, charging, idle bool) bool {
	return p.Heal && p.Restart && fail >= 8 && charging && idle && now-prev >= 86400 && now-last >= 180
}
func tick70(now time.Time, route string, q quality60, hot bool, peers []Station, known bool, sig map[string]int, ap string) {
	h := &hub70
	if !h.TryLock() {
		return
	}
	defer h.Unlock()
	p := h.Plan
	if v, ok := sig["rsrp"]; ok {
		s := fmt.Sprintf("%s · %d dBm", now.Format("15:04"), v)
		if n, yes := sig["pci"]; yes {
			s += fmt.Sprintf(" · PCI %d", n)
		}
		if band, yes := sig["band"]; yes {
			s += fmt.Sprintf(" · B%d", band)
		}
		if rs, yes := sig["rsrq"]; yes {
			s += fmt.Sprintf(" · RSRQ %d dB", rs)
		}
		h.signal = append([]string{s}, h.signal...)
		if len(h.signal) > 15 {
			h.signal = h.signal[:15]
		}
	}
	if p.Notify && known && ap != "" {
		next := map[string]bool{}
		for _, x := range peers {
			if x.MAC != "" {
				next[x.MAC] = true
				if h.seen != nil && !h.seen[x.MAC] && !trusted72(x.MAC) {
					event70("新出现设备 · " + x.MAC)
				}
			}
		}
		h.seen = next
	}
	if !p.USB && !p.Auto && !p.Heal {
		return
	}
	if hot || cmd("settings", "get", "global", "airplane_mode_on") != "0" {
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
	if p.USB {
		_, link, on := usbState70()
		if h.init && link && !h.plugged && !on {
			event70("USB 接入 · " + usb70(true))
		}
		h.init = true
		h.plugged = link
	}
	fresh := q.At != "" && h.lastProbe != q.At && options60().Probe
	if fresh {
		h.lastProbe = q.At
		if q.Failures == 1 {
			event70("外网探测无响应")
		} else if h.failures > 0 && q.Failures == 0 {
			event70("外网探测恢复")
		}
		h.failures = q.Failures
	}
	if now.Unix()-h.Last < 180 {
		return
	}
	wifi := strings.HasPrefix(route, "wlan") || strings.HasPrefix(route, "swlan")
	if !cellular70(route) {
		h.weak = 0
		h.stable = 0
	}
	if p.Auto && cellular70(route) && now.Unix()-h.Last >= 900 && now.Sub(h.lastScan) >= time.Minute {
		h.lastScan = now
		a, b, ok := pair70(mobile70().Cards)
		if ok && a.Data && a.Ready {
			if a.Level != nil && b.Level != nil && *a.Level <= 1 && *b.Level >= 3 {
				h.weak++
			} else {
				h.weak = 0
			}
			if b.Level != nil && *b.Level >= 3 && b.Ready {
				h.stable++
			} else {
				h.stable = 0
			}
			fail := 0
			if fresh {
				fail = q.Failures
			}
			if why := decide70(p, a, b, h.weak, h.stable, fail); why != "" {
				swap70(a, b, why)
				return
			}
		} else {
			h.stable = 0
			h.weak = 0
		}
	}
	if !p.Heal || !fresh || q.Failures < 3 {
		return
	}
	status := read("/sys/class/power_supply/battery/status")
	temp, err := strconv.Atoi(read("/sys/class/power_supply/battery/temp"))
	if err == nil && temp >= 0 && temp < 400 && rebootOK70(p, q.Failures, now.Unix(), h.Last, h.Reboot, status == "Charging" || status == "Full", known && len(peers) == 0) {
		_, _, usbActive := usbState70()
		if !usbActive && bridgeAP(map[string]any{"action": "idle70"}).Join == "idle" {
			v := h.record70
			v.Reboot = now.Unix()
			v.Last = v.Reboot
			if persist70(v) {
				event70("持续断网 · 请求重启，24 小时内不重复")
				runFor(5, "/system/bin/svc", "power", "reboot")
			}
			return
		}
	}
	if q.Failures != 3 && now.Unix()-h.Last < 900 {
		return
	}
	v := h.record70
	v.Last = now.Unix()
	if !persist70(v) {
		return
	}
	r := bridgeAP(map[string]any{"action": "retry70"})
	if r.Join == "requested" {
		event70("连续断网 · 已请求系统重新验证网络")
	}
	if wifi && home.TryLock() {
		defer home.Unlock()
		if home.chosen.valid() {
			_, ssid := wifi49(cmd("cmd", "wifi", "status"))
			if ssid == home.chosen.Name && bridgeAP(map[string]any{"action": "rejoin70", "networkId": home.chosen.ID}).Join == "requested" {
				event70("已请求重新关联家庭 Wi-Fi")
			}
		}
	} else if !wifi && r.Join != "requested" {
		event70("系统无法重新验证，等待下次检测")
	}
}

func wired70() string {
	entries, e := os.ReadDir("/sys/class/net")
	if e != nil {
		return "网卡不可读"
	}
	var lines []string
	for _, x := range entries {
		name := x.Name()
		if !strings.HasPrefix(name, "eth") && !strings.HasPrefix(name, "enx") && !strings.HasPrefix(name, "rndis") && !strings.HasPrefix(name, "usb") && !strings.HasPrefix(name, "ncm") {
			continue
		}
		path := "/sys/class/net/" + name + "/"
		state := map[string]string{"1": "已连接", "0": "未连接"}[read(path+"carrier")]
		if state == "" {
			state = "链路未知"
		}
		if speed, err := strconv.Atoi(read(path + "speed")); err == nil && speed > 0 {
			state += fmt.Sprintf(" %d Mbps", speed)
		}
		lines = append(lines, name+" "+state)
	}
	if len(lines) == 0 {
		return "未发现常见有线接口"
	}
	return strings.Join(lines, " · ")
}
