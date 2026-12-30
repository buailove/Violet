package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

func interval72(idle, hot bool, level, status string) int {
	n, e := strconv.Atoi(level)
	if hot {
		return 60
	}
	if idle && status == "Discharging" {
		return 90
	}
	if idle || status == "Discharging" && e == nil && n >= 0 && n <= 20 {
		return 60
	}
	return 30
}
func radio72(m map[string]int, carrier string) string {
	var parts []string
	if carrier != "" {
		parts = append(parts, carrier)
	}
	for _, k := range []string{"rsrp", "rsrq", "band", "earfcn", "pci", "cell"} {
		v, ok := m[k]
		if !ok {
			continue
		}
		f := map[string]string{"rsrp": "RSRP %d dBm", "rsrq": "RSRQ %d dB", "band": "B%d", "earfcn": "频点 %d", "pci": "PCI %d", "cell": "小区 %d"}[k]
		parts = append(parts, fmt.Sprintf(f, v))
	}
	if len(parts) == 0 {
		return "暂无 LTE 读数"
	}
	return strings.Join(parts, " · ")
}

type policy72 struct {
	Enabled bool
	Off, On int
	Trusted []string
}
type program72 struct {
	Rules     policy72
	Wake      int64
	Day, Note string
}

var clock72 struct {
	sync.Mutex
	program72
}

const file72 = "router72.json"

func valid72(p policy72) bool {
	if p.Off < 0 || p.On < 0 || p.Off >= 1440 || p.On >= 1440 || len(p.Trusted) > 32 {
		return false
	}
	duration := (p.On - p.Off + 1440) % 1440
	if p.Enabled && (duration < 5 || duration > 720) {
		return false
	}
	for _, s := range p.Trusted {
		mac, e := net.ParseMAC(s)
		if e != nil || len(mac) != 6 || mac[0]&1 != 0 || mac.String() != s || s == "00:00:00:00:00:00" {
			return false
		}
	}
	return true
}
func trusted72(s string) bool {
	clock72.Lock()
	defer clock72.Unlock()
	for _, m := range clock72.Rules.Trusted {
		if strings.EqualFold(s, m) {
			return true
		}
	}
	return false
}
func summary72() program72 {
	clock72.Lock()
	defer clock72.Unlock()
	return clock72.program72
}
func save72(v program72) bool {
	b, _ := json.Marshal(v)
	if writePrivate(file72, b) != nil {
		return false
	}
	clock72.program72 = v
	return true
}
func auto72() (bool, bool) {
	pass := read(passFile)
	if len(pass) < 12 {
		return false, false
	}
	req, _ := http.NewRequest("POST", "https://127.0.0.1:8444/api", strings.NewReader(`{"action":"status"}`))
	req.Header.Set("Authorization", "Bearer "+pass)
	out := httptest.NewRecorder()
	getStatus(out, req)
	var v struct {
		Auto    *bool
		Monitor *bool
	}
	if out.Code != 200 || json.Unmarshal(out.Body.Bytes(), &v) != nil || v.Auto == nil || v.Monitor == nil {
		return false, false
	}
	return *v.Auto, *v.Monitor
}
func handle72(action string, p policy72) any {
	fail := func(s string) any { return map[string]string{"error": s} }
	if action == "read72" {
		return summary72()
	}
	if !valid72(p) {
		return fail("关闭时长需在 5 分钟到 12 小时之间，可信清单最多 32 个有效 MAC")
	}
	old := summary72()
	if p.Enabled {
		if auto, ok := auto72(); !ok || auto {
			return fail("请先在设备页关闭热点自动恢复，确认红米监测可用后重试")
		}
	}
	clock72.Lock()
	defer clock72.Unlock()
	v := clock72.program72
	if v.Wake != old.Wake || v.Wake != 0 {
		return fail("定时暂停中，请等待恢复后再修改")
	}
	v.Rules = p
	v.Note = "设置已保存"
	if !save72(v) {
		return fail("保存失败")
	}
	return v
}
func due72(v program72, now time.Time) bool {
	return v.Rules.Enabled && v.Wake == 0 && v.Day != now.Format("2006-01-02") && now.Hour()*60+now.Minute() == v.Rules.Off
}
func load72() {
	var v program72
	if json.Unmarshal([]byte(read(file72)), &v) != nil || !valid72(v.Rules) {
		v = program72{Rules: policy72{Off: 60, On: 420}}
	}
	clock72.program72 = v
	go func() {
		for {
			run72(time.Now().In(time.FixedZone("CN", 28800)))
			time.Sleep(20 * time.Second)
		}
	}()
}
func run72(now time.Time) {
	v := summary72()
	wake := v.Wake > 0 && now.Unix() >= v.Wake
	if !wake && !due72(v, now) {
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
	if wake {
		if status := cmd("settings", "get", "global", "airplane_mode_on"); status != "0" {
			return
		}
		if !bridgeAP(map[string]any{"action": "wake72"}).Running {
			return
		}
		clock72.Lock()
		defer clock72.Unlock()
		v.Wake = 0
		v.Note = "热点已按计划恢复"
		save72(v)
		return
	}
	auto, ok := auto72()
	clock72.Lock()
	v = clock72.program72
	if !due72(v, now) {
		clock72.Unlock()
		return
	}
	v.Day = now.Format("2006-01-02")
	if auto || !ok || currentAP64() == "" {
		v.Note = "跳过本次暂停，热点未开启、自动恢复开启或状态未知"
		save72(v)
		clock72.Unlock()
		return
	}
	start := now.Truncate(time.Minute)
	v.Wake = start.Add(time.Duration((v.Rules.On-v.Rules.Off+1440)%1440) * time.Minute).Unix()
	v.Note = "已安排自动恢复时间"
	saved := save72(v)
	clock72.Unlock()
	if !saved {
		return
	}
	r := bridgeAP(map[string]any{"action": "sleep72"})
	if r.Join != "stopped" {
		clock72.Lock()
		defer clock72.Unlock()
		v.Note = "关闭状态未确认，保留恢复计划"
		if r.Error == "热点已关闭" {
			v.Wake = 0
			v.Note = "热点已手动关闭，未接管"
		}
		save72(v)
	}
}
