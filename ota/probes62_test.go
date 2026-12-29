package main

import (
	"testing"
	"time"
)

func TestStationBackup62(t *testing.T) {
	for _, raw := range []string{"Station 02:00:00:00:00:01 (on wlan2)\n rx bytes:  888\n tx bytes:  2345\nStation 02:00:00:00:00:02\nrx bytes: 123", "02:00:00:00:00:01\nrx_bytes=888\ntx_bytes=2345\n02:00:00:00:00:02\nrx_bytes=12\ntx_bytes=-1"} {
		s := parse62(raw, "iw")
		if len(s) != 1 || s[0].Down != 2345 || s[0].Up != 888 || !s[0].HasBytes {
			t.Fatal(s)
		}
		var b stationBook
		var d day60
		b.step(&d, "day", "wlan0", s)
		s[0].Down += 500
		s[0].Source = "nl80211"
		b.step(&d, "day", "wlan0", s)
		if d.WiFi != 0 {
			t.Fatal("mixed counters")
		}
	}
}
func TestEstimates62(t *testing.T) {
	var b apBook61
	var d day60
	for i, v := range []string{"?wlan0", "?wlan0", "?rmnet_data2", "?rmnet_data2", "rmnet_data2", "rmnet_data2"} {
		b.step(&d, "wlan2", v, Pair{uint64(i * 10), 0}, true)
	}
	v := d.Interface
	if v.EstimatedWiFi != 10 || v.EstimatedCell != 10 || v.Cell != 10 || v.WiFi != 0 || v.Unknown != 20 {
		t.Fatal(v)
	}
}
func TestCharge62(t *testing.T) {
	q, mv := parseBattery62("  Max charging voltage: 9000000\n  Charge counter: 1230000\n  voltage: 4000\n")
	if q != 1230000 || mv != 4000 {
		t.Fatal(q, mv)
	}
	var b charge62
	now := time.Now()
	if b.sample(now, q, mv, "off") != 0 || b.sample(now.Add(time.Minute), q-10000, mv, "off") != 0 || b.sample(now.Add(2*time.Minute), q-20000, mv, "off") != 2.4 {
		t.Fatal(b)
	}
	if b.sample(now.Add(3*time.Minute), q, mv, "on") != 0 || b.sample(now.Add(6*time.Minute), 0, 0, "on") != 0 {
		t.Fatal("stale")
	}
}
