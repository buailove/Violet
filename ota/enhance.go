package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var errNodeTimeout = errors.New("节点测速超时")

type settings60 struct {
	Probe, Recover, Weak, Night, Idle, Guard bool
	Threshold, Hot, Hour, Day                int
}
type quality60 struct {
	At, Note             string
	Ping, Loss, Failures int
	Online               bool
}

var enhancements = struct {
	sync.Mutex
	config       settings60
	quality      quality60
	next, repair time.Time
	busy         bool
	scanned      string
}{config: settings60{Threshold: -75, Hot: 40, Hour: -1, Day: 1}}

func options60() settings60 {
	enhancements.Lock()
	defer enhancements.Unlock()
	return enhancements.config
}
func (s settings60) valid() bool {
	return s.Day >= 1 && s.Day <= 28 && s.Threshold >= -85 && s.Threshold <= -55 && s.Hot >= 35 && s.Hot <= 48 && s.Hour >= -1 && s.Hour < 24 && (!s.Recover || s.Probe)
}
func load60() {
	var cfg settings60
	if json.Unmarshal([]byte(read("enhance.json")), &cfg) == nil && cfg.valid() {
		enhancements.config = cfg
	}
}

var pingMs = regexp.MustCompile(`time[=<]([0-9.]+)`)
var lossPct = regexp.MustCompile(`([0-9]+)% packet loss`)

