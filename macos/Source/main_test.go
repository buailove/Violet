package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPanel(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer mock" || r.Header.Get("Origin") != "https://"+r.Host || r.URL.Path != "/api" {
			t.Error("headers/path")
		}
		w.Write([]byte("{}"))
	}))
	defer s.Close()
	good := fmt.Sprintf("%x", sha256.Sum256(s.Certificate().Raw))
	a := &app{host: "127.0.0.1:12345", token: "token"}
	send := func(origin, token, path string) int {
		r := httptest.NewRequest("POST", "http://"+a.host+path, strings.NewReader("{}"))
		r.Header.Set("Origin", origin)
		r.Header.Set("X-Violet", token)
		r.Header.Set("X-Device", "id")
		r.Header.Set("Authorization", "Bearer mock")
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w.Code
	}
	origin := "http://" + a.host
	a.active.Store(&target{&vault{}, s.URL, "id", pinned("127.0.0.1", strings.Repeat("0", 64))})
	if send(origin, "token", "/api") != 502 || calls.Load() != 0 {
		t.Fatal("untrusted TLS")
	}
	a.active.Store(&target{&vault{}, s.URL, "id", pinned("127.0.0.1", good)})
	if send(origin, "wrong", "/api") != 403 || send("https://other.invalid", "token", "/api") != 403 || send(origin, "token", "/other") != 403 || send(origin, "token", "/api") != 200 || calls.Load() != 1 {
		t.Fatal("proxy")
	}
	if valid("8.8.8.8") || valid("127.0.0.1") || valid("10.1.1.1:80") || !valid("10.1.1.1") || !valid("100.64.1.1") {
		t.Fatal("address")
	}
}

func TestRemember(t *testing.T) {
	old := security
	defer func() { security = old }()
	var data string
	const pass = "demo-test-only"
	security = func(input string, args ...string) (string, error) {
		if strings.Contains(strings.Join(args, " "), pass) {
			t.Fatal("password in argv")
		}
		switch args[0] {
		case "-i":
			f := strings.Fields(input)
			data = f[len(f)-1]
		case "find-generic-password":
			return data, nil
		case "delete-generic-password":
			data = ""
		}
		return "", nil
	}
	v := &vault{account: "demo"}
	if v.restore() != "" || !v.save(pass) {
		t.Fatal("save")
	}
	token := v.restore()
	if token == "" || token == pass || v.auth("Bearer "+token) != "Bearer "+pass {
		t.Fatal("restore")
	}
	if !v.forget() || v.auth("Bearer "+token) == "Bearer "+pass || v.restore() != "" {
		t.Fatal("forget")
	}
}
