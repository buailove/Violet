package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestPath65(t *testing.T) {
	w, c := sixRules65("wlan2", "2001:db8::1 lladdr 02:aa:bb:cc:dd:ee STALE\nfe80::1 lladdr 02:aa:bb:cc:dd:ee REACHABLE\nfd00::2 lladdr 02:aa:bb:cc:dd:ee REACHABLE\nfd00::3 lladdr 02:aa:bb:cc:dd:ee FAILED")
	if len(w) != 4 || len(c) != 2 {
		t.Fatal(w)
	}
	tags := map[string]bool{}
	fail := true
	run := func(a ...string) (string, error) {
		if a[0] == "-n" {
			s := "Chain FORWARD\n"
			for tag := range tags {
				s += " 4 234 all -- wlan2 * ::/0 ::/0 /* " + tag + " */\n"
			}
			return s, nil
		}
		tag := a[len(a)-1]
		r, ok := parse65(tag)
		if !ok || !w[r] || !strings.Contains(strings.Join(a, " "), "/128") || strings.Contains(strings.Join(a, " "), "-j") {
			t.Fatal(a)
		}
		if a[0] == "-I" {
			if fail && len(tags) == 1 {
				return "", errors.New("denied")
			}
			tags[tag] = true
		} else if a[0] == "-D" {
			delete(tags, tag)
		} else {
			t.Fatal(a)
		}
		return "", nil
	}
	if reconcileFamily65(run, w, read6rules65) == nil || len(tags) != 0 {
		t.Fatal("rollback")
	}
	fail = false
	if reconcileFamily65(run, w, read6rules65) != nil {
		t.Fatal("install")
	}
	m, e := read6rules65(run)
	list := stationCounts64("wlan2", m, c)
	if e != nil || len(list) != 1 || list[0].Down != 468 || list[0].Up != 468 {
		t.Fatal(list, e)
	}
	if reconcileFamily65(run, nil, read6rules65) != nil || len(tags) != 0 {
		t.Fatal("cleanup")
	}
	l := ""
	for i := 1; i < 40; i++ {
		l += fmt.Sprintf("fd00::%x lladdr 02:00:00:00:00:02 STALE\n", i)
	}
	w, _ = sixRules65("wlan2", l)
	if len(w) != 32 {
		t.Fatal("limit")
	}
	n, b := proxy65("1 123 TPROXY x\n2 234 REDIRECT y\n1 4 ACCEPT x")
	if n != 2 || b != 357 {
		t.Fatal(n, b)
	}
	if a, b, v := octets65("Ip6InOctets 123\nIp6OutOctets 345"); !v || a != 123 || b != 345 {
		t.Fatal(a, b)
	}
}
func TestRestore65(t *testing.T) {
	for _, orig := range []string{"null", "0", "1", "?"} {
		path := t.TempDir() + "/saved"
		val := orig
		writes := 0
		run := func(name string, a ...string) (string, string) {
			if name != "settings" || a[1] != "global" || a[2] != offKey65 {
				t.Fatal(a)
			}
			if a[0] == "get" {
				return val, "可读取"
			}
			writes++
			if a[0] == "delete" {
				val = "null"
			} else {
				val = a[3]
			}
			return "", "可读取"
		}
		e := switch65(run, path, true)
		if orig == "1" || orig == "?" {
			if e == nil || writes > 0 {
				t.Fatal("unavailable")
			}
			continue
		}
		if e != nil || val != "1" || read(path) != orig {
			t.Fatal("backup", e)
		}
		if switch65(run, path, true) == nil {
			t.Fatal("overwrote backup")
		}
		val = "?"
		if switch65(run, path, false) == nil || writes != 1 {
			t.Fatal("conflict")
		}
		val = "1"
		if switch65(run, path, false) != nil || val != orig {
			t.Fatal("restore")
		}
		if _, e = os.Stat(path); !os.IsNotExist(e) {
			t.Fatal("leftover")
		}
	}
}
