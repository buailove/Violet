package main

import (
	"crypto/x509"
	"encoding/pem"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBoot78(t *testing.T) {
	r := apResult{apConfig: apConfig{Security: 1, SSID: "Violet", Running: true}}
	key := digest([]byte("Violet"))
	if choose78(r, "wlan1", true, 0, key) != "refresh" {
		t.Fatal("idle")
	}
	for _, v := range []string{choose78(r, "wlan1", true, 1, key), choose78(r, "wlan1", false, 0, key), choose78(r, "wlan1", true, 0, "changed"), choose78(r, "", false, 0, key)} {
		if v != "skip" {
			t.Fatal(v)
		}
	}
	r.Running = false
	if choose78(r, "", false, 0, key) != "wake" {
		t.Fatal("off")
	}
	r.Security = 0
	if choose78(r, "", false, 0, key) != "skip" {
		t.Fatal("unsecured")
	}
	v := program72{Rules: policy72{Enabled: true, Off: 1320, On: 420}}
	if !quiet78(v, 0) || !quiet78(v, 1320) || quiet78(v, 420) {
		t.Fatal("midnight")
	}
	v.Rules.Off = 60
	if quiet78(v, 0) || !quiet78(v, 60) || quiet78(v, 420) {
		t.Fatal("day")
	}
	v.Wake = 1
	if !quiet78(v, 900) {
		t.Fatal("pending")
	}
}
func TestCert78(t *testing.T) {
	s := httptest.NewTLSServer(nil)
	defer s.Close()
	c := s.TLS.Certificates[0]
	path := filepath.Join(t.TempDir(), "server")
	b, e := x509.MarshalPKCS8PrivateKey(c.PrivateKey)
	if e != nil {
		t.Fatal(e)
	}
	os.WriteFile(path+".pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Certificate[0]}), 0600)
	os.WriteFile(path+".key", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: b}), 0600)
	os.WriteFile(path+".txt", []byte("wrong"), 0600)
	if pair78(path) != nil {
		t.Fatal("pin mismatch")
	}
	os.WriteFile(path+".txt", []byte(strings.ToUpper(digest(c.Certificate[0]))+"\n"), 0600)
	if pair78(path) == nil {
		t.Fatal("valid pair")
	}
	os.WriteFile(path+".key", []byte("partial"), 0600)
	if pair78(path) != nil {
		t.Fatal("partial")
	}
}
func TestLedger78(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.json")
	os.WriteFile(path, []byte(`{"Day":"broken",`), 0600)
	l, ok := history78(path)
	f, _ := filepath.Glob(path + ".invalid-*")
	if !ok || len(f) != 1 || l.Day != "" || read(f[0]) != `{"Day":"broken",` {
		t.Fatal("backup")
	}
	os.WriteFile(path, []byte(`{"Day":"valid"}`), 0600)
	if l, ok := history78(path); !ok || l.Day != "valid" {
		t.Fatal(l)
	}
}
func TestOutage78(t *testing.T) {
	q := quality60{Ping: -1, Loss: -1}
	if outage78(q) {
		t.Fatal("unknown")
	}
	q.Loss = 100
	if !outage78(q) {
		t.Fatal("down")
	}
	q.Online = true
	if outage78(q) {
		t.Fatal("up")
	}
}
