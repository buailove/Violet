package main

import "testing"

func TestDisplayEstimate(t *testing.T) {
	for _, v := range []struct{ ap, up, def, want string }{
		{"wlan2", "", "wlan0", "wlan0"}, {"wlan2", "", "rmnet_data2", "rmnet_data2"},
		{"wlan2", "rmnet_data2", "wlan0", ""}, {"wlan2", "", "tun0", ""},
		{"wlan2", "", "wlan2", ""}, {"", "", "wlan0", ""}, {"wlan2", "", "", ""},
	} {
		r := route51{AP: v.ap, Up: v.up, Default: v.def}
		if r.estimate() != v.want {
			t.Fatal(v)
		}
	}
	var c routeClock
	for _, d := range []string{"wlan0", "rmnet_data2"} {
		r := inspect51("wlan2", "Current upstream: null", false, func(k string, a ...string) string {
			if k == "dumpsys" {
				return "Active default network: 102\nNetworkAgentInfo network{102} InterfaceName: " + d
			}
			return ""
		})
		c.sample(&r)
		if r.Up != "" || r.Source != "" || r.Guess != d || r.Changed != "" || r.eventLine() != d+"（默认网络推断）" {
			t.Fatal(r)
		}
	}
}
