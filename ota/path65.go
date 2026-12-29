package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const offKey65 = "tether_offload_disabled"
const backup65 = "offload65.saved"
const track65 = "ipv6-count65"

var pathLock65 sync.Mutex
var tag65 = regexp.MustCompile("^Violet65_(up|down)_([A-Za-z0-9_.-]+)_([a-f0-9:]+)_([a-f0-9]{12})$")

func valid65(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() == nil && ip.IsGlobalUnicast() && ip.String() == s
}
func parse65(s string) (rule64, bool) {
	m := tag65.FindStringSubmatch(s)
	if m == nil || !ap62.MatchString(m[2]) || !valid65(m[3]) {
		return rule64{}, false
	}
	x := m[4]
	return rule64{m[2], m[3], strings.Join([]string{x[:2], x[2:4], x[4:6], x[6:8], x[8:10], x[10:]}, ":"), m[1]}, true
}
func sixRules65(ap, raw string) (map[rule64]bool, map[string]string) {
	want := map[rule64]bool{}
	clients := map[string]string{}
	if !ap62.MatchString(ap) {
		return want, clients
	}
	lines := strings.Split(raw, "\n")
	sort.Strings(lines)
	for _, line := range lines {
		f := strings.Fields(line)
		if len(f) < 4 || !valid65(f[0]) || strings.Contains(line, "FAILED") || strings.Contains(line, "INCOMPLETE") {
			continue
		}
		for i, k := range f[:len(f)-1] {
			if k != "lladdr" {
				continue
			}
			mac, e := net.ParseMAC(f[i+1])
			if e != nil || len(mac) != 6 || mac[0]&1 != 0 {
				continue
			}
			if _, ok := clients[f[0]]; ok {
				continue
			}
			clients[f[0]] = mac.String()
			for _, d := range []string{"up", "down"} {
				want[rule64{ap, f[0], mac.String(), d}] = true
			}
		}
		if len(clients) >= 16 {
			break
		}
	}
	return want, clients
}
func ip6run65(args ...string) (string, error) {
	raw, status := tool62("ip6tables", append([]string{"-w", "1", "-t", "filter"}, args...)...)
	if status != "可读取" {
		return "", errors.New("ip6tables " + status)
	}
	return raw, nil
}
func read6rules65(run run64) (map[rule64]uint64, error) {
	raw, e := run("-n", "-v", "-x", "-L", "FORWARD")
	if e != nil {
		return nil, e
	}
	out := parseFamily65(raw, parse65)
	if !strings.Contains(raw, "FORWARD") || len(out) != strings.Count(raw, "Violet65_") {
		return nil, errors.New("IPv6 规则无法核对")
	}
	return out, nil
}
func sync6Locked65(ap string, on bool) error {
	raw := ""
	if on && ap62.MatchString(ap) {
		var state string
		raw, state = tool62("ip", "-6", "neigh", "show", "dev", ap)
		if state != "可读取" {
			return errors.New("无法读取 IPv6 邻居")
		}
	}
	want, _ := sixRules65(ap, raw)
	return reconcileFamily65(ip6run65, want, read6rules65)
}
func maintain65(ap string) {
	if _, e := os.Stat(track65); e != nil || !pathLock65.TryLock() {
		return
	}
	defer pathLock65.Unlock()
	mode := read(track65)
	if mode != "on" && mode != "cleanup" {
		return
	}
	if sync6Locked65(ap, mode == "on") == nil && mode == "cleanup" {
		os.Remove(track65)
	}
}

type call65 func(string, ...string) (string, string)

func setting65(run call65) string {
	s, status := run("settings", "get", "global", offKey65)
	s = strings.TrimSpace(s)
	if status == "可读取" && (s == "null" || s == "0" || s == "1") {
		return s
	}
	return "?"
}
func switch65(run call65, path string, disable bool) error {
	current := setting65(run)
	old, e := os.ReadFile(path)
	if e != nil && !os.IsNotExist(e) {
		return errors.New("原值备份不可读")
	}
	if disable {
		if e == nil || current != "0" && current != "null" {
			return errors.New("未更改，请刷新状态或先恢复原值")
		}
		if writePrivate(path, []byte(current)) != nil {
			return errors.New("不能备份原值，未更改")
		}
		run("settings", "put", "global", offKey65, "1")
		if setting65(run) != "1" {
			return errors.New("暂停未确认，请刷新并恢复原值")
		}
		return nil
	}
	v := string(old)
	if e != nil || v != "0" && v != "null" {
		return errors.New("没有可用原值")
	}
	if current != v {
		if current != "1" {
			return errors.New("系统值已变或不可读，未覆盖")
		}
		if v == "null" {
			run("settings", "delete", "global", offKey65)
		} else {
			run("settings", "put", "global", offKey65, v)
		}
	}
	if setting65(run) != v {
		return errors.New("恢复未确认，已保留备份")
	}
	return os.Remove(path)
}
func octets65(raw string) (uint64, uint64, bool) {
	m := map[string]uint64{}
	for _, l := range strings.Split(raw, "\n") {
		f := strings.Fields(l)
		if len(f) == 2 {
			if n, e := strconv.ParseUint(f[1], 10, 64); e == nil {
				m[f[0]] = n
			}
		}
	}
	a, x := m["Ip6InOctets"]
	b, y := m["Ip6OutOctets"]
	return a, b, x && y
}
func proxy65(raw string) (int, uint64) {
	var count int
	var size uint64
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[2] != "REDIRECT" && f[2] != "TPROXY" {
			continue
		}
		v, e := strconv.ParseUint(f[1], 10, 64)
		if e == nil {
			count++
			size += v
		}
	}
	return count, size
}
func indicator65(raw, pattern string) string {
	r := regexp.MustCompile("(?im)" + pattern)
	m := r.FindStringSubmatch(raw)
	if len(m) < 2 {
		return "未确认"
	}
	switch strings.ToLower(m[1]) {
	case "true", "enabled", "started", "running", "1":
		return "开启"
	case "false", "disabled", "stopped", "0":
		return "关闭"
	}
	return "未确认"
}

