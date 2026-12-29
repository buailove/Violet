package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func TestRules64(t *testing.T) {
	clients := map[string]string{"10.123.5.221": "02:00:00:00:00:01", "8.8.8.8": "02:00:00:00:00:02"}
	want := desired64("wlan2", clients)
	if len(want) != 2 {
		t.Fatal(want)
	}
	for _, dir := range []string{"in", "out"} {
		want[rule64{"wlan2", "rmnet_data2", "", dir}] = true
	}
	got := map[string]bool{}
	changes := 0
	fail := true
	fake := func(a ...string) (string, error) {
		if a[0] == "-n" {
			s := "Chain FORWARD (policy DROP)\n 100 999 ACCEPT all -- * * any any /* unrelated */\n"
			for k := range got {
				n := 42
				if strings.Contains(k, "_up_") {
					n = 12
				}
				s += fmt.Sprintf(" 12 %d all -- wlan2 * any any /* %s */\n", n, k)
			}
			return s, nil
		}
		if a[1] != "FORWARD" || strings.Contains(strings.Join(a, " "), "-j") {
			t.Fatal(a)
		}
		key := a[len(a)-1]
		r, ok := parseRule64(key)
		if !ok || !want[r] || strings.Join(a, " ") != strings.Join(r.args(a[0]), " ") {
			t.Fatal(a)
		}
		changes++
		switch a[0] {
		case "-I":
			if fail && changes == 2 {
				return "", errors.New("denied")
			}
			if got[key] {
				t.Fatal("duplicate")
			}
			got[key] = true
		case "-D":
			if !got[key] {
				t.Fatal("not owned")
			}
			delete(got, key)
		default:
			t.Fatal("unexpected write")
		}
		return "", nil
	}
	if reconcile64(fake, want) == nil || len(got) != 0 {
		t.Fatal("rollback")
	}
	fail = false
	if e := reconcile64(fake, want); e != nil || len(got) != 4 {
		t.Fatal(e, got)
	}
	n := changes
	if reconcile64(fake, want) != nil || changes != n {
		t.Fatal("not idempotent")
	}
	m, e := readCounts64(fake)
	if e != nil {
		t.Fatal(e)
	}
	p := stationCounts64("wlan2", m, clients)
	if len(p) != 1 || p[0].Down != 42 || p[0].Up != 12 {
		t.Fatal(p)
	}
	clients["10.123.5.221"] = "02:00:00:00:00:03"
	if len(stationCounts64("wlan2", m, clients)) != 0 {
		t.Fatal("stale IP")
	}
	if reconcile64(fake, nil) != nil || len(got) != 0 {
		t.Fatal("cleanup")
	}
	if len(desired64("wlan2;bad", clients)) > 0 {
		t.Fatal("bad AP")
	}
	var o owner64
	if o.sync("wlan2", nil).Enabled {
		t.Fatal("must default off")
	}
}
func TestAverages64(t *testing.T) {
	base := time.Unix(10000, 0)
	var s series64
	for i := 0; i <= 16; i++ {
		s.push(point64{at: base.Add(time.Duration(i) * time.Minute), q: 3000000 - int64(i)*10000, mv: 4000, mode: "d"})
		for _, min := range []int{5, 15} {
			v, ok := s.mean(min)["Watts"].(float64)
			if i < min && ok || i >= min && (!ok || math.Abs(v-2.4) > 0.0001) {
				t.Fatal(i, min, v)
			}
		}
	}
	s.push(point64{at: base.Add(17 * time.Minute), mode: "c"})
	if len(s) != 1 {
		t.Fatal("mode change")
	}
	s = nil
	for _, i := range []int{0, 70, 172, 251, 333} {
		s.push(point64{at: base.Add(time.Duration(i) * time.Second), w: 2.2})
	}
	if math.Abs(s.mean(5)["Watts"].(float64)-2.2) > 0.0001 {
		t.Fatal(s)
	}
	s.push(point64{at: base.Add(700 * time.Second), w: 1.5})
	if len(s) != 1 {
		t.Fatal("gap")
	}
}
func TestRoutes64(t *testing.T) {
	var x exit64
	now := time.Now()
	for i := 0; i < 9; i++ {
		x.record("wlan2", nil, map[string]uint64{"wlan0": uint64(i), "rmnet_data2": 10}, now)
		now = now.Add(10 * time.Second)
	}
	v := x.summary("wlan2", now)
	if v["Samples"] != 6 || v["Active"] != 6 || !strings.Contains(v["Label"].(string), "wlan0") {
		t.Fatal(v)
	}
	x.record("wlan2", nil, map[string]uint64{"wlan0": 8, "rmnet_data2": 17}, now)
	if !strings.Contains(x.summary("wlan2", now)["Label"].(string), "多出口") {
		t.Fatal("mixed")
	}
	x.record("wlan3", nil, nil, now)
	if x.summary("wlan3", now)["Samples"] != 0 {
		t.Fatal("old AP")
	}
}
