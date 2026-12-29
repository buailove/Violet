package main

import "time"

type day60 struct {
	Interface           totals61
	Date                string
	Clients             map[string]uint64
	WiFi, Cell, Unknown uint64
}
type stationBook struct {
	previous map[string]Station
	route    string
}

func (b *stationBook) step(d *day60, date, route string, list []Station) {
	if date != d.Date || d.Clients == nil {
		*d = day60{Date: date, Clients: map[string]uint64{}}
		b.previous = nil
	}
	next := map[string]Station{}
	for _, v := range list {
		if !v.HasBytes {
			continue
		}
		next[v.MAC] = v
		p, ok := b.previous[v.MAC]
		if !ok || p.Source != v.Source || p.Down > v.Down || p.Up > v.Up || p.Seconds > v.Seconds {
			continue
		}
		n := v.Down - p.Down + v.Up - p.Up
		if _, ok := d.Clients[v.MAC]; ok || len(d.Clients) < 256 {
			d.Clients[v.MAC] += n
		}
		switch {
		case route == b.route && len(route) >= 4 && (route[:4] == "wlan" || len(route) >= 5 && route[:5] == "swlan"):
			d.WiFi += n
		case route == b.route && physical52.MatchString(route):
			d.Cell += n
		default:
			d.Unknown += n
		}
	}
	b.previous = next
	b.route = route
}
func (l Ledger) summary60(now time.Time, start int) map[string]any {
	first := time.Date(now.Year(), now.Month(), start, 0, 0, 0, 0, now.Location())
	if first.After(now) {
		first = first.AddDate(0, -1, 0)
	}
	var total Pair
	var weekly [4]uint64
	missing := 0
	for i := 0; i < 31; i++ {
		d := now.AddDate(0, 0, -i)
		p, ok := l.History[d.Format("2006-01-02")]
		if i == 0 {
			p = l.Daily
			ok = true
		}
		if i < 28 {
			weekly[i/7] += p.Rx + p.Tx
		}
		if !d.Before(first) {
			if !ok {
				missing++
			}
			total.Rx += p.Rx
			total.Tx += p.Tx
		}
	}
	if start == 1 {
		total = l.Monthly
	}
	return map[string]any{"Start": first.Format("2006-01-02"), "Total": total, "Weeks": weekly, "Missing": missing, "Devices": l.Devices, "Months": l.Months}
}
