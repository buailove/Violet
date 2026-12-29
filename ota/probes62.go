package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Fixed read-only commands, no input from the diagnostic request.
func tool62(name string, args ...string) (string, string) {
	for _, base := range []string{"/system/bin/", "/vendor/bin/", "/system/xbin/"} {
		path := base + name
		if _, err := os.Stat(path); err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
		b, e := exec.CommandContext(ctx, path, args...).Output()
		cancel()
		if e == nil {
			return string(b), "可读取"
		}
		if errors.Is(e, os.ErrPermission) {
			return "", "权限不足"
		}
		return "", "执行失败或超时"
	}
	return "", "未安装或不可访问"
}
func parse62(s, source string) []Station {
	var out []Station
	var cur Station
	var rx, tx bool
	flush := func() {
		if cur.MAC != "" && rx && tx && len(out) < 128 {
			cur.Source = source
			cur.HasBytes = true
			out = append(out, cur)
		}
		cur = Station{}
		rx = false
		tx = false
	}
	for _, line := range strings.Split(s, "\n") {
		f := strings.Fields(strings.TrimSpace(line))
		if len(f) == 0 {
			continue
		}
		if f[0] == "Station" && len(f) > 1 {
			f = f[1:]
		}
		if mac, e := net.ParseMAC(f[0]); e == nil && len(mac) == 6 {
			flush()
			cur.MAC = mac.String()
			continue
		}
		if cur.MAC == "" {
			continue
		}
		line = strings.ReplaceAll(strings.TrimSpace(line), " bytes:", "_bytes=")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		n, e := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
		if e != nil {
			continue
		}
		switch k {
		case "rx_bytes":
			cur.Up = n
			rx = true
		case "tx_bytes":
			cur.Down = n
			tx = true
		case "connected_time":
			cur.Seconds = uint32(n)
		}
	}
	flush()
	return out
}
func useful62(s Station) bool { return s.HasBytes && (s.Up > 0 || s.Down > 0) }
func report62(list []Station, state string) string {
	n := 0
	for _, s := range list {
		if useful62(s) {
			n++
		}
	}
	if n > 0 {
		return fmt.Sprintf("%d 台有计数", n)
	}
	if len(list) > 0 {
		return "计数为零或缺失"
	}
	if state == "可读取" {
		return "未读到设备计数"
	}
	return state
}

var ap62 = regexp.MustCompile(`^(?:s?wlan|softap|ap)[0-9][a-zA-Z0-9_.-]{0,12}$`)

func collect62(ap string, diag map[string]string) ([]Station, bool) {
	if ap == "" || !ap62.MatchString(ap) {
		if diag != nil {
			diag["热点"] = "未检测到热点接口"
		}
		return nil, false
	}
	list, ok := stations(ap)
	if diag != nil {
		state := "读取失败"
		if ok {
			state = "可读取"
		}
		diag["nl80211"] = report62(list, state)
	}
	by := map[string]int{}
	full := ok && len(list) > 0
	for i := range list {
		list[i].Source = "nl80211"
		by[list[i].MAC] = i
		full = full && useful62(list[i])
	}
	for _, source := range []string{"iw", "hostapd_cli"} {
		if full && diag == nil {
			break
		}
		var body, state string
		if source == "iw" {
			body, state = tool62(source, "dev", ap, "station", "dump")
		} else {
			body, state = tool62(source, "-i", ap, "all_sta")
		}
		rows := parse62(body, source)
		if diag != nil {
			diag[source] = report62(rows, state)
		}
		for _, s := range rows {
			if !useful62(s) {
				continue
			}
			if i, found := by[s.MAC]; found {
				if !useful62(list[i]) {
					list[i] = s
				}
			} else {
				by[s.MAC] = len(list)
				list = append(list, s)
			}
		}
		full = len(list) > 0
		for _, s := range list {
			full = full && useful62(s)
		}
	}
	for _, v := range forwarded63.sample(ap, diag) {
		if i, exists := by[v.MAC]; exists {
			if !useful62(list[i]) {
				list[i] = v
			}
		} else {
			list = append(list, v)
		}
	}
	if diag == nil {
		for _, v := range owner.peers(ap) {
			found := false
			for i, s := range list {
				if s.MAC == v.MAC {
					found = true
					if useful62(v) || !useful62(s) {
						list[i] = v
					}
					break
				}
			}
			if !found {
				list = append(list, v)
			}
		}
	} else {
		diag["独立计数"] = owner.info().Note
		if diag["独立计数"] == "" {
			diag["独立计数"] = "已关闭"
		}
	}
	return list, ok || len(list) > 0
}

type charge62 struct {
	at     time.Time
	q      int64
	status string
	watts  float64
}

