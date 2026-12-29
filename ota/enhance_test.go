package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEnhance60(t *testing.T) {
	if !(settings60{Hot: 40, Threshold: -75, Day: 1, Hour: -1}).valid() || (settings60{Hot: 40, Threshold: -75, Day: 29}).valid() {
		t.Fatal("settings")
	}
	w := httptest.NewRecorder()
	enhanced(w, httptest.NewRequest("POST", "/enhance", strings.NewReader(`{"action":"delay","node":"../admin"}`)))
	if !strings.Contains(w.Body.String(), "error") {
		t.Fatal("invalid name")
	}
	if radio("mCellInfo=CellInfoLte mRegistered=YES CellIdentityLte:{ mTac=22 mPci=5 mBands=[3] }")["pci"] != 5 {
		t.Fatal("cell")
	}
}
func TestTraffic60(t *testing.T) {
	var b stationBook
	var d day60
	for i, r := range []string{"wlan0", "wlan0", "rmnet_data2", "rmnet_data2", ""} {
		b.step(&d, "2026-12-29", r, []Station{{MAC: "a", Down: uint64(i * 20), HasBytes: true}})
	}
	if d.WiFi != 20 || d.Cell != 20 || d.Unknown != 40 || d.Clients["a"] != 80 {
		t.Fatal(d)
	}
	b.step(&d, "2026-12-30", "wlan0", nil)
	if len(d.Clients) != 0 {
		t.Fatal(d)
	}
	l := Ledger{History: map[string]Pair{"2026-12-28": {Rx: 20}, "2026-12-27": {Rx: 10}}, Daily: Pair{Rx: 5}}
	x := l.summary60(time.Date(2027, 1, 1, 2, 0, 0, 0, time.UTC), 28)
	if x["Total"].(Pair).Rx != 25 || x["Start"] != "2026-12-28" || x["Missing"] != 3 {
		t.Fatal(x)
	}
}

func TestWeak60(t *testing.T) {
	original := options60()
	defer func() { enhancements.config = original }()
	enhancements.config.Weak = true
	h := homePolicy{chosen: familyWiFi{ID: 2, Name: "home", Security: "wpa2-psk"}}
	raw := "Wifi is enabled\nWifi is connected to home\nRSSI: -85"
	run := func(k string, a ...string) string {
		if k == "settings" {
			return "0"
		}
		return raw
	}
	count := 0
	join := func(q any) apResult {
		if q.(map[string]any)["action"] != "weakLeave" {
			t.Fatal(q)
		}
		count++
		return apResult{Join: "left"}
	}
	n := time.Now()
	for i, data := range []string{"1", "1", "0", "1", "1", "1", "1", "1", "1"} {
		h.check(n.Add(time.Duration(i)*30*time.Second), "wlan0", true, data, run, join)
		if i < 5 && count != 0 {
			t.Fatal("premature disconnect")
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
}

func TestClash60(t *testing.T) {
	for _, code := range []int{401, 403, 404, 500, 504} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
		c := subController{s.URL, "wrong"}
		err := c.call(context.Background(), "GET", "/proxies/example/delay?timeout=4000", nil, nil)
		s.Close()
		if err == nil || errors.Is(err, errNodeTimeout) != (code == 504) {
			t.Fatal(code, err)
		}
	}
}
