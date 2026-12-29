package main

import (
	"strings"
	"testing"
	"time"
)

func TestNAT63(t *testing.T) {
	var a tracker63
	raw := "ipv4 2 tcp 6 120 ESTABLISHED src=192.168.7.2 dst=192.0.2.1 sport=40100 dport=443 packets=1 bytes=90 src=192.0.2.1 dst=10.1.1.2 sport=443 dport=40100 packets=2 bytes=160 [ASSURED]"
	read := func(s string) map[uint64]flow63 {
		v, _ := a.parse(strings.NewReader(s), map[string]string{"192.168.7.2": "mac"}, map[string]string{"10.1.1.2": "wlan0"})
		return v
	}
	for _, s := range []string{strings.Replace(raw, "bytes=90", "", 1), strings.Replace(raw, "192.168.7.2", "192.168.7.3", 1), strings.Replace(raw, "10.1.1.2", "10.1.1.3", 1)} {
		if len(read(s)) != 0 {
			t.Fatal("unrelated")
		}
	}
	if v := a.add(read(raw)); len(v) != 1 || v[0].Down != 0 || a.outlet != "" {
		t.Fatal(v)
	}
	next := strings.Replace(strings.Replace(raw, "bytes=160", "bytes=460", 1), "bytes=90", "bytes=110", 1)
	if v := a.add(read(next)); v[0].Down != 300 || v[0].Up != 20 || a.outlet != "wlan0" {
		t.Fatal(v)
	}
	if v := a.add(read(raw)); v[0].Down != 300 || a.outlet != "" {
		t.Fatal("reset")
	}
	a.add(nil)
	if v := a.add(read(next)); v[0].Up != 20 {
		t.Fatal("gap")
	}
	a.ap = "wlan2"
	a.last = time.Now()
	a.outlet = "wlan0"
	if a.evidence("wlan3") != "" {
		t.Fatal("stale")
	}
}
func TestForwardRules63(t *testing.T) {
	r := pairs63("wlan2", " 1 120 RETURN all -- wlan2 wlan0 0.0.0.0/0 0.0.0.0/0\n 1 23 RETURN all -- wlan0 wlan2 0 0\n1 44 RETURN all -- wlan1 rmnet_data2 0 0")
	if len(r) != 1 || r["wlan0"] != 143 {
		t.Fatal(r)
	}
	if pairDelta63(nil, r) != "" || pairDelta63(map[string]uint64{"wlan0": 144}, r) != "" {
		t.Fatal("baseline")
	}
	if pairDelta63(map[string]uint64{"wlan0": 2}, r) != "wlan0" {
		t.Fatal("missing increment")
	}
	r["rmnet_data2"] = 2
	if pairDelta63(map[string]uint64{"wlan0": 2, "rmnet_data2": 1}, r) != "多出口" {
		t.Fatal("multiple")
	}
}
func TestSensor63(t *testing.T) {
	for _, x := range []struct {
		raw string
		w   float64
	}{{"1", 0}, {"-1", 0}, {"-3500", .0035}, {"1300000", 1.3}, {"100000000", 0}, {"unknown", 0}} {
		w, _ := sensor63(func(k string) string {
			if k == root62+"bms/power_now" {
				return x.raw
			}
			return ""
		})
		if w != x.w {
			t.Fatal(x, w)
		}
	}
	if !strings.Contains(raw63("power_now", -1), "未采用") || !strings.Contains(raw63("power_now", 3450000), "3.450 W") {
		t.Fatal("units")
	}
}
