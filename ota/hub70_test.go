package main

import (
	"strings"
	"testing"
	"time"
)

func TestCards70(t *testing.T) {
	level := 4
	used := int64(10 << 30)
	a := card70{Slot: 1, ID: 12, Default: true, Ready: true, Data: true, Used: &used}
	b := card70{Slot: 2, ID: 37, Ready: true, Level: &level}
	p := plan70{Primary: 2, Auto: true, Return: true, IDs: [2]int{12, 37}}
	if c, d, ok := pair70([]card70{b, a}); !ok || c.ID != 12 || d.ID != 37 {
		t.Fatal("order")
	}
	if _, _, ok := pair70([]card70{a, a}); ok {
		t.Fatal("duplicate")
	}
	if decide70(p, a, b, 2, 4, 2) != "" {
		t.Fatal("early")
	}
	for _, z := range [][3]int{{3, 0, 0}, {0, 5, 0}, {0, 0, 3}} {
		if decide70(p, a, b, z[0], z[1], z[2]) == "" {
			t.Fatal(z)
		}
	}
	p.Quota[0] = 10
	if decide70(p, a, b, 0, 0, 0) == "" {
		t.Fatal("quota")
	}
	p.Quota[1] = 2
	if decide70(p, a, b, 3, 5, 4) != "" {
		t.Fatal("unknown remaining")
	}
	b.Used = &used
	if decide70(p, a, b, 3, 5, 4) != "" {
		t.Fatal("exhausted")
	}
	p.Quota[1] = 0
	b.Ready = false
	if decide70(p, a, b, 3, 5, 4) != "" {
		t.Fatal("roaming")
	}
	b.Ready = true
	b.ID++
	if decide70(p, a, b, 3, 5, 4) != "" {
		t.Fatal("sim replaced")
	}
	if cellular70("") || cellular70("wlan0") || cellular70("tun0") || !cellular70("rmnet_data1") {
		t.Fatal("upstream")
	}
}
func TestGuards70(t *testing.T) {
	p := plan70{Primary: 1, Heal: true, Restart: true}
	if !p.valid() || !rebootOK70(p, 8, 100000, 1, 1, true, true) {
		t.Fatal("eligible")
	}
	if rebootOK70(p, 7, 100000, 0, 0, true, true) || rebootOK70(p, 9, 100000, 0, 20000, true, true) || rebootOK70(p, 9, 100000, 0, 0, false, true) || rebootOK70(p, 9, 100000, 0, 0, true, false) {
		t.Fatal("guard")
	}
	p.Heal = false
	if p.valid() {
		t.Fatal("restart needs opt in")
	}
	d := time.Date(2026, 12, 1, 7, 0, 0, 0, time.UTC)
	if time.UnixMilli(start70(d, 18)).UTC().Day() != 18 || time.UnixMilli(start70(d, 18)).UTC().Month() != 11 {
		t.Fatal("cycle")
	}
	if !channel70(2, 149, 32) || !channel70(1, 13, 99) || channel70(1, 149, 0) || channel70(0, 6, 0) || channel70(2, 52, 0) || channel70(2, 40, 33) {
		t.Fatal("channel")
	}
	if !strings.Contains(survey70([]air70{{2412, -30}, {2437, -80}}), "信道 11") {
		t.Fatal("scan")
	}
}