func measure60() quality60 {
	q := quality60{Ping: -1, Loss: -1, At: time.Now().In(time.FixedZone("CN", 28800)).Format("15:04:05")}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	buf, _ := exec.CommandContext(ctx, "/system/bin/ping", "-c", "3", "-W", "1", "-w", "4", "223.5.5.5").Output()
	raw := string(buf)
	var total float64
	m := pingMs.FindAllStringSubmatch(raw, -1)
	for _, x := range m {
		v, _ := strconv.ParseFloat(x[1], 64)
		total += v
	}
	if len(m) > 0 {
		q.Ping = int(total/float64(len(m)) + .5)
	}
	if v := field(lossPct, raw); v != "" {
		q.Loss, _ = strconv.Atoi(v)
	}
	c := http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := c.Get("https://connectivitycheck.platform.hicloud.com/generate_204")
	if e == nil {
		q.Online = res.StatusCode == 204
		res.Body.Close()
	}
	if q.Online {
		q.Note = "联网检测通过"
	} else {
		q.Note = "检测站未返回 204，不能确定断网"
	}
	return q
}
func sample60(now time.Time, temp int, idle bool) map[string]any {
	e := &enhancements
	e.Lock()
	defer e.Unlock()
	cfg := e.config
	hot := cfg.Guard && temp > 0 && temp >= cfg.Hot*10
	mode := mode70()
	quiet := mode == 2 || mode == 0 && (cfg.Idle && idle || cfg.Night && (now.Hour() >= 23 || now.Hour() < 7)) || hot
	seconds := 30
	if quiet {
		seconds = 60
	}
	if mode == 3 {
		seconds = interval72(idle, hot, read("/sys/class/power_supply/battery/capacity"), read("/sys/class/power_supply/battery/status"))
		quiet = seconds >= 60
	}
	if cfg.Hour == now.Hour() && !hot && e.scanned != now.Format("2006-01-02") {
		e.scanned = now.Format("2006-01-02")
		go func() {
			if cmd("settings", "get", "global", "airplane_mode_on") == "0" {
				runFor(4, "/system/bin/cmd", "wifi", "start-scan")
			}
		}()
	}
	if cfg.Probe && !e.busy && !now.Before(e.next) && !hot {
		e.busy = true
		e.next = now.Add(time.Minute)
		if quiet {
			e.next = now.Add(5 * time.Minute)
		}
		go func() {
			q := measure60()
			e.Lock()
			defer e.Unlock()
			e.busy = false
			if cfg != e.config {
				return
			}
			if outage78(q) {
				q.Failures = e.quality.Failures + 1
			}
			if cfg.Recover && q.Failures >= 3 && now.After(e.repair) && cmd("settings", "get", "global", "airplane_mode_on") == "0" {
				e.repair = now.Add(10 * time.Minute)
				if runFor(4, "/system/bin/cmd", "wifi", "start-scan") {
					q.Note = "已请求 Wi-Fi 重新扫描"
				} else {
					q.Note = "扫描请求未成功"
				}
			}
			e.quality = q
		}()
	}
	result := map[string]any{"Seconds72": seconds, "Config": cfg, "Quality": e.quality, "Quiet": quiet, "Hot": hot}
	p64 := point64{at: now}
	power61(result, read)
	if result["Watts"] == nil {
		backupPower62(result, now, &meter62, nil, &p64)
	} else {
		meter62 = charge62{}
	}
	if p64.mode == "" {
		p64.mode = fmt.Sprint(result["Status"])
	}
	if w, ok := result["Watts"].(float64); ok && result["PowerSource"] != "电荷变化估算 · 采样区间平均" {
		p64.w = w
	}
	powerHistory64.push(p64)
	result["Five"] = powerHistory64.mean(5)
	result["Fifteen"] = powerHistory64.mean(15)
	return result
}
func enhanced(w http.ResponseWriter, r *http.Request) {
	reply := func(v any) { json.NewEncoder(w).Encode(v) }
	fail := func(s string) { reply(map[string]string{"error": s}) }
	var q struct {
		Rules                        policy72
		Action, Secret, Node, Ticket string
		Plan                         plan70
		Slot, ID                     int
		Enable                       *bool
		Config                       settings60
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil {
		fail("参数无效")
		return
	}
	switch q.Action {
	case "wake79", "prepareAP79", "prepareReboot79", "recover79", "reboot79", "cancel79", "check79":
		reply(control79(q.Action, r.RemoteAddr, q.Ticket))
		return
	case "rules72", "read72":
		reply(handle72(q.Action, q.Rules))
		return
	case "status70", "plan70", "swap70", "usbOn70", "usbOff70", "scan70", "apn70", "radio70", "settings70":
		reply(control70(q.Action, q.Plan, q.Slot, q.ID))
		return
	case "path65", "on65", "off65", "pause65", "restore65":
		reply(inspect65(q.Action))
		return
	case "count64":
		if q.Enable == nil {
			fail("缺少开关状态")
			return
		}
		reply(owner.sync(currentAP64(), q.Enable))
		return
	case "outlet64":
		reply(routeWindow64.summary(currentAP64(), time.Now()))
		return
	case "diagnose":
		reply(diagnose62())
		return
	case "rates":
		reply(samplePeers61())
		return
	case "save":
		if !q.Config.valid() {
			fail("请核对阈值和检测设置")
			return
		}
		e := &enhancements
		e.Lock()
		defer e.Unlock()
		b, _ := json.Marshal(q.Config)
		if os.WriteFile("enhance.tmp", b, 0600) != nil || os.Rename("enhance.tmp", "enhance.json") != nil {
			fail("无法保存")
			return
		}
		e.config = q.Config
		e.next = time.Time{}
		e.quality = quality60{}
		reply(e.config)
	case "delay":
		if len(q.Secret) > 1024 || strings.ContainsAny(q.Secret, "\r\n") || len(q.Node) > 256 || strings.Trim(q.Node, ". ") == "" || strings.ContainsAny(q.Node, "/\\\r\n") {
			fail("节点名不支持")
			return
		}
		var out struct{ Delay *int }
		ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
		defer cancel()
		ctl := subController{"http://127.0.0.1:9090", q.Secret}
		err := ctl.call(ctx, "GET", "/proxies/"+url.PathEscape(q.Node)+"/delay?timeout=4000&url=https%3A%2F%2Fwww.gstatic.com%2Fgenerate_204", nil, &out)
		if errors.Is(err, errNodeTimeout) {
			reply(map[string]int{"Delay": 0})
			return
		}
		if err != nil || out.Delay == nil || *out.Delay < 0 {
			fail("控制器未返回测速结果，请检查密钥、节点或内核支持")
			return
		}
		reply(out)
	default:
		fail("不支持的操作")
	}
}
