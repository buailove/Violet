package main

import (
	"strings"
	"testing"
)

func TestRoute51(t *testing.T) {
	lookup := "1.1.1.1 via 10.0.0.1 dev wlan0 table wlan0"
	run := func(k string, a ...string) string {
		switch k + " " + strings.Join(a, " ") {
		case "cmd wifi status":
			return "Wifi is connected to \"Xiaomi_AE0E\""
		case "dumpsys connectivity":
			return "Active default network: 102\nNetworkAgentInfo network{101} InterfaceName: wlan0\nNetworkAgentInfo network{102} InterfaceName: tun0"
		case "ip -4 neigh show dev wlan2":
			return "10.123.5.20 lladdr aa:bb:cc:dd:ee:ff REACHABLE"
		case "ip -4 route get 1.1.1.1 from 10.123.5.20 iif wlan2":
			return lookup
		case "ip -4 rule show", "ip -6 rule show":
			return ""
		default:
			t.Fatal(k, a)
			return ""
		}
	}
	a := inspect51("wlan2", "Current upstream: null", true, run)
	if a.Default != "tun0" || a.Up != "wlan0" || a.WiFi != "Xiaomi_AE0E" || a.Source != "热点转发路由推算" {
		t.Fatal(a)
	}
	lookup = ""
	b := inspect51("wlan2", "Current upstream: null", true, run)
	if b.Up != "" || b.Default != "tun0" {
		t.Fatal(b)
	}
	c := inspect51("wlan2", "mCurrentUpstreamIfaceSet = [rmnet_data2]", false, run)
	if c.Up != "rmnet_data2" || c.Source != "系统热点记录" {
		t.Fatal(c)
	}
	var clock routeClock
	clock.sample(&a)
	clock.sample(&b)
	clock.sample(&a)
	if a.Changed != "" {
		t.Fatal(a)
	}
	clock.sample(&c)
	if c.Changed != c.At || c.Changed == "" {
		t.Fatal(c)
	}
}
