package main

import (
	"math"
	"sync"
	"time"
)

type point64 struct {
	at    time.Time
	q, mv int64
	w     float64
	mode  string
}
type series64 []point64

var powerHistory64 series64

func (s *series64) push(p point64) {
	a := *s
	if len(a) > 0 {
		last := a[len(a)-1]
		if p.mode != last.mode || !p.at.After(last.at) || p.at.Sub(last.at) > 150*time.Second {
			a = nil
		}
	}
	a = append(a, p)
	for len(a) > 2 && p.at.Sub(a[1].at) >= 15*time.Minute {
		a = a[1:]
	}
	*s = a
}
func (s series64) mean(minutes int) map[string]any {
	r := map[string]any{"Seconds": 0}
	if len(s) < 2 {
		return r
	}
	end := s[len(s)-1].at
	start := end.Add(-time.Duration(minutes) * time.Minute)
	r["Seconds"] = int(end.Sub(s[0].at).Seconds())
	if s[0].at.After(start) {
		return r
	}
	var energy, net float64
	direct, charge := true, true
	for i := 1; i < len(s); i++ {
		a, b := s[i-1], s[i]
		if !b.at.After(start) {
			continue
		}
		dt := b.at.Sub(a.at).Seconds()
		part := dt
		if a.at.Before(start) {
			part = b.at.Sub(start).Seconds()
		}
		if a.w <= 0 || b.w <= 0 || a.w > 80 || b.w > 80 {
			direct = false
		}
		energy += part * (b.w + (a.w-b.w)*part/dt/2)
		if a.q <= 0 || b.q <= 0 || a.q > 20000000 || b.q > 20000000 || a.mv < 2000 || b.mv < 2000 || a.mv > 5500 || b.mv > 5500 {
			charge = false
		}
		net += float64(b.q-a.q) * float64(a.mv+b.mv) * 0.5 * 3600 / 1e9 * part / dt
	}
	seconds := float64(minutes * 60)
	if direct {
		r["Watts"] = energy / seconds
		r["Source"] = "传感器平均"
	} else if v := math.Abs(net) / seconds; charge && v >= 0.001 && v <= 60 {
		r["Watts"] = v
		r["Source"] = "电荷净变化估算"
	} else {
		r["Source"] = "暂无有效变化"
	}
	return r
}

type exit64 struct {
	sync.Mutex
	ap        string
	prev, own map[string]uint64
	samples   []string
	at        time.Time
}

var routeWindow64 exit64

func (x *exit64) record(ap string, c, own map[string]uint64, now time.Time) {
	x.Lock()
	defer x.Unlock()
	if ap == "" || x.ap != ap || now.Sub(x.at) > 35*time.Second {
		x.prev = nil
		x.own = nil
		x.samples = nil
	}
	observed := pairDelta63(x.prev, c)
	second := pairDelta63(x.own, own)
	if second != "" {
		if observed != "" && observed != second {
			observed = "多出口"
		} else {
			observed = second
		}
	}
	if ap != "" && x.ap == ap && !x.at.IsZero() && now.Sub(x.at) <= 35*time.Second {
		x.samples = append(x.samples, observed)
		if len(x.samples) > 6 {
			x.samples = x.samples[1:]
		}
	}
	x.prev = c
	x.own = own
	x.at = now
	x.ap = ap
}
func (x *exit64) summary(ap string, now time.Time) map[string]any {
	x.Lock()
	defer x.Unlock()
	label := "采样中"
	active := 0
	dev := ""
	n := 0
	if x.ap == ap && ap != "" && now.Sub(x.at) <= 35*time.Second {
		n = len(x.samples)
		for _, s := range x.samples {
			if s == "" {
				continue
			}
			active++
			if dev == "" {
				dev = s
			} else if dev != s {
				dev = "多出口"
			}
		}
		if n > 0 {
			label = "未观察到增量"
		}
		if active > 0 {
			label = dev + " · 待确认"
		}
		if active >= 2 {
			label = dev + " · 连续采样"
		}
		if dev == "多出口" {
			label = "多出口或线路切换"
		}
		if n > 0 && x.samples[n-1] == "" && active > 0 {
			label = dev + " · 最近有流量，当前空闲"
		}
	}
	return map[string]any{"Label": label, "Active": active, "Samples": n}
}
func watchExit64() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		ap := currentAP64()
		if !ap62.MatchString(ap) {
			routeWindow64.record("", nil, nil, time.Now())
			continue
		}
		raw, _ := tool62("iptables", "-w", "1", "-t", "filter", "-n", "-v", "-x", "-L", "tetherctrl_counters")
		var own map[string]uint64
		if owner.info().Enabled {
			if got, e := readCounts64(firewall64); e == nil {
				own = map[string]uint64{}
				for r, n := range got {
					if r.AP == ap && (r.Dir == "out" || r.Dir == "in") {
						own[r.IP] += n
					}
				}
			}
		}
		routeWindow64.record(ap, pairs63(ap, raw), own, time.Now())
	}
}
