package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDeviceNotice73(t *testing.T) {
	h := &hub70
	old := h.record70
	defer func() { h.record70 = old }()
	h.Plan.Notify = true
	const event = "02-01 12:02 · 新出现设备 · 02:00:00:00:00:11"
	h.Events = []string{"外网探测恢复", event, "02-01 12:00 · 新出现设备 · 02:00:00:00:00:22"}
	if n, ok := latest70(); !ok || n != event {
		t.Fatal(n)
	}
	h.Lock()
	_, ok := latest70()
	h.Unlock()
	if ok {
		t.Fatal("busy reported as empty")
	}
	h.Plan.Notify = false
	if n, ok := latest70(); !ok || n != "" {
		t.Fatal("disabled")
	}
}

func TestPauseProtectsAP73(t *testing.T) {
	old := summary72()
	defer func() { clock72.Lock(); clock72.program72 = old; clock72.Unlock() }()
	clock72.Lock()
	clock72.Wake = time.Now().Unix() + 60
	clock72.Unlock()
	tr := apTrial{run: func(any) apResult { t.Fatal("touched AP"); return apResult{} }}
	w := httptest.NewRecorder()
	tr.handle(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"action":"save","ssid":"new","security":1}`)))
	if !strings.Contains(w.Body.String(), "定时暂停") {
		t.Fatal(w.Body.String())
	}
	if _, ok := handle72("rules72", policy72{}).(map[string]string); !ok {
		t.Fatal("changed pending wake")
	}
}

func TestRecoveryUnconfirmed73(t *testing.T) {
	tr := apTrial{file: t.TempDir() + "/ap", phase: "guest", run: func(any) apResult { return apResult{apConfig: apConfig{Running: true}, Error: "mismatch"} }}
	if tr.backup("original") != nil {
		t.Fatal("backup")
	}
	tr.expire(time.Now())
	if tr.phase != "failed" || read(tr.file) != "original" {
		t.Fatal("backup lost")
	}
	tr.run = func(any) apResult { return apResult{apConfig: apConfig{Running: true}} }
	tr.restore()
	if tr.phase != "" || read(tr.file) != "" {
		t.Fatal("retry")
	}
}
