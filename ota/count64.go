package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// A rule with no target only counts. Never flush, set a policy, or delete by index.
type rule64 struct{ AP, IP, MAC, Dir string }

var pairTag64 = regexp.MustCompile(`^Violet64_(out|in)_([A-Za-z0-9.-]+)_([a-z0-9_]+)$`)
var tag64 = regexp.MustCompile(`^Violet64_(up|down)_([A-Za-z0-9_.-]+)_([0-9.]+)_([0-9a-f]{12})$`)

func (r rule64) tag() string {
	if strings.Contains(r.IP, ":") {
		return strings.Join([]string{"Violet65", r.Dir, r.AP, r.IP, strings.ReplaceAll(r.MAC, ":", "")}, "_")
	}
	if r.Dir == "out" || r.Dir == "in" {
		return "Violet64_" + r.Dir + "_" + r.AP + "_" + r.IP
	}
	return strings.Join([]string{"Violet64", r.Dir, r.AP, r.IP, strings.ReplaceAll(r.MAC, ":", "")}, "_")
}
func parseRule64(tag string) (rule64, bool) {
	if m := pairTag64.FindStringSubmatch(tag); m != nil && ap62.MatchString(m[2]) && physical52.MatchString(m[3]) && m[2] != m[3] {
		return rule64{m[2], m[3], "", m[1]}, true
	}
	m := tag64.FindStringSubmatch(tag)
	if m == nil {
		return rule64{}, false
	}
	ip := net.ParseIP(m[3])
	if !ap62.MatchString(m[2]) || ip.To4() == nil || !ip.IsPrivate() || ip.String() != m[3] {
		return rule64{}, false
	}
	mac := m[4]
	return rule64{m[2], m[3], strings.Join([]string{mac[:2], mac[2:4], mac[4:6], mac[6:8], mac[8:10], mac[10:]}, ":"), m[1]}, true
}
func (r rule64) args(op string) []string {
	a := []string{op, "FORWARD"}
	if r.Dir == "out" {
		a = append(a, "-i", r.AP, "-o", r.IP)
	} else if r.Dir == "in" {
		a = append(a, "-i", r.IP, "-o", r.AP)
	} else if r.Dir == "up" {
		a = append(a, "-i", r.AP, "-s", r.IP+"/32")
	} else {
		a = append(a, "-o", r.AP, "-d", r.IP+"/32")
	}
	if strings.Contains(r.IP, ":") {
		a[len(a)-1] = r.IP + "/128"
	}
	return append(a, "-m", "comment", "--comment", r.tag())
}
func parseCounts64(raw string) map[rule64]uint64 {
	return parseFamily65(raw, parseRule64)
}
func parseFamily65(raw string, parse func(string) (rule64, bool)) map[rule64]uint64 {
	out := map[rule64]uint64{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 9 || f[len(f)-1] != "*/" || f[len(f)-3] != "/*" {
			continue
		}
		r, ok := parse(f[len(f)-2])
		if !ok {
			continue
		}
		n, e := strconv.ParseUint(f[1], 10, 64)
		if e == nil {
			out[r] = n
		}
	}
	return out
}

type run64 func(...string) (string, error)

func firewall64(args ...string) (string, error) {
	raw, state := tool62("iptables", append([]string{"-w", "1", "-t", "filter"}, args...)...)
	if state != "可读取" {
		return "", errors.New(state)
	}
	return raw, nil
}
func readCounts64(run run64) (map[rule64]uint64, error) {
	raw, e := run("-n", "-v", "-x", "-L", "FORWARD")
	if e != nil {
		return nil, e
	}
	if !strings.Contains(raw, "FORWARD") {
		return nil, errors.New("无法识别转发链")
	}
	got := parseCounts64(raw)
	if strings.Count(raw, "Violet64_") != len(got) {
		return nil, errors.New("计数标记异常，已停止改动")
	}
	return got, nil
}
func desired64(ap string, clients map[string]string) map[rule64]bool {
	want := map[rule64]bool{}
	ips := []string{}
	for ip := range clients {
		ips = append(ips, ip)
	}
	sort.Strings(ips)
	for _, ip := range ips {
		if len(want) >= 64 {
			break
		}
		for _, dir := range []string{"up", "down"} {
			r := rule64{ap, ip, clients[ip], dir}
			if x, ok := parseRule64(r.tag()); ok && x == r {
				want[r] = true
			}
		}
	}
	return want
}
func reconcile64(run run64, want map[rule64]bool) error {
	return reconcileFamily65(run, want, readCounts64)
}
func reconcileFamily65(run run64, want map[rule64]bool, load func(run64) (map[rule64]uint64, error)) error {
	got, e := load(run)
	if e != nil {
		return e
	}
	for r := range got {
		if !want[r] {
			if _, e = run(r.args("-D")...); e != nil {
				return e
			}
		}
	}
	var added []rule64
	defer func() {
		if e != nil {
			for _, r := range added {
				run(r.args("-D")...)
			}
		}
	}()
	for r := range want {
		if _, ok := got[r]; !ok {
			if _, e = run(r.args("-I")...); e != nil {
				return e
			}
			added = append(added, r)
		}
	}
	if len(added) == 0 && len(got) == len(want) {
		return nil
	}
	got, e = load(run)
	if e != nil {
		return e
	}
	if len(got) != len(want) {
		e = errors.New("规则数不匹配")
		return e
	}
	for r := range want {
		if _, ok := got[r]; !ok {
			e = errors.New("规则核对失败")
			return e
		}
	}
	return nil
}