type report65 struct {
	AP, Setting, Hardware, BPF, Proxy, Note, Mode, Error string
	At                                                   int64
	Saved, Valid                                         bool
	Rx, Tx                                               uint64
	Addresses                                            int
	Devices                                              []Station
}

func inspect65(action string) report65 {
	if !pathLock65.TryLock() {
		return report65{Error: "检测进行中，稍后重试"}
	}
	defer pathLock65.Unlock()
	ap := currentAP64()
	v := report65{AP: ap}
	var err error
	switch action {
	case "pause65", "restore65":
		err = switch65(tool62, backup65, action == "pause65")
		if err == nil {
			v.Note = "已写入并核对设置。可能需手动重开热点，连接会短暂中断。"
		}
	case "on65", "off65":
		on := action == "on65"
		mode := "cleanup"
		if on {
			mode = "on"
			if !ap62.MatchString(ap) {
				return report65{Error: "请先开启热点"}
			}
		}
		if writePrivate(track65, []byte(mode)) != nil {
			return report65{Error: "无法保存计数开关"}
		}
		err = sync6Locked65(ap, on)
		if err != nil && on {
			if writePrivate(track65, []byte("cleanup")) == nil && sync6Locked65(ap, false) == nil {
				os.Remove(track65)
			}
		}
		if err == nil && !on {
			os.Remove(track65)
		}
	case "path65":
	default:
		return report65{Error: "不支持的操作"}
	}
	if err != nil {
		v.Error = err.Error()
	}
	v.Mode = read(track65)
	_, e := os.Stat(backup65)
	v.Saved = e == nil
	v.Setting = setting65(tool62)
	dump, _ := tool62("dumpsys", "tethering")
	v.BPF = indicator65(dump, "^[ \\t]*(?:mIsBpfEnabled|isBpfEnabled|enableBpfOffload|BPF(?: offload)?(?: enabled)?)[ \\t:=-]+(true|false|enabled|disabled|0|1)\\b")
	v.Hardware = indicator65(dump, "^[ \\t]*(?:Offload HALs? (?:started|running)|Hardware offload(?: status)?|mOffloadStarted|Offload HALs?)[ \\t:=-]+(true|false|running|started|stopped|enabled|disabled|0|1)\\b")
	n := 0
	tables := 0
	var hits uint64
	for _, exe := range []string{"iptables", "ip6tables"} {
		for _, table := range []string{"nat", "mangle"} {
			raw, status := tool62(exe, "-w", "1", "-t", table, "-n", "-v", "-x", "-L")
			if status == "可读取" {
				tables++
				k, x := proxy65(raw)
				n += k
				hits += x
			}
		}
	}
	v.Proxy = fmt.Sprintf("可读 %d/4 张表 · %d 条规则 · %d B", tables, n, hits)
	if tables == 0 {
		v.Proxy = "无法读取"
	}
	if ap62.MatchString(ap) {
		v.Rx, v.Tx, v.Valid = octets65(read("/proc/net/dev_snmp6/" + ap))
		raw, status := tool62("ip", "-6", "neigh", "show", "dev", ap)
		_, clients := sixRules65(ap, raw)
		v.Addresses = len(clients)
		if status != "可读取" {
			v.Addresses = -1
		}
		if v.Mode == "on" {
			if got, e := read6rules65(ip6run65); e == nil {
				v.Devices = stationCounts64(ap, got, clients)
				for i := range v.Devices {
					v.Devices[i].Source = "独立 IPv6"
				}
				sort.Slice(v.Devices, func(i, j int) bool { return v.Devices[i].MAC < v.Devices[j].MAC })
			} else {
				v.Error = e.Error()
			}
		}
	}
	v.At = time.Now().UnixMilli()
	return v
}
