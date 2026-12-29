package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAPValidation(t *testing.T) {
	good := apInput{SSID: "测试;热点", Password: "abc;1234", Band: 2, Security: 2}
	if !good.valid() {
		t.Fatal("valid")
	}
	for _, v := range []string{"", "   ", "bad\n", strings.Repeat("中", 11)} {
		q := good
		q.SSID = v
		if q.valid() {
			t.Fatal("ssid")
		}
	}
	for _, v := range []string{"ab", "1234567\n", strings.Repeat("x", 64), "        "} {
		q := good
		q.Password = v
		if q.valid() {
			t.Fatal("password")
		}
	}
	good.Password = ""
	if !good.valid() {
		t.Fatal("preserve")
	}
	good.Security = 0
	if good.valid() {
		t.Fatal("no open access")
	}
}
func TestAPTransaction(t *testing.T) {
	var restored bool
	tr := apTrial{file: t.TempDir() + "/pending"}
	tr.run = func(v any) apResult {
		switch q := v.(type) {
		case apInput:
			if q.Action == "prepare" {
				return apResult{Backup: "prior", Target: "next"}
			}
		case map[string]string:
			if q["action"] == "restore" {
				restored = q["backup"] == "prior"
			}
		}
		return apResult{apConfig: apConfig{SSID: "sample", Running: true}, Password: "sensitive"}
	}
	send := func(data string) string {
		w := httptest.NewRecorder()
		tr.handle(w, httptest.NewRequest("POST", "/hotspot", strings.NewReader(data)))
		if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
			t.Fatal("reply")
		}
		return w.Body.String()
	}
	if strings.Contains(send(`{"action":"read"}`), "sensitive") {
		t.Fatal("secret leak")
	}
	if !strings.Contains(send(`{"action":"share"}`), "sensitive") {
		t.Fatal("explicit share")
	}
	if !strings.Contains(send(`{"action":"save","ssid":"new","security":1}`), "applying") {
		t.Fatal("save")
	}
	info, e := os.Stat(tr.file)
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal("permissions")
	}
	if !strings.Contains(send(`{"action":"keep"}`), "applying") {
		t.Fatal("early commit")
	}
	for end := time.Now().Add(4 * time.Second); ; {
		tr.Lock()
		p := tr.phase
		tr.Unlock()
		if p == "trial" {
			break
		}
		if time.Now().After(end) {
			t.Fatal(p)
		}
		time.Sleep(50 * time.Millisecond)
	}
	tr.expire(time.Now().Add(181 * time.Second))
	if !restored || tr.phase != "" {
		t.Fatal("timeout")
	}
	if err := tr.backup("prior"); err != nil {
		t.Fatal(err)
	}
	tr.phase = "trial"
	tr.deadline = time.Now().Add(time.Minute)
	if !strings.Contains(send(`{"action":"keep"}`), "保留") {
		t.Fatal("keep")
	}
	if _, e = os.Stat(tr.file); !os.IsNotExist(e) {
		t.Fatal("backup retained")
	}
	if err := tr.backup("prior"); err != nil {
		t.Fatal(err)
	}
	tr.run = func(any) apResult { return apResult{Error: "test"} }
	tr.restore()
	if tr.phase != "failed" || read(tr.file) != "prior" {
		t.Fatal("retry")
	}
}
