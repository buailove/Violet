package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpstreams46(t *testing.T) {
	for _, mode := range []string{"ok", "failed", "stale", "locked"} {
		d := agDNS{Servers: []string{"1.1.1.1"}, Bootstrap: []string{"1.0.0.1"}}
		if mode == "locked" {
			d.File = "file"
		}
		rev := agRevision(d)
		reads, writes := 0, 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, p, ok := r.BasicAuth()
			if !ok || u != "u" || p != "p" {
				t.Error("auth")
			}
			switch r.URL.Path {
			case "/dns_info":
				reads++
				if mode == "stale" && reads == 2 {
					d.Servers = []string{"1.0.0.1"}
				}
				json.NewEncoder(w).Encode(d)
			case "/test_upstream_dns":
				if mode == "failed" {
					io.WriteString(w, `{"8.8.8.8":"error private"}`)
				} else {
					io.WriteString(w, `{"8.8.8.8":"OK"}`)
				}
			case "/dns_config":
				writes++
				b, _ := io.ReadAll(r.Body)
				if string(b) != `{"upstream_dns":["8.8.8.8"]}` {
					t.Error(string(b))
				}
				d.Servers = []string{"8.8.8.8"}
			default:
				t.Error(r.URL.Path)
			}
		}))
		a := agSession{server.URL + "/", agQuery{Action: "save", User: "u", Pass: "p", Servers: []string{"8.8.8.8"}, Revision: rev}}
		_, e := a.run(context.Background())
		server.Close()
		if mode == "ok" && (e != nil || writes != 1 || reads != 3) || mode != "ok" && (e == nil || writes != 0) {
			t.Fatal(mode, writes, e)
		}
	}
}
func TestAdguardActions46(t *testing.T) {
	var posts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			posts = append(posts, r.URL.Path)
			io.WriteString(w, "{}")
			return
		}
		switch r.URL.Path {
		case "/filtering/status":
			io.WriteString(w, `{"filters":[{"name":"Test","url":"https://test.example/list","enabled":true}]}`)
		case "/querylog":
			io.WriteString(w, `{"data":[{"question":{"name":"a.example","type":"A"},"answer":"private","reason":"FilteredBlackList"}]}`)
		case "/stats":
			io.WriteString(w, `{"num_dns_queries":42,"top_clients":["private"]}`)
		default:
			t.Error(r.URL.Path)
		}
	}))
	a := agSession{server.URL + "/", agQuery{Action: "filters"}}
	v, e := a.run(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	a.q.Revision = v.(agMap)["revision"].(string)
	a.q.Name = "Sample"
	a.q.Old = "https://test.example/list"
	a.q.URL = "https://other.example/list"
	for _, op := range []string{"add", "edit", "remove", "refresh", "logs", "stats"} {
		a.q.Action = op
		val, e := a.run(context.Background())
		if e != nil {
			t.Fatal(op, e)
		}
		b, _ := json.Marshal(val)
		if strings.Contains(string(b), "private") {
			t.Fatal("unexpected field")
		}
	}
	server.Close()
	if strings.Join(posts, ",") != "/filtering/add_url,/filtering/set_url,/filtering/remove_url,/filtering/refresh" {
		t.Fatal(posts)
	}
}
