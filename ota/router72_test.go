package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRouter72(t *testing.T) {
	p := policy72{Enabled: true, Off: 1380, On: 420, Trusted: []string{"02:12:34:56:78:90"}}
	if !valid72(p) {
		t.Fatal("night")
	}
	now := time.Date(2026, 12, 30, 23, 0, 20, 0, time.FixedZone("CN", 28800))
	v := program72{Rules: p}
	if !due72(v, now) || due72(v, now.Add(time.Minute)) {
		t.Fatal("schedule")
	}
	v.Day = "2026-12-30"
	if due72(v, now) || !due72(v, now.Add(24*time.Hour)) {
		t.Fatal("duplicate")
	}
	p.On = 1382
	if valid72(p) {
		t.Fatal("short")
	}
	p.On = 800
	if valid72(p) {
		t.Fatal("long")
	}
	p.On = 20
	p.Trusted = []string{"ff:ff:ff:ff:ff:ff"}
	if valid72(p) {
		t.Fatal("invalid MAC")
	}
	if interval72(true, false, "80", "Discharging") != 90 || interval72(false, false, "18", "Discharging") != 60 || interval72(false, false, "80", "Charging") != 30 || interval72(false, true, "90", "Charging") != 60 {
		t.Fatal("adaptive")
	}
	s := radio72(map[string]int{"rsrp": -93, "rsrq": -12, "band": 28}, "test")
	if !strings.Contains(s, "B28") || !strings.Contains(s, "-93 dBm") || strings.Contains(s, "PCI") {
		t.Fatal(s)
	}
}
func TestGuest72(t *testing.T) {
	a := apInput{SSID: "guest", Password: "test-long-123", Security: 1, Guest: 15, Isolate: 1}
	if !a.valid() {
		t.Fatal("guest")
	}
	a.Guest = 14
	if a.valid() {
		t.Fatal("duration")
	}
	a.Guest = 30
	a.Password = ""
	if a.valid() {
		t.Fatal("password reuse")
	}
	a.Password = "test-long-123"
	a.Isolate = 5
	if a.valid() {
		t.Fatal("isolation")
	}
	tr := apTrial{file: t.TempDir() + "/guest", guest: 15, phase: "applying"}
	restore := false
	tr.run = func(v any) apResult {
		r := v.(map[string]string)
		if r["action"] == "restore" {
			restore = r["backup"] == "original"
		}
		return apResult{apConfig: apConfig{Running: true}}
	}
	if tr.backup("original") != nil {
		t.Fatal("backup")
	}
	tr.apply("original", "temp")
	if tr.phase != "guest" || time.Until(tr.deadline) < 14*time.Minute {
		t.Fatal("incorrect expiry")
	}
	w := httptest.NewRecorder()
	tr.handle(w, httptest.NewRequest("POST", "/hotspot", strings.NewReader(`{"action":"keep"}`)))
	if tr.phase != "guest" {
		t.Fatal("permanent guest")
	}
	tr.expire(tr.deadline.Add(time.Second))
	if !restore || tr.phase != "" {
		t.Fatal("restore")
	}
	if _, e := os.Stat(tr.file); !os.IsNotExist(e) {
		t.Fatal("cleanup")
	}
}
