package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFixed79(t *testing.T) {
	var task task79
	now := time.Unix(90, 0)
	var called []string
	do := func(op, ip, ticket string) map[string]string {
		return task.handle(op, ip, ticket, now, func(v string, n uint64) { called = append(called, v) })
	}
	key := do("prepareReboot79", "a", "")["ticket"]
	if key == "" {
		t.Fatal("ticket")
	}
	for _, r := range []map[string]string{do("reboot79", "b", key), do("recover79", "a", key), do("reboot79", "a", ""), do("other", "a", key)} {
		if r["error"] == "" {
			t.Fatal(r)
		}
	}
	now = now.Add(46 * time.Second)
	if do("reboot79", "a", key)["error"] == "" {
		t.Fatal("expired")
	}
	key = do("prepareReboot79", "a", "")["ticket"]
	do("reboot79", "a", key)
	if !task.pending || len(called) != 1 || do("check79", "a", "")["pending"] != "yes" {
		t.Fatal("pending")
	}
	do("cancel79", "a", "")
	now = now.Add(time.Minute)
	if task.pending || do("reboot79", "a", key)["error"] == "" {
		t.Fatal("cancel or replay")
	}
	key = do("prepareAP79", "a", "")["ticket"]
	do("recover79", "a", key)
	do("wake79", "a", "")
	if len(called) != 2 || called[1] != "recover79" {
		t.Fatal("overlap")
	}
	task.busy = false
	now = now.Add(time.Minute)
	do("wake79", "a", "")
	if len(called) != 3 || called[2] != "wake79" {
		t.Fatal("wake")
	}
}
func TestGate79(t *testing.T) {
	orig := passFile
	defer func() { passFile = orig }()
	passFile = t.TempDir() + "/password"
	os.WriteFile(passFile, []byte("test-only-password"), 0600)
	h := handler("localhost")
	for _, auth := range []bool{false, true} {
		r := httptest.NewRequest("POST", "https://localhost/enhance", strings.NewReader(`{"action":"check79"}`))
		if auth {
			r.Header.Set("Authorization", "Bearer test-only-password")
		}
		w := httptest.NewRecorder()
		h(w, r)
		if !auth && w.Code != 401 || auth && (w.Code != 200 || !strings.Contains(w.Body.String(), "message")) {
			t.Fatal(w.Code, w.Body)
		}
	}
}
