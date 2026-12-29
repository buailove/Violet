package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

const profiles49 = "Network Id SSID Security type\n0            家中 Wi-Fi                           wpa2-psk/wpa3-sae^\n4            cafe                             open\n5            test                             wep\n9            Home 5G                          wpa3-sae\n"

func TestHomeParse(t *testing.T) {
	l := savedNetworks(profiles49)
	if len(l) != 2 || l[0].Name != "家中 Wi-Fi" || l[1].ID != 9 {
		t.Fatal(l)
	}
	if ok, x := wifi49("Wifi is enabled\nWifi is connected to \"家中 Wi-Fi\"\nWifiInfo: test"); !ok || x != l[0].Name {
		t.Fatal(ok, x)
	}
	twins := savedNetworks("0       Home      wpa2-psk\n5     Home     wpa3-sae\n6     Home     open")
	if len(twins) != 2 || twins[0].ID == twins[1].ID || twins[0].Security == twins[1].Security {
		t.Fatal("same name")
	}
	if ok, _ := wifi49("Wifi is disabled"); ok {
		t.Fatal("disabled")
	}
}
func TestHomeSelection(t *testing.T) {
	h := homePolicy{file: t.TempDir() + "/pref"}
	profile := savedNetworks(profiles49)[0]
	if h.save(profile) != nil {
		t.Fatal("write")
	}
	st, _ := os.Stat(h.file)
	if st.Mode().Perm() != 0600 {
		t.Fatal("access")
	}
	h.chosen = familyWiFi{}
	h.load()
	if profile != h.chosen {
		t.Fatal("reload")
	}
	n := 0
	status := "Wifi is enabled"
	raw := profiles49
	air := "0"
	run := func(s string, args ...string) string {
		if s == "settings" {
			return air
		}
		if s != "cmd" || args[0] != "wifi" {
			t.Fatal("unexpected command", s, args)
		}
		switch args[1] {
		case "status":
			return status
		case "list-networks":
			return raw
		case "start-scan":
			return ""
		}
		t.Fatal("unexpected operation")
		return ""
	}
	result := "requested"
	join := func(v any) apResult {
		n++
		m := v.(map[string]any)
		if m["networkId"] != 0 || m["ssid"] != profile.Name {
			t.Fatal("wrong profile")
		}
		return apResult{Join: result}
	}
	now := time.Now()
	h.check(now, "rmnet_data2", true, "1", run, join)
	h.check(now.Add(3*time.Minute), "rmnet_data2", true, "1", run, join)
	if n != 1 {
		t.Fatal("cooldown", n)
	}
	status += "\nWifi is connected to \"家中 Wi-Fi\""
	h.check(now.Add(6*time.Minute), "wlan0", true, "1", run, join)
	if n != 1 || !strings.Contains(h.note, "正在为") {
		t.Fatal(h.note)
	}
	status = "Wifi is enabled"
	result = "weak"
	h.check(now.Add(7*time.Minute), "rmnet_data2", true, "1", run, join)
	if !strings.Contains(h.note, "较弱") {
		t.Fatal(h.note)
	}
	h.check(now.Add(8*time.Minute), "null", true, "0", run, join)
	if !strings.Contains(h.note, "已关闭") {
		t.Fatal(h.note)
	}
	raw = strings.Replace(profiles49, "0 ", "1 ", 1)
	h.check(now.Add(10*time.Minute), "rmnet_data2", true, "1", run, join)
	if n != 2 || !strings.Contains(h.note, "变化") {
		t.Fatal(h.note)
	}
	raw = profiles49
	air = "1"
	h.check(now.Add(14*time.Minute), "", true, "1", run, join)
	if n != 2 {
		t.Fatal("airplane")
	}
	w := httptest.NewRecorder()
	h.handle(w, httptest.NewRequest("POST", "/homewifi", strings.NewReader(`{"action":"disable"}`)))
	if w.Code != 200 || h.chosen.valid() {
		t.Fatal("stop")
	}
	if _, e := os.Stat(h.file); !os.IsNotExist(e) {
		t.Fatal("retained")
	}
}
