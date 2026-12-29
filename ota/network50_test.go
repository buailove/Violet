package main

import "testing"

func TestNetwork50(t *testing.T) {
	for _, c := range []struct{ dump, rules, want string }{
		{"Current upstream: null", "18000: from all iif wlan2 lookup rmnet_data2", "rmnet_data2"},
		{"Current upstream: [wlan0, v4-wlan0]", "", "wlan0"},
		{"Current upstream: null", "100: from all iif lo lookup rmnet_data2\n200: from all iif wlan20 lookup wlan0", ""},
		{"Current upstream: null", "18000: from all iif wlan2 lookup 1024", "rmnet_data5"},
		{"Current upstream: wlan2", "", ""},
		{"Current upstream: null\nCurrent upstream: rmnet_data9", "", "rmnet_data9"},
	} {
		run := func(_ string, args ...string) string {
			if args[1] == "rule" {
				return c.rules
			}
			return "default via 10.0.0.1 dev rmnet_data5"
		}
		if v := upstreamFor("wlan2", c.dump, run); v != c.want {
			t.Fatalf("%+v got %s", c, v)
		}
	}
	if simLabels(",中国广电") != "中国广电" || simLabels("Unknown,LTE") != "LTE" {
		t.Fatal("labels")
	}
	m := map[string]string{"multi_sim_data_call": "7", "mobile_data7": "1", "mobile_data2": "0", "mobile_data": "0"}
	run := func(_ string, a ...string) string { return m[a[2]] }
	if dataSetting("ABSENT,LOADED", run) != "1" {
		t.Fatal("default SIM")
	}
	delete(m, "mobile_data7")
	if dataSetting("ABSENT,LOADED", run) != "" || dataSetting("LOADED", run) != "0" {
		t.Fatal("fallback")
	}
}
