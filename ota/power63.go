package main

import (
	"fmt"
	"strconv"
	"strings"
)

func raw63(field string, n int64) string {
	unit := "µA"
	switch {
	case strings.HasPrefix(field, "power"):
		unit = "µW"
	case strings.HasPrefix(field, "voltage"):
		unit = "µV"
	case field == "charge_counter":
		unit = "µAh"
	}
	s := fmt.Sprintf("%d %s", n, unit)
	if n == 0 {
		return s + " · 零值"
	}
	if unit == "µW" {
		if n < -80000000 || n > 80000000 {
			return s + " · 超出范围"
		}
		if n < 0 {
			n = -n
		}
		if n < 1000 {
			return s + " · 低于 1 mW，未采用"
		}
		return s + fmt.Sprintf(" · %.3f W", float64(n)/1e6)
	}
	return s
}
func sensor63(get func(string) string) (float64, string) {
	for _, field := range []string{"power_now", "power_avg"} {
		for _, dev := range []string{"battery", "bms"} {
			k := dev + "/" + field
			n, e := strconv.ParseInt(get(root62+k), 10, 64)
			if e != nil || n < -80000000 || n > 80000000 {
				continue
			}
			if n < 0 {
				n = -n
			}
			if n >= 1000 {
				return float64(n) / 1e6, k
			}
		}
	}
	return 0, ""
}
