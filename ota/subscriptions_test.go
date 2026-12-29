package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const subFixture = "proxy-providers:\n  示例:\n    type: http\n    url: 'https://a.example/old'\n    health-check:\n      interval: 100\n  Other:\n    type: http\n    url: https://b.example/xx\n    interval: 600\nrules:\n  - MATCH,DIRECT\n"

func TestSubPatch(t *testing.T) {
	lines := strings.Split(subFixture, "\n")
	x, ok := subBlock(lines, "示例")
	if !ok || x.host != "a.example" || x.seconds != 0 {
		t.Fatal(x)
	}
	b := string(x.patch(lines, "", 3600))
	if b != strings.Replace(subFixture, "示例:", "示例:\n    interval: 3600", 1) {
		t.Fatal(b)
	}
	x, ok = subBlock(strings.Split(b, "\n"), "示例")
	if !ok || x.seconds != 3600 {
		t.Fatal(x)
	}
	updated := string(x.patch(strings.Split(b, "\n"), "https://new.example/user?b=2", 7200))
	if strings.Contains(updated, "a.example") || !strings.Contains(updated, "      interval: 100") || !strings.Contains(updated, "interval: 7200") {
		t.Fatal(updated)
	}
	for _, v := range []string{"header:", "<<: *all", "url: https://other.example", "type: http"} {
		if _, ok := subBlock(strings.Split(strings.Replace(subFixture, "    health-check:", "    "+v, 1), "\n"), "示例"); ok {
			t.Fatal(v)
		}
	}
	if !subURL("https://a.example/sub?id=1&n=2") {
		t.Fatal("url")
	}
	for _, s := range []string{"http://a.example", "https://a.example@127.0.0.1", "https://localhost", "https://192.168.1.1", "https://a.example/\nfoo", "https://a.example:9090"} {
		if subURL(s) {
			t.Fatal(s)
		}
	}
}
func TestSubRollback(t *testing.T) {
	for _, fail := range []bool{false, true} {
		p := filepath.Join(t.TempDir(), "sub.yaml")
		old := []byte(subFixture)
		next := []byte(strings.Replace(subFixture, "a.example", "new.example", 1))
		if e := os.WriteFile(p, old, 0600); e != nil {
			t.Fatal(e)
		}
		loads := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "PUT" || r.Header.Get("Authorization") != "Bearer test" {
				t.Error("request")
			}
			switch r.URL.Path {
			case "/configs":
				loads++
			case "/providers/proxies/示例":
				if fail {
					w.WriteHeader(500)
					return
				}
			default:
				t.Error("path")
			}
			w.WriteHeader(204)
		}))
		c := subController{server.URL, "test"}
		err := c.apply(p, "示例", old, next)
		server.Close()
		b, _ := os.ReadFile(p)
		if fail && (loads != 2 || err == nil || string(b) != string(old)) || !fail && (loads != 1 || err != nil || string(b) != string(next)) {
			t.Fatal(loads, err)
		}
		if replaceSub(p, []byte("stale"), next) == nil {
			t.Fatal("stale write")
		}
	}
}
func TestProviderTemplate(t *testing.T) {
	raw := "defaults: &common {type: http, interval: 7200}\nproxy-providers:\n  1.主要地址: {<<: *common, url: 'https://a.example/old'} # keep\n  111: {type: http, url: https://other.example}\n"
	lines := strings.Split(raw, "\n")
	x, ok := subBlock(lines, "1.主要地址")
	if !ok || x.seconds != 7200 {
		t.Fatal(x)
	}
	b := x.patch(lines, "https://a.example/new?q=1&b=2", 3600)
	if !strings.Contains(string(b), "# keep") || !strings.Contains(string(b), "111: {type: http, url: https://other.example}") {
		t.Fatal(string(b))
	}
	x, ok = subBlock(strings.Split(string(b), "\n"), "1.主要地址")
	if !ok || x.seconds != 3600 || x.link != "https://a.example/new?q=1&b=2" {
		t.Fatal(x)
	}
	if strings.Contains(subFailure(503, "https://a.example/SECRET timeout").Error(), "SECRET") {
		t.Fatal("leaked url")
	}
}

func TestAddressIndependentOfInterval(t *testing.T) {
	for _, v := range []string{"*every", "&local 3600", "12s", "null", "[1, 2]", "-1", "9999999999"} {
		raw := "common: &every 3600\nproxy-providers:\n  111:\n    type: http\n    url: https://a.example/old\n    interval: " + v + " # retain\n  other: {type: http, url: https://b.example, interval: *every}\n"
		lines := strings.Split(raw, "\n")
		x, ok := subBlock(lines, "111")
		if !ok || x.link != "https://a.example/old" || !x.intervalLocked {
			t.Fatal(v, x)
		}
		b := x.patch(lines, "https://new.example/sub", 0)
		if string(b) != strings.Replace(raw, "https://a.example/old", `"https://new.example/sub"`, 1) {
			t.Fatal(v, string(b))
		}
		if x.patch(lines, "", 7200) != nil {
			t.Fatal("shared interval overwritten")
		}
	}
}