type countState64 struct {
	Enabled, Pending bool
	Note             string
}
type owner64 struct {
	sync.Mutex
	state countState64
}

var owner owner64

const file64 = "device-count64"

func (o *owner64) load() {
	switch read(file64) {
	case "on":
		o.state.Enabled = true
	case "cleanup":
		o.state.Pending = true
	}
}
func (o *owner64) info() countState64 { o.Lock(); defer o.Unlock(); return o.state }
func (o *owner64) sync(ap string, change *bool) countState64 {
	o.Lock()
	defer o.Unlock()
	s := &o.state
	if change != nil {
		if *change && !ap62.MatchString(ap) {
			s.Note = "请先打开热点"
			return *s
		}
		mode := "cleanup"
		if *change {
			mode = "on"
		}
		if os.WriteFile(file64+".tmp", []byte(mode), 0600) != nil || os.Rename(file64+".tmp", file64) != nil {
			s.Note = "无法保存开关状态"
			return *s
		}
		s.Enabled = *change
		s.Pending = !*change
	}
	if !s.Enabled && !s.Pending {
		return *s
	}
	addresses := 0
	var want map[rule64]bool
	if s.Enabled && ap62.MatchString(ap) {
		clients, exits := topology63(ap)
		want = desired64(ap, clients)
		addresses = len(want) / 2
		for _, dev := range exits {
			for _, dir := range []string{"out", "in"} {
				r := rule64{ap, dev, "", dir}
				if p, ok := parseRule64(r.tag()); ok && p == r {
					want[r] = true
				}
			}
		}
	}
	if e := reconcile64(firewall64, want); e != nil {
		if s.Enabled {
			s.Enabled = false
			s.Pending = true
			os.Remove(file64)
			os.WriteFile(file64, []byte("cleanup"), 0600)
			if reconcile64(firewall64, nil) == nil {
				s.Pending = false
				os.Remove(file64)
			}
		}
		s.Note = "计数未启用，系统可能不支持或权限不足。" + e.Error()
		if s.Pending {
			s.Note = "清理未确认，将自动重试。" + e.Error()
		}
		return *s
	}
	if !s.Enabled {
		s.Pending = false
		s.Note = "规则已清理"
		os.Remove(file64)
	} else if addresses == 0 {
		s.Note = "已开启，等待热点设备"
	} else {
		s.Note = fmt.Sprintf("已为 %d 个 IPv4 地址计数", addresses)
	}
	return *s
}
func stationCounts64(ap string, got map[rule64]uint64, clients map[string]string) []Station {
	totals := map[string]Station{}
	for r, n := range got {
		if r.AP != ap || clients[r.IP] != r.MAC || r.Dir != "up" {
			continue
		}
		down := r
		down.Dir = "down"
		v, ok := got[down]
		if !ok {
			continue
		}
		s := totals[r.MAC]
		s.MAC = r.MAC
		s.HasBytes = true
		s.Source = "独立 IPv4"
		s.Up += n
		s.Down += v
		totals[r.MAC] = s
	}
	var list []Station
	for _, v := range totals {
		list = append(list, v)
	}
	return list
}
func (o *owner64) peers(ap string) []Station {
	o.Lock()
	defer o.Unlock()
	if !o.state.Enabled {
		return nil
	}
	got, e := readCounts64(firewall64)
	if e != nil {
		return nil
	}
	clients, _ := topology63(ap)
	return stationCounts64(ap, got, clients)
}
func currentAP64() string {
	mu.Lock()
	buf := snapshot
	mu.Unlock()
	var v struct{ AP string }
	json.Unmarshal(buf, &v)
	return v.AP
}