func (b *charge62) sample(now time.Time, q, mv int64, status string) float64 {
	dt := now.Sub(b.at).Seconds()
	if q <= 0 || q > 20000000 || mv < 2000 || mv > 5500 || dt > 600 || dt <= 0 || status != b.status || b.q == 0 {
		*b = charge62{at: now, q: q, status: status}
		if mv < 2000 || mv > 5500 || q > 20000000 || q <= 0 {
			b.q = 0
		}
		return 0
	}
	if dt < 120 {
		return b.watts
	}
	delta := q - b.q
	if delta < 0 {
		delta = -delta
	}
	w := float64(delta) * float64(mv) * 3600 / 1e9 / dt
	if w > 60 || w < 0.01 {
		w = 0
	}
	*b = charge62{now, q, status, w}
	return w
}
func parseBattery62(raw string) (int64, int64) {
	var q, mv int64
	scan := bufio.NewScanner(strings.NewReader(raw))
	for scan.Scan() {
		k, v, _ := strings.Cut(strings.TrimSpace(scan.Text()), ":")
		n, e := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if e != nil {
			continue
		}
		switch strings.ToLower(k) {
		case "charge counter":
			q = n
		case "voltage":
			mv = n
		}
	}
	return q, mv
}

const root62 = "/sys/class/power_supply/"

func backupPower62(out map[string]any, now time.Time, b *charge62, diag map[string]string, point ...*point64) {
	raw, state := tool62("dumpsys", "battery")
	q, mv := parseBattery62(raw)
	source := "系统"
	for _, dev := range []string{"battery", "bms"} {
		if q <= 0 || q > 20000000 {
			if v, e := strconv.ParseInt(read(root62+dev+"/charge_counter"), 10, 64); e == nil && v > 0 && v <= 20000000 {
				q = v
				source = dev
			}
		}
		if mv < 2000 || mv > 5500 {
			if v, e := strconv.ParseInt(read(root62+dev+"/voltage_now"), 10, 64); e == nil && v >= 2000000 && v <= 5500000 {
				mv = v / 1000
			}
		}
	}
	if q > 20000000 {
		q = 0
	}
	if len(point) > 0 {
		point[0].q = q
		point[0].mv = mv
		point[0].mode = fmt.Sprint(out["Status"])
	}
	if diag != nil {
		diag["电池服务"] = state
		if q > 0 {
			diag["电荷原值"] = fmt.Sprintf("%d µAh", q)
		}
		if mv >= 2000 && mv <= 5500 {
			diag["电压原值"] = fmt.Sprintf("%d mV", mv)
		}
		if q > 0 {
			diag["电荷计"] = source + " · 可读取"
		} else {
			diag["电荷计"] = "无有效值"
		}
	}
	if mv >= 2000 && mv <= 5500 {
		for _, k := range []string{"battery/current_now", "bms/current_now", "battery/current_avg", "bms/current_avg"} {
			n, e := strconv.ParseInt(read(root62+k), 10, 64)
			if e == nil && n >= -15000000 && n <= 15000000 && n != 0 {
				if n < 0 {
					n = -n
				}
				if b != nil {
					*b = charge62{}
				}
				out["Watts"] = float64(n*mv) / 1e9
				out["PowerSource"] = "系统电压 × " + k
				return
			}
		}
	}
	if b == nil {
		return
	}
	if w := b.sample(now, q, mv, source+fmt.Sprint(out["Status"])); w > 0 {
		out["Watts"] = w
		out["PowerSource"] = "电荷变化估算 · 采样区间平均"
	} else if q > 0 && mv >= 2000 && mv <= 5500 {
		out["PowerHint"] = "电荷计已就绪，至少需 2 分钟且电荷量有变化才能估算。"
	}
}

var meter62 charge62
var diag62 struct {
	sync.Mutex
	at     time.Time
	result map[string]string
}

func diagnose62() map[string]string {
	diag62.Lock()
	defer diag62.Unlock()
	var snap struct {
		AP      string
		Route51 route51
	}
	mu.Lock()
	buf := snapshot
	mu.Unlock()
	if json.Unmarshal(buf, &snap) != nil {
		return map[string]string{"状态": "等待首次采样"}
	}
	if time.Since(diag62.at) < 5*time.Second && diag62.result["热点"] == snap.AP {
		return diag62.result
	}
	d := map[string]string{"热点": snap.AP, "热点收发": "不可读取", "上游": "未确认"}
	if snap.AP != "" && ap62.MatchString(snap.AP) {
		if _, ok := counters61(snap.AP); ok {
			d["热点收发"] = "可读取"
		}
	}
	if r := snap.Route51; r.Up != "" {
		d["上游"] = r.Up + " · " + r.Source
	} else if r.Guess != "" {
		d["上游"] = r.Guess + " · 默认网络推断"
	}
	collect62(snap.AP, d)
	for _, dev := range []string{"battery", "bms"} {
		for _, key := range []string{"power_now", "power_avg", "current_now", "current_avg", "voltage_now", "charge_counter"} {
			k := dev + "/" + key
			raw, e := os.ReadFile(root62 + k)
			switch {
			case errors.Is(e, os.ErrPermission):
				d[k] = "权限不足"
			case errors.Is(e, os.ErrNotExist):
				d[k] = "无此接口"
			case e != nil:
				d[k] = "读取失败"
			default:
				n, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
				if err != nil {
					d[k] = "格式异常"
				} else {
					d[k] = raw63(key, n)
				}
			}
		}
	}
	backupPower62(map[string]any{}, time.Now(), nil, d)
	d["诊断时间"] = time.Now().In(time.FixedZone("CN", 28800)).Format("15:04:05")
	diag62.at = time.Now()
	diag62.result = d
	return d
}
