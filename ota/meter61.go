package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"
)

type totals61 struct {
	EstimatedWiFi, EstimatedCell uint64
	WiFi, Cell, Unknown          uint64
	Ready                        bool
}
type apBook61 struct {
	name, date, route string
	prev              Pair
}

func (b *apBook61) step(d *day60, ap, route string, p Pair, ok bool) {
	if !ok || ap == "" {
		*b = apBook61{}
		return
	}
	if b.name == ap && b.date == d.Date && p.Rx >= b.prev.Rx && p.Tx >= b.prev.Tx {
		n := (p.Rx - b.prev.Rx) + (p.Tx - b.prev.Tx)
		v := &d.Interface
		v.Ready = true
		switch {
		case route != b.route:
			v.Unknown += n
		case strings.HasPrefix(route, "?wlan") || strings.HasPrefix(route, "?swlan"):
			v.EstimatedWiFi += n
		case strings.HasPrefix(route, "?") && physical52.MatchString(route[1:]):
			v.EstimatedCell += n
		case strings.HasPrefix(route, "wlan") || strings.HasPrefix(route, "swlan"):
			v.WiFi += n
		case physical52.MatchString(route):
			v.Cell += n
		default:
			v.Unknown += n
		}
	}
	*b = apBook61{ap, d.Date, route, p}
}
func counters61(ap string) (Pair, bool) {
	if ap == "" {
		return Pair{}, false
	}
	base := "/sys/class/net/" + ap + "/statistics/"
	rx, a := strconv.ParseUint(read(base+"rx_bytes"), 10, 64)
	tx, b := strconv.ParseUint(read(base+"tx_bytes"), 10, 64)
	return Pair{Rx: rx, Tx: tx}, a == nil && b == nil
}

func power61(out map[string]any, get func(string) string) {
	const root = "/sys/class/power_supply/"
	out["Status"] = get(root + "battery/status")
	value := func(k string) int64 {
		n, e := strconv.ParseInt(get(root+k), 10, 64)
		if e != nil || n < -100000000 || n > 100000000 {
			return 0
		}
		if n < 0 {
			return -n
		}
		return n
	}
	for _, dev := range []string{"battery", "bms"} {
		if w := value(dev + "/power_now"); w >= 10000 && w <= 80000000 {
			out["Watts"] = float64(w) / 1e6
			out["PowerSource"] = dev + "/power_now"
			return
		}
	}
	var voltage int64
	for _, dev := range []string{"battery", "bms"} {
		v := value(dev + "/voltage_now")
		if v >= 2000000 && v <= 5500000 {
			voltage = v
			break
		}
	}
	for _, k := range []string{"battery/current_now", "bms/current_now", "battery/current_avg", "bms/current_avg"} {
		i := value(k)
		if i >= 1 && i <= 15000000 && voltage > 0 {
			out["Watts"] = float64(i*voltage) / 1e12
			out["PowerSource"] = k
			return
		}
	}
}

var live61 struct {
	sync.Mutex
	at    time.Time
	value any
	ap    string
}

func samplePeers61() any {
	live61.Lock()
	defer live61.Unlock()
	var s struct{ AP string }
	mu.Lock()
	buf := snapshot
	mu.Unlock()
	json.Unmarshal(buf, &s)
	if live61.ap == s.AP && time.Since(live61.at) < 2*time.Second {
		return live61.value
	}
	peers, ok := collect62(s.AP, nil)
	live61.at = time.Now()
	live61.ap = s.AP
	live61.value = map[string]any{"at": live61.at.UnixMilli(), "ap": s.AP, "ok": ok, "peers": peers}
	return live61.value
}
