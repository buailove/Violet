package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBasic(t *testing.T) {
	c := counters("wlan0: 100 0 0 0 0 0 0 0 130 0\nrmnet_data1: 200 1 0 0 0 0 0 0 300 0")
	if len(c) != 1 {
		t.Fatal(c)
	}
	var l Ledger
	l.step("2026-12-28", "boot", c)
	l.step("2026-12-28", "boot", map[string]Pair{"rmnet_data1": {240, 310}})
	if l.Daily != (Pair{40, 10}) {
		t.Fatal(l)
	}
	l.step("2026-12-29", "boot", c)
	if l.Daily != (Pair{}) || l.Monthly.Rx != 40 {
		t.Fatal(l)
	}
	l.step("2027-01-01", "boot2", c)
	if l.Monthly.Rx != 0 {
		t.Fatal(l)
	}
	if field(apRe, "  wlan1 - TetheredState - lastError = 0") != "wlan1" {
		t.Fatal()
	}
	key = strings.Repeat("a", 24)
	h := handler("127.0.0.1:8444")
	for _, code := range []int{401, 200} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "https://127.0.0.1:8444/status", nil)
		if code == 200 {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		h(w, r)
		if w.Code != code {
			t.Fatal(w.Code)
		}
	}
}
