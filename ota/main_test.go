package main

import (
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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
	key := strings.Repeat("a", 24)
	passFile = t.TempDir() + "/password"
	os.WriteFile(passFile, []byte(key), 0600)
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
func TestLive(t *testing.T) {
	dir := t.TempDir()
	passFile = dir + "/password"
	certFile = dir + "/cert"
	os.WriteFile(passFile, []byte("example-local-test"), 0600)
	oldServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer example-local-test" {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"ip":"192.0.2.1","monitor":true,"up":"wlan0","today":{"Down":22000000,"Up":4400000},"auto":true,"clash":true,"agh":true,"charge":true,"hi":80,"lo":65,"cpu":4,"level":"55","used":3000000,"total":5300000,"temp":151,"status":"Discharging","health":"Good","clients":[{"ip":"192.0.2.10","state":"REACHABLE","mac":"02:00:00:00:00:01"}],"samples":[{"T":1798469946000,"D":0,"U":0},{"T":1798469952000,"D":90000,"U":19000},{"T":1798469958000,"D":175000,"U":51000},{"T":1798469964000,"D":200000,"U":66000},{"T":1798469970000,"D":400000,"U":118000},{"T":1798469976000,"D":600000,"U":153000},{"T":1798469982000,"D":709000,"U":176000},{"T":1798469988000,"D":1050000,"U":269000},{"T":1798469994000,"D":1310000,"U":364000},{"T":1798470000000,"D":1430000,"U":443000}],"ts":1798470000000}`)
	}))
	defer oldServer.Close()
	endpoint = oldServer.URL + "/api"
	os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: oldServer.Certificate().Raw}), 0600)
	snapshot = []byte(`{"ready":false,"sim":"ABSENT,ABSENT","ap":"wlan2","up":"wlan0","radio":{},"today":{"Rx":0,"Tx":0},"month":{"Rx":0,"Tx":0},"history":[{"date":"12-29","bytes":0,"valid":true}],"time":"12-29 01:10","saved":true}`)
	h := handler("127.0.0.1:29744")
	for _, v := range []struct {
		path, body string
		code       int
	}{{"api", "{}", 200}, {"api", "BAD", 400}, {"shell", "", 404}, {"stage", "garbage", 404}, {"ota", "garbage", 400}, {"status", "", 200}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "http://127.0.0.1:29744/"+v.path, strings.NewReader(v.body))
		r.Header.Set("Authorization", "Bearer example-local-test")
		h(w, r)
		if w.Code != v.code {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
	}
	if ready("NOT_READY,ABSENT") || !ready("ABSENT,LOADED") {
		t.Fatal()
	}
	m := radio(" mSignalStrength=CellSignalStrengthLte: rssi=-85 rsrp=-98 rsrq=-13\n mServiceState=CellIdentityLte:{ mCi=555 mPci=101 mEarfcn=1200 mBands=[3] }")
	if m["cell"] != 555 || m["pci"] != 101 || m["rsrp"] != -98 || m["band"] != 3 {
		t.Fatal(m)
	}
	if os.Getenv("DEMO") == "1" {
		http.ListenAndServe("127.0.0.1:29744", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { r.Header.Del("Origin"); h(w, r) }))
	}
}

func TestJournal(t *testing.T) {
	var j journal
	j.observe("a", "wlan2", "null", true)
	j.observe("b", "wlan2", "null", true)
	if len(j.events) != 1 {
		t.Fatal(j)
	}
	for i := 0; i < 15; i++ {
		j.observe("now", "wlan2", fmt.Sprint(i), true)
	}
	if len(j.events) != 12 || !strings.HasSuffix(j.events[0], "14") {
		t.Fatal(j)
	}
}
func TestSkipIdentical(t *testing.T) {
	t.Chdir(t.TempDir())
	var disk writer
	l := Ledger{Day: "2026-12-29"}
	if !disk.save(l) {
		t.Fatal()
	}
	os.Mkdir("new.json", 0700)
	if !disk.save(l) {
		t.Fatal("rewrote identical data")
	}
	l.Monthly.Tx++
	if disk.save(l) {
		t.Fatal("write should fail")
	}
	os.Remove("new.json")
	if !disk.save(l) || !strings.Contains(read("usage.json"), "\"Tx\":1") {
		t.Fatal("retry")
	}
}
