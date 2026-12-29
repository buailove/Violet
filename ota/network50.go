package main

import (
	"regexp"
	"strconv"
	"strings"
)

var upstream50 = regexp.MustCompile(`(?mi)^[ \t]*current upstream(?: interfaces?)?:[ \t]*([^\r\n]+)`)
var iface50 = regexp.MustCompile(`^(?:s?wlan|rmnet_data|rmnet|ccmni|eth|tun|usb|rndis)[0-9][a-zA-Z0-9_.-]*$`)

// Only accept a concrete upstream or forwarding rule specific to this hotspot.
// The default route on the phone can belong to a VPN or a different network.
func upstreamFor(ap, dump string, run func(string, ...string) string) string {
	if ap == "" {
		return ""
	}
	for _, m := range upstream50.FindAllStringSubmatch(dump, -1) {
		for _, v := range strings.FieldsFunc(m[1], func(r rune) bool { return strings.ContainsRune(" \t,[]{}", r) }) {
			if iface50.MatchString(v) && v != ap {
				return v
			}
		}
	}
	for _, family := range []string{"-4", "-6"} {
		rules := run("ip", family, "rule", "show")
		for _, line := range strings.Split(rules, "\n") {
			f := strings.Fields(line)
			src, table := "", ""
			for i := 0; i+1 < len(f); i++ {
				switch f[i] {
				case "iif":
					src = f[i+1]
				case "lookup", "table":
					table = f[i+1]
				}
			}
			if src != ap || table == ap {
				continue
			}
			if iface50.MatchString(table) {
				return table
			}
			if n, err := strconv.Atoi(table); err == nil && n >= 1000 && n <= 2147483647 {
				for _, route := range strings.Split(run("ip", family, "route", "show", "table", table, "default"), "\n") {
					parts := strings.Fields(route)
					for i := 1; i+1 < len(parts); i++ {
						if parts[0] == "default" && parts[i] == "dev" && parts[i+1] != ap && iface50.MatchString(parts[i+1]) {
							return parts[i+1]
						}
					}
				}
			}
		}
	}
	return ""
}

func simLabels(raw string) string {
	var out []string
	for _, v := range strings.Split(raw, ",") {
		v = strings.TrimSpace(v)
		if v != "" && !strings.EqualFold(v, "unknown") && v != "null" {
			out = append(out, v)
		}
	}
	return strings.Join(out, " / ")
}

func dataSetting(sim string, run func(string, ...string) string) string {
	get := func(k string) string { return run("settings", "get", "global", k) }
	id, err := strconv.Atoi(get("multi_sim_data_call"))
	if err == nil && id >= 0 && id < 2147483647 {
		if v := get("mobile_data" + strconv.Itoa(id)); v == "0" || v == "1" {
			return v
		}
	}
	if !strings.Contains(sim, ",") {
		if v := get("mobile_data"); v == "0" || v == "1" {
			return v
		}
	}
	return ""
}
