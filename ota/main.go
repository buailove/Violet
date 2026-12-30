package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed index.html
var page []byte

const old = "/data/adb/violet_web/"

func read(f string) string { b, _ := os.ReadFile(f); return strings.TrimSpace(string(b)) }
func cmd(n string, a ...string) string {
	ctx, c := context.WithTimeout(context.Background(), 6*time.Second)
	defer c()
	b, e := exec.CommandContext(ctx, "/system/bin/"+n, a...).Output()
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

type Pair struct{ Rx, Tx uint64 }
type Ledger struct {
	Devices          day60
	Months           map[string]Pair
	History          map[string]Pair
	Day, Month, Boot string
	Daily, Monthly   Pair
	Prev             map[string]Pair
}

var re = regexp.MustCompile("^rmnet_data[0-9]+$")

func counters(t string) map[string]Pair {
	m := map[string]Pair{}
	for _, l := range strings.Split(t, "\n") {
		n, z, ok := strings.Cut(l, ":")
		n = strings.TrimSpace(n)
		f := strings.Fields(z)
		if !ok || len(f) < 10 || !re.MatchString(n) {
			continue
		}
		r, e := strconv.ParseUint(f[0], 10, 64)
		s, b := strconv.ParseUint(f[8], 10, 64)
		if e == nil && b == nil {
			m[n] = Pair{r, s}
		}
	}
	return m
}
func (l *Ledger) step(day, boot string, cur map[string]Pair) {
	if l.History == nil {
		l.History = map[string]Pair{}
	}
	if l.Day != day {
		if l.Day != "" {
			l.History[l.Day] = l.Daily
		}
		if dt, e := time.Parse("2006-01-02", day); e == nil {
			for k := range l.History {
				if k < dt.AddDate(0, 0, -30).Format("2006-01-02") {
					delete(l.History, k)
				}
			}
		}
		l.Day = day
		l.Daily = Pair{}
	}
	if l.Month != day[:7] {
		if l.Months == nil {
			l.Months = map[string]Pair{}
		}
		if l.Month != "" {
			l.Months[l.Month] = l.Monthly
		}
		if dt, err := time.Parse("2006-01-02", day); err == nil {
			for k := range l.Months {
				if k < dt.AddDate(0, 0, 1-dt.Day()).AddDate(0, -5, 0).Format("2006-01") {
					delete(l.Months, k)
				}
			}
		}
		l.Month = day[:7]
		l.Monthly = Pair{}
	}
	if boot != "" && l.Boot == boot {
		for n, p := range cur {
			q, ok := l.Prev[n]
			if !ok || p.Rx < q.Rx || p.Tx < q.Tx {
				continue
			}
			l.Daily.Rx += p.Rx - q.Rx
			l.Daily.Tx += p.Tx - q.Tx
			l.Monthly.Rx += p.Rx - q.Rx
			l.Monthly.Tx += p.Tx - q.Tx
		}
	}
	l.Boot = boot
	l.Prev = cur
}

type journal struct {
	last   string
	events []string
}

func (j *journal) observe(at, ap, up string, valid bool) {
	label := "未检测到热点"
	switch {
	case !valid:
		label = "未读到共享网络状态"
	case ap != "" && (up == "" || up == "null"):
		label = "热点已开启，上游未识别"
	case ap != "":
		label = ap + " → " + up
	}
	if label == j.last {
		return
	}
	j.last = label
	j.events = append([]string{at + "  " + label}, j.events...)
	if len(j.events) > 12 {
		j.events = j.events[:12]
	}
}

type writer struct{ saved []byte }

func (w *writer) save(l Ledger) bool {
	b, _ := json.Marshal(l)
	if bytes.Equal(w.saved, b) {
		return true
	}
	if os.WriteFile("new.json", b, 0600) != nil || os.Rename("new.json", "usage.json") != nil {
		return false
	}
	w.saved = b
	return true
}

var apRe = regexp.MustCompile("(?m)^[ \\t]*((?:wlan|swlan|softap|ap)[0-9_.-]+) - TetheredState - lastError = 0")

func field(r *regexp.Regexp, s string) string {
	a := r.FindStringSubmatch(s)
	if len(a) > 1 {
		return a[1]
	}
	return ""
}
func addr(ap string) string {
	a := read(old + "address")
	ip := net.ParseIP(a)
	if !ip.IsPrivate() || ip.To4() == nil || ap == "" {
		return ""
	}
	for _, line := range strings.Split(cmd("ip", "-4", "-o", "addr", "show", "dev", ap), "\n") {
		f := strings.Fields(line)
		if len(f) > 3 && strings.Split(f[3], "/")[0] == a {
			return a
		}
	}
	return ""
}

var mu sync.Mutex
var snapshot []byte
var passFile = old + "password"
var endpoint = "https://127.0.0.1:8443/api"
var certFile = old + "cert-127.0.0.1.pem"

func getStatus(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
	if err != nil || !json.Valid(b) {
		w.WriteHeader(400)
		return
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(read(certFile))) {
		w.WriteHeader(503)
		return
	}
	tr := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}, DisableKeepAlives: true}
	req, _ := http.NewRequestWithContext(r.Context(), "POST", endpoint, bytes.NewReader(b))
	req.Header.Set("Authorization", r.Header.Get("Authorization"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://127.0.0.1:8443")
	cli := http.Client{Transport: tr, Timeout: 11 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, e := cli.Do(req)
	if e != nil {
		w.WriteHeader(502)
		w.Write([]byte(`{"err":"未连通 2.1 服务，请检查 8443 页面及本机证书"}`))
		return
	}
	defer resp.Body.Close()
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, io.LimitReader(resp.Body, 4<<20))
}
func handler(address string, hotspot ...bool) http.HandlerFunc {
	var gate sync.Mutex
	var count int
	var start time.Time
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != address || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "https://"+address) {
			w.WriteHeader(403)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.Method != "POST" {
			w.WriteHeader(404)
			return
		}
		gate.Lock()
		if time.Since(start) > time.Minute {
			start = time.Now()
			count = 0
		}
		blocked := count >= 10
		gate.Unlock()
		if blocked {
			w.WriteHeader(429)
			return
		}
		pw := read(passFile)
		if len(pw) < 12 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+pw)) != 1 {
			gate.Lock()
			count++
			gate.Unlock()
			w.WriteHeader(401)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/drive/chunk", "/drive/list", "/drive/on", "/drive/off", "/drive/get", "/drive/put", "/drive/remove":
			if len(hotspot) == 0 || !hotspot[0] || !hotspot76(address, r) {
				http.Error(w, "hotspot only", 403)
				return
			}
			disk76.serve(w, r)
		case "/api":
			getStatus(w, r)
		case "/status":
			mu.Lock()
			buf := snapshot
			mu.Unlock()
			w.Write(buf)
		case "/enhance":
			enhanced(w, r)
		case "/homewifi":
			home.handle(w, r)
		case "/hotspot":
			trial.handle(w, r)
		case "/remote":
			remoteRequest(w, r, address)
		case "/adguard":
			adguard(w, r)
		case "/subscriptions":
			subscriptions(w, r)
		case "/ota":
			updateRequest(w, r)
		case "/mobile":
			if !ready(cmd("getprop", "gsm.sim.state")) {
				w.WriteHeader(409)
				return
			}
			b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 16))
			v := string(b)
			if e != nil || (v != "enable" && v != "disable") {
				w.WriteHeader(400)
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			if exec.CommandContext(ctx, "/system/bin/svc", "data", v).Run() != nil {
				w.WriteHeader(503)
				return
			}
			w.Write([]byte("{}"))
		default:
			w.WriteHeader(404)
		}
	}
}
func ready(s string) bool {
	for _, v := range strings.Split(s, ",") {
		if v == "READY" || v == "LOADED" {
			return true
		}
	}
	return false
}
func radio(s string) map[string]int {
	m := map[string]int{}
	for _, k := range []struct {
		section, name, pattern string
		min, max               int
	}{
		{"CellSignalStrengthLte", "rsrp", "(?i)\\brsrp[=: ]+(-?[0-9]+)", -140, -43},
		{"CellSignalStrengthLte", "rsrq", "(?i)\\brsrq[=: ]+(-?[0-9]+)", -34, 3},
		{"CellIdentityLte", "tac", "(?i)\\bm?tac[=: ]+([0-9]+)", 0, 65535},
		{"CellSignalStrengthLte", "rssi", "(?i)\\brssi[=: ]+(-?[0-9]+)", -113, -51},
		{"CellIdentityLte", "pci", "(?i)\\bm?pci[=: ]+([0-9]+)", 0, 503},
		{"CellIdentityLte", "cell", "(?i)\\bm?ci[=: ]+([0-9]+)", 0, 268435455},
		{"CellIdentityLte", "earfcn", "(?i)\\bm?earfcn[=: ]+([0-9]+)", 0, 262143},
		{"CellIdentityLte", "band", "(?i)\\bm?bands?[=: ]+\\[?([0-9]+)", 1, 88},
	} {
		pattern := regexp.MustCompile(k.pattern)
		for _, line := range strings.Split(s, "\n") {
			if !strings.Contains(line, k.section) || !(strings.HasPrefix(strings.TrimSpace(line), "mSignalStrength=") || strings.HasPrefix(strings.TrimSpace(line), "mServiceState=") || strings.HasPrefix(strings.TrimSpace(line), "mCellInfo=") && strings.Contains(line, "mRegistered=YES")) {
				continue
			}
			z := strings.SplitN(line, k.section, 2)[1]
			z = strings.Split(z, "CellSignalStrength")[0]
			z = strings.Split(z, "CellIdentity")[0]
			z = strings.Split(z, "}")[0]
			n, e := strconv.Atoi(field(pattern, z))
			if e == nil && n >= k.min && n <= k.max {
				m[k.name] = n
				break
			}
		}
	}
	return m
}
func serve(a string) *listener78 {
	base := old + "cert-" + a
	cert := pair78(base)
	if cert == nil {
		return nil
	}
	host := a + ":8444"
	ln, e := net.Listen("tcp4", host)
	if e != nil {
		return nil
	}
	srv := &http.Server{Handler: handler(host, a != "127.0.0.1"), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 65 * time.Second, IdleTimeout: 12 * time.Second, MaxHeaderBytes: 4096}
	l := &listener78{Server: srv}
	l.cert.Store(cert)
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return l.cert.Load(), nil }}
	go func() { defer l.ended.Store(true); srv.Serve(tls.NewListener(ln, cfg)) }()
	fmt.Printf("https://%s/  SHA256 %x\n", host, sha256.Sum256(cert.Certificate[0]))
	return l
}
func main() {
	if len(os.Args) == 4 && os.Args[1] == "activate" {
		activate(os.Args[2], os.Args[3])
		return
	}
	syscall.Umask(0077)
	if len(os.Args) == 2 && os.Args[1] == "verify" {
		pw := read(passFile)
		if len(pw) < 12 {
			fmt.Println("ADMIN_CONFIG_ERROR")
			os.Exit(2)
		}
		r, _ := http.NewRequest("POST", "https://127.0.0.1:8444/api", strings.NewReader(`{"action":"status"}`))
		r.Header.Set("Authorization", "Bearer "+pw)
		out := httptest.NewRecorder()
		getStatus(out, r)
		var m map[string]any
		if out.Code != 200 || json.Unmarshal(out.Body.Bytes(), &m) != nil || m["ts"] == nil {
			fmt.Println("V21_API_CHECK_FAILED", out.Code)
			os.Exit(2)
		}
		fmt.Println("V21_API_OK")
		return
	}

	if len(os.Args) == 2 && os.Args[1] == "check" {
		fmt.Println("V60_OK")
		return
	}
	if os.Chdir("/data/adb/violet3") != nil {
		return
	}
	lf, e := os.OpenFile("lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil || syscall.Flock(int(lf.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return
	}
	defer lf.Close()
	key := read(passFile)
	if len(key) < 12 {
		return
	}
	home.load()
	load60()
	owner.load()
	load70()
	trial.start()
	load72()
	go watchExit64()
	go watchPrivate()
	ledger, canSave78 := history78("usage.json")
	boot := read("/proc/sys/kernel/random/boot_id")
	if boot == "" {
		boot = strconv.Itoa(os.Getpid())
	}
	var disk writer
	var logbook journal
	var book stationBook
	var apBook apBook61
	var clock routeClock
	var thermal []int
	var srv, local *listener78
	last := ""
	zone := time.FixedZone("CN", 28800)
	for {
		t := cmd("dumpsys", "tethering")
		if t == "" {
			time.Sleep(time.Second)
			t = cmd("dumpsys", "tethering")
		}
		ap := field(apRe, t)
		route := inspect51(ap, t, false, cmd)
		if t != "" {
			clock.sample(&route)
		}
		up := route.Up
		a := addr(ap)
		if a != last && srv != nil {
			srv.Close()
			srv = nil
		}
		last = a
		now := time.Now().In(zone)
		logbook.observe(now.Format("01-02 15:04:05"), ap, route.eventLine(), t != "")
		raw := read("/proc/net/dev")
		cur := counters(raw)
		valid := strings.Contains(raw, "|") && strings.Contains(raw, ":")
		if valid {
			ledger.step(now.Format("2006-01-02"), boot, cur)
		}

		sim := cmd("getprop", "gsm.sim.state")
		typ, op := "", ""
		sig := map[string]int{}
		if ready(sim) {
			typ = cmd("getprop", "gsm.network.type")
			op = cmd("getprop", "gsm.operator.alpha")
			if strings.Contains(typ, "LTE") {
				sig = radio(cmd("dumpsys", "telephony.registry"))
			}
		}
		owner.sync(ap, nil)
		go maintain65(ap)
		peers, available := collect62(ap, nil)
		route.Observed = forwarded63.evidence(ap)
		book.step(&ledger.Devices, now.Format("2006-01-02"), up, peers)
		pair61, ok61 := counters61(ap)
		path62 := up
		if path62 == "" && route.Guess != "" {
			path62 = "?" + route.Guess
		}
		if route.Observed == "多出口" || (up != "" && route.Observed != "" && route.Observed != up) {
			path62 = ""
		} else if up == "" && route.Observed != "" {
			path62 = "?" + route.Observed
		}
		apBook.step(&ledger.Devices, ap, path62, pair61, ok61)
		ok := valid && canSave78 && disk.save(ledger)
		temp, errTemp := strconv.Atoi(read("/sys/class/power_supply/battery/temp"))
		if errTemp == nil && temp >= -300 && temp <= 900 {
			thermal = append(thermal, temp)
			if len(thermal) > 20 {
				thermal = thermal[len(thermal)-20:]
			}
		}
		hist := []any{}
		for i := 6; i >= 0; i-- {
			k := now.AddDate(0, 0, -i).Format("2006-01-02")
			p, exists := ledger.History[k]
			if i == 0 {
				p = ledger.Daily
				exists = true
			}
			hist = append(hist, map[string]any{"date": k[5:], "bytes": p.Rx + p.Tx, "valid": exists})
		}
		data49 := dataSetting(sim, cmd)
		typ, op = simLabels(typ), simLabels(op)
		extra := sample60(now, temp, available && len(peers) == 0)
		extra["ETA70"] = eta70(extra)
		if event, ok := latest70(); ok {
			extra["Event70"] = event
		}
		extra["Radio72"] = radio72(sig, op)
		extra["Schedule72"] = summary72()
		go boot78(now, ap, available, len(peers))
		go tick70(now, route.Up, extra["Quality"].(quality60), extra["Hot"] == true, peers, available, sig, ap)
		extra["Counting"] = owner.info()
		extra["Outlet"] = routeWindow64.summary(ap, time.Now())
		extra["Traffic"] = ledger.summary60(now, extra["Config"].(settings60).Day)
		if extra["Hot"] != true {
			home.tick(up, ready(sim), data49)
		}
		b, _ := json.Marshal(map[string]any{"quota78": read78(), "extra60": extra, "route51": route, "home49": home.status(), "peers": peers, "staAvailable": available, "thermal": thermal, "version": releaseVersion, "upgrade": read("upgrade.status"), "events": logbook.events, "date": now.Format("2006-01-02"), "valid": valid, "history": hist, "radio": sig, "mobile": data49, "ready": ready(sim), "ap": ap, "up": up, "time": now.Format("01-02 15:04:05"), "sim": sim, "net": typ, "op": op, "today": ledger.Daily, "month": ledger.Monthly, "count": len(cur), "saved": ok})
		mu.Lock()
		snapshot = b
		mu.Unlock()
		local = local.check("127.0.0.1")
		srv = srv.check(a)
		if local == nil {
			local = serve("127.0.0.1")
		}
		if a != "" && srv == nil {
			srv = serve(a)
		}
		if t == "" || !valid || (a != "" && srv == nil) || local == nil {
			time.Sleep(10 * time.Second)
		} else {
			time.Sleep(time.Duration(extra["Seconds72"].(int)) * time.Second)
		}
	}
}
