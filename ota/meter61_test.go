package main

import "testing"

func TestMeterPower61(t *testing.T) {
	files := map[string]string{"battery/status": "Not charging", "battery/current_now": "0", "battery/voltage_now": "4000000"}
	get := func(k string) string { return files[k[len("/sys/class/power_supply/"):]] }
	check := func(w any) {
		t.Helper()
		o := map[string]any{}
		power61(o, get)
		if o["Watts"] != w || o["Status"] != "Not charging" {
			t.Fatal(o)
		}
	}
	check(nil)
	files["bms/current_now"] = "-500000"
	check(2.0)
	files["battery/power_now"] = "3500000"
	check(3.5)
	files["battery/power_now"] = "999999999"
	files["bms/current_now"] = "nan"
	files["battery/current_avg"] = "250000"
	check(1.0)
	files["battery/voltage_now"] = "0"
	check(nil)
}
func TestInterface61(t *testing.T) {
	d := day60{Date: "A"}
	var b apBook61
	for i, r := range []string{"wlan0", "wlan0", "", "rmnet_data2", "rmnet_data2"} {
		b.step(&d, "wlan2", r, Pair{uint64(i) * 10, 0}, true)
	}
	if d.Interface != (totals61{WiFi: 10, Cell: 10, Unknown: 20, Ready: true}) {
		t.Fatal(d)
	}
	b.step(&d, "wlan2", "rmnet_data2", Pair{2, 0}, true)
	b.step(&d, "", "", Pair{}, false)
	b.step(&d, "wlan2", "rmnet_data2", Pair{20, 0}, true)
	if d.Interface.Cell != 10 {
		t.Fatal(d)
	}
	d = day60{Date: "B"}
	b.step(&d, "wlan2", "rmnet_data2", Pair{40, 0}, true)
	if d.Interface.Ready {
		t.Fatal(d)
	}
}
