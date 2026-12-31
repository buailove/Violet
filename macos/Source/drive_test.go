package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestDrive(t *testing.T) {
	d := t.TempDir()
	old := chooseFiles
	defer func() { chooseFiles = old }()
	chooseFiles = func(_ context.Context, get, photo bool) ([]string, error) {
		if get {
			return []string{d}, nil
		}
		return []string{d + "/a", d + "/b"}, nil
	}
	os.WriteFile(d+"/a", []byte("abc"), 0600)
	os.WriteFile(d+"/b", make([]byte, 4194305), 0600)
	chunks := 0
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer demo" {
			t.Error("auth")
		}
		switch r.URL.Path {
		case "/drive/get":
			w.Header().Set("Content-Type", "application/octet-stream")
			fmt.Fprint(w, "hello")
		case "/drive/put":
			fmt.Fprint(w, `{"file":{}}`)
		case "/drive/chunk":
			chunks++
			n, _ := io.Copy(io.Discard, r.Body)
			off, _ := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
			fmt.Fprintf(w, `{"next":%d,"file":{}}`, off+n)
		}
	}))
	defer s.Close()
	run := func(body string) error {
		r := httptest.NewRequest("POST", "/pick76", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer demo")
		_, e := transfer(r, &target{&vault{}, s.URL, "id", s.Client()})
		return e
	}
	if e := run("{}"); e != nil || chunks != 2 {
		t.Fatal(e, chunks)
	}
	body := `{"get":true,"name":"test.txt","id":"abc","size":5}`
	if e := run(body); e != nil {
		t.Fatal(e)
	}
	if run(body) == nil || run(strings.Replace(body, "test.txt", "../foo", 1)) == nil {
		t.Fatal("unsafe save")
	}
	b, _ := os.ReadFile(d + "/test.txt")
	if string(b) != "hello" {
		t.Fatal("contents")
	}
}
