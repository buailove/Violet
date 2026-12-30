package main

import (
	"strings"
	"testing"
)

func TestSIM71(t *testing.T) {
	for _, x := range []apResult{{}, {Error: "系统热点接口不可用 · NullPointerException"}, {Cards: []card70{{ID: 1, Slot: 1}, {ID: 2, Slot: 2}}}, {Cards: []card70{{ID: 1, Slot: 1, Default: true}, {ID: 1, Slot: 2}}}} {
		r, m := normalize71(x)
		if len(r.Cards) != 0 || !strings.Contains(m, "锁定") || strings.Contains(m, "热点") {
			t.Fatal(r, m)
		}
	}
	a := card70{ID: 1, Slot: 1, Default: true}
	b := card70{ID: 2, Slot: 2}
	for _, cards := range [][]card70{{a}, {a, b}} {
		r, _ := normalize71(apResult{Cards: cards})
		if len(r.Cards) != len(cards) {
			t.Fatal(r)
		}
	}
	for _, x := range [][4]string{{"ABSENT,LOADED", ",电信", ",LTE", "SIM 2 · 已识别 · 电信 · LTE"}, {"PIN_REQUIRED,ABSENT", "移动", "LTE", "SIM 1 · 等待 PIN / SIM 2 · 未插卡"}, {"", "", "", "未能读取"}, {"ABSENT,ABSENT", "旧运营商", "LTE", "SIM 1 · 未插卡 / SIM 2 · 未插卡"}} {
		s := slotSummary71(x[0], x[1], x[2])
		if !strings.Contains(s, x[3]) || strings.Contains(s, "旧运营商") {
			t.Fatal(s)
		}
	}
}
