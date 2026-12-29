package main

import (
	"bufio"
	"hash/maphash"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Only account ongoing IPv4 NAT connections from neighbors on the hotspot.
// Store per-process fingerprints, not peer destinations or port numbers.
type flow63 struct {
	mac, dev string
	up, down uint64
}
type tracker63 struct {
	pairs      map[string]uint64
	ruleStatus string
	sync.Mutex
	seed   maphash.Seed
	ap     string
	last   time.Time
	prev   map[uint64]flow63
	totals map[string]Station
	outlet string
	source string
	cached []Station
}

var forwarded63 tracker63

func topology63(ap string) (map[string]string, map[string]string) {
	clients, exits := map[string]string{}, map[string]string{}
	raw, _ := tool62("ip", "-4", "neigh", "show", "dev", ap)
	for _, l := range strings.Split(raw, "\n") {
		f := strings.Fields(l)
		if len(f) < 4 || !net.ParseIP(f[0]).IsPrivate() {
			continue
		}
		for i, k := range f[:len(f)-1] {
			if k == "lladdr" {
				if m, e := net.ParseMAC(f[i+1]); e == nil && len(m) == 6 {
					clients[f[0]] = m.String()
				}
			}
		}
	}
	raw, _ = tool62("ip", "-4", "-o", "addr", "show")
	for _, l := range strings.Split(raw, "\n") {
		f := strings.Fields(l)
		if len(f) < 4 || f[2] != "inet" {
			continue
		}
		dev, _, _ := strings.Cut(f[1], "@")
		if dev == ap || !physical52.MatchString(dev) {
			continue
		}
		ip, _, e := net.ParseCIDR(f[3])
		if e != nil {
			continue
		}
		if old, ok := exits[ip.String()]; ok && old != dev {
			dev = ""
		}
		exits[ip.String()] = dev
	}
	return clients, exits
}
func (t *tracker63) parse(raw io.Reader, clients, exits map[string]string) (map[uint64]flow63, string) {
	rows := map[uint64]flow63{}
	if t.seed == (maphash.Seed{}) {
		t.seed = maphash.MakeSeed()
	}
	scan := bufio.NewScanner(io.LimitReader(raw, 4<<20))
	state := "无匹配的热点连接"
	for scan.Scan() {
		f := strings.Fields(scan.Text())
		if len(f) < 12 || f[0] != "ipv4" || (f[2] != "tcp" && f[2] != "udp") {
			continue
		}
		var src, dst, ports, bytes []string
		for _, k := range f {
			a, v, _ := strings.Cut(k, "=")
			switch a {
			case "src":
				src = append(src, v)
			case "dst":
				dst = append(dst, v)
			case "sport", "dport":
				ports = append(ports, v)
			case "bytes":
				bytes = append(bytes, v)
			}
		}
		if len(src) != 2 || len(dst) != 2 || len(ports) != 4 || clients[src[0]] == "" || exits[dst[1]] == "" || src[0] == dst[1] || dst[0] != src[1] {
			continue
		}
		if len(bytes) != 2 {
			state = "连接无字节计数"
			continue
		}
		up, e := strconv.ParseUint(bytes[0], 10, 64)
		down, e2 := strconv.ParseUint(bytes[1], 10, 64)
		if e != nil || e2 != nil {
			continue
		}
		id := maphash.String(t.seed, strings.Join([]string{f[2], src[0], dst[0], dst[1], strings.Join(ports, "/")}, "|"))
		rows[id] = flow63{clients[src[0]], exits[dst[1]], up, down}
		if len(rows) >= 4096 {
			break
		}
	}
	if scan.Err() != nil {
		return nil, "读取中断"
	}
	if len(rows) > 0 {
		state = "可读取 · 仅活跃 IPv4 转发"
	}
	return rows, state
}
func (t *tracker63) add(rows map[uint64]flow63) []Station {
	if t.totals == nil {
		t.totals = map[string]Station{}
	}
	active := map[string]bool{}
	used := map[string]bool{}
	for id, v := range rows {
		old, ok := t.prev[id]
		if !ok || old.dev != v.dev || old.mac != v.mac || old.down > v.down || old.up > v.up {
			old = v
		}
		s := t.totals[v.mac]
		s.MAC = v.mac
		s.Source = "IPv4 转发"
		s.HasBytes = true
		s.Up += v.up - old.up
		s.Down += v.down - old.down
		if v.down != old.down || v.up != old.up {
			used[v.dev] = true
		}
		if len(t.totals) < 256 || t.totals[v.mac].MAC != "" {
			t.totals[v.mac] = s
			active[v.mac] = true
		}
	}
	t.prev = rows
	var list []Station
	for mac := range active {
		list = append(list, t.totals[mac])
	}
	t.outlet = ""
	if len(used) == 1 {
		for d := range used {
			t.outlet = d
		}
	} else if len(used) > 1 {
		t.outlet = "多出口"
	}
	return list
}
func (t *tracker63) sample(ap string, diag map[string]string) []Station {
	t.Lock()
	defer t.Unlock()
	if ap != t.ap || time.Since(t.last) > 150*time.Second {
		t.prev = nil
		t.totals = nil
		t.pairs = nil
		t.outlet = ""
		t.last = time.Time{}
		t.ap = ap
	}
	if time.Since(t.last) >= 2*time.Second {
		var rows map[uint64]flow63
		t.source = "接口缺失或不可访问"
		f, err := os.Open("/proc/net/nf_conntrack")
		if err == nil {
			defer f.Close()
			clients, exits := topology63(ap)
			if len(clients) == 0 {
				t.source = "未读取到热点邻居"
			} else if len(exits) == 0 {
				t.source = "无可匹配出口地址"
			} else {
				rows, t.source = t.parse(f, clients, exits)
			}
		} else if os.IsPermission(err) {
			t.source = "权限不足"
		}
		t.cached = t.add(rows)
		raw, state := tool62("iptables", "-w", "1", "-t", "filter", "-n", "-v", "-x", "-L", "tetherctrl_counters")
		counts := pairs63(ap, raw)
		t.ruleStatus = state
		if state == "可读取" && len(counts) == 0 {
			t.ruleStatus = "无匹配热点接口"
		}
		observed := pairDelta63(t.pairs, counts)
		t.pairs = counts
		if observed != "" {
			if t.outlet != "" && t.outlet != observed {
				t.outlet = "多出口"
			} else {
				t.outlet = observed
			}
		}

		t.last = time.Now()
	}
	if diag != nil {
		diag["连接跟踪"] = t.source
		diag["转发计数链"] = t.ruleStatus
		diag["IPv4 转发出口"] = outletText63(t.outlet)
	}
	return t.cached
}
func outletText63(v string) string {
	switch v {
	case "":
		return "未观察到增量"
	case "多出口":
		return "观察到多个出口"
	}
	return v + " · 活跃转发增量"
}

// Android tethering accounting chains can expose interface pairs even
// when conntrack accounting is disabled. Never create or reset rules.
func pairs63(ap, raw string) map[string]uint64 {
	m := map[string]uint64{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 8 {
			continue
		}
		n, e := strconv.ParseUint(f[1], 10, 64)
		if e != nil {
			continue
		}
		for i := 4; i+1 < len(f); i++ {
			a, b := f[i], f[i+1]
			if a == ap && physical52.MatchString(b) && b != ap {
				m[b] += n
				break
			}
			if b == ap && physical52.MatchString(a) && a != ap {
				m[a] += n
				break
			}
		}
	}
	return m
}
func pairDelta63(prev, next map[string]uint64) string {
	out := ""
	for dev, n := range next {
		if old, ok := prev[dev]; ok && n > old {
			if out != "" {
				return "多出口"
			}
			out = dev
		}
	}
	return out
}
func (t *tracker63) evidence(ap string) string {
	t.Lock()
	defer t.Unlock()
	if ap == "" || t.ap != ap || time.Since(t.last) > 15*time.Second {
		return ""
	}
	return t.outlet
}
