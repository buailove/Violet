package main

import "testing"

func TestStationCounters(t *testing.T) {
	attr := func(id uint16, v ...byte) []byte {
		b := make([]byte, 4+(len(v)+3)&^3)
		le.PutUint16(b, uint16(4+len(v)))
		le.PutUint16(b[2:], id)
		copy(b[4:], v)
		return b
	}
	mac := attr(6, 2, 0, 0, 0, 0, 1)
	parse := func(info []byte) Station {
		s, ok := unpackStation(append(mac, attr(0x8015, info...)...))
		if !ok || s.MAC != "02:00:00:00:00:01" {
			t.Fatal(s)
		}
		return s
	}
	s := parse(append(attr(23, 1, 0, 0, 0, 1, 0, 0, 0), attr(24, 2, 0, 0, 0, 0, 0, 0, 0)...))
	if !s.HasBytes || s.Up != 4294967297 || s.Down != 2 {
		t.Fatal(s)
	}
	s = parse(append(attr(2, 7, 0, 0, 0), attr(3, 8, 0, 0, 0)...))
	if !s.HasBytes || s.Up != 7 || s.Down != 8 {
		t.Fatal(s)
	}
	if parse(attr(23, 1)).HasBytes {
		t.Fatal("incomplete counters")
	}
	if _, ok := unpackStation([]byte{255, 255, 6, 0}); ok {
		t.Fatal("truncated")
	}
}
