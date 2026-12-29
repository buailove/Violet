package main

import (
	"net"
	"regexp"
	"strings"
	"time"
)

type route51 struct {
	Observed string
	Guess    string
	AP       string
	Up       string
	Source   string
	Default  string
	WiFi     string
	At       string
	Changed  string
}

type routeClock struct{ last, changed string }

func (c *routeClock) sample(r *route51) {
	if r.AP == "" {
		c.last = ""
		c.changed = ""
	}
	if r.Up != "" {
		if c.last != "" && c.last != r.Up {
			c.changed = r.At
		}
		c.last = r.Up
	}
	r.Changed = c.changed
}

var activeID = regexp.MustCompile(`(?mi)^[ \t]*Active default network:\s*([0-9]+)\b`)
var networkID = regexp.MustCompile(`\bnetwork\{([0-9]+)\}`)
var linkName = regexp.MustCompile(`\bInterfaceName:\s*([a-zA-Z0-9_.-]+)`)
var upList = regexp.MustCompile(`(?mi)^[ \t]*(?:mCurrentUpstreamIfaceSet|Current upstream interface set|mUpstreamIfaceSet|Current upstream)[ \t]*[:=][ \t]*(?:InterfaceSet[({:]?\s*)?\[?([a-zA-Z0-9_.-]+)`)

func default51(d string) string {
	id := field(activeID, d)
	if id == "" {
		return ""
	}
	for _, line := range strings.Split(d, "\n") {
		if strings.Contains(line, "NetworkAgentInfo") && field(networkID, line) == id {
			v := field(linkName, line)
			if iface50.MatchString(v) {
				return v
			}
		}
	}
	return ""
}

// Ask the kernel to resolve a forwarded IPv4 packet without sending it.
// Never return the neighbor address or raw system output to the caller.
func lookup51(ap string, run func(string, ...string) string) string {
	if !iface50.MatchString(ap) {
		return ""
	}
	for _, line := range strings.Split(run("ip", "-4", "neigh", "show", "dev", ap), "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		switch f[len(f)-1] {
		case "REACHABLE", "STALE", "DELAY", "PROBE":
		default:
			continue
		}
		ip := net.ParseIP(f[0])
		if ip.To4() == nil || !ip.IsPrivate() {
			continue
		}
		out := strings.Fields(run("ip", "-4", "route", "get", "1.1.1.1", "from", ip.String(), "iif", ap))
		for i := 0; i+1 < len(out); i++ {
			if out[i] == "dev" && out[i+1] != ap && iface50.MatchString(out[i+1]) {
				return out[i+1]
			}
		}
		break
	}
	return ""
}

func inspect51(ap, t string, full bool, run func(string, ...string) string) route51 {
	r := route51{AP: ap, At: time.Now().In(time.FixedZone("CN", 28800)).Format("01-02 15:04:05")}
	if ap == "" && !full {
		r.Guess = r.estimate()
		return r
	}
	if ap != "" {
		r.Up = upstreamFor(ap, t, func(string, ...string) string { return "" })
		if r.Up == "" {
			if v := field(upList, t); v != ap && iface50.MatchString(v) {
				r.Up = v
			}
		}
		if r.Up != "" {
			r.Source = "系统热点记录"
		} else if v := lookup51(ap, run); v != "" {
			r.Up = v
			r.Source = "热点转发路由推算"
		} else if v := upstreamFor(ap, t, run); v != "" {
			r.Up = v
			r.Source = "热点转发规则"
		}
	}
	if full || r.Up == "" {
		r.Default = default51(run("dumpsys", "connectivity"))
		if r.Default == ap {
			r.Default = ""
		}
	}
	if full || r.Up == "" || strings.Contains(r.Up, "wlan") {
		_, r.WiFi = wifi49(run("cmd", "wifi", "status"))
		if r.WiFi == "<unknown ssid>" || len(r.WiFi) > 128 {
			r.WiFi = ""
		}
	}
	r.Guess = r.estimate()
	return r
}

var running51 = make(chan struct{}, 1)

// Keep estimates out of the actual forwarding state and switching policy.
var physical52 = regexp.MustCompile(`^(?:s?wlan|rmnet_data|rmnet|ccmni)[0-9]+$`)

func (r route51) estimate() string {
	if r.AP != "" && r.Up == "" && r.AP != r.Default && physical52.MatchString(r.Default) {
		return r.Default
	}
	return ""
}
func (r route51) eventLine() string {
	if r.Guess != "" {
		return r.Guess + "（默认网络推断）"
	}
	return r.Up
}
