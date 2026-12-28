package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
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
	if l.Day != day {
		l.Day = day
		l.Daily = Pair{}
	}
	if l.Month != day[:7] {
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
func save(l Ledger) bool {
	b, _ := json.Marshal(l)
	return os.WriteFile("new.json", b, 0600) == nil && os.Rename("new.json", "usage.json") == nil
}

var apRe = regexp.MustCompile("(?m)^[ \\t]*((?:wlan|swlan|softap|ap)[0-9_.-]+) - TetheredState - lastError = 0")
var upRe = regexp.MustCompile("Current upstream: *([a-zA-Z0-9_.-]+)")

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
var key string

func handler(address string) http.HandlerFunc {
	var gate sync.Mutex
	var count int
	var start time.Time
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != address {
			w.WriteHeader(403)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.URL.Path != "/status" || r.Method != "POST" {
			w.WriteHeader(404)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) != 1 {
			gate.Lock()
			if time.Since(start) > time.Minute {
				count = 0
				start = time.Now()
			}
			count++
			n := count
			gate.Unlock()
			if n > 8 {
				w.WriteHeader(429)
			} else {
				w.WriteHeader(401)
			}
			return
		}
		mu.Lock()
		buf := snapshot
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(buf)
	}
}
func serve(a string) *http.Server {
	base := old + "cert-" + a
	cert, e := tls.LoadX509KeyPair(base+".pem", base+".key")
	if e != nil {
		return nil
	}
	host := a + ":8444"
	ln, e := net.Listen("tcp4", host)
	if e != nil {
		return nil
	}
	srv := &http.Server{Handler: handler(host), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 6 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 12 * time.Second, MaxHeaderBytes: 4096}
	go srv.Serve(tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}))
	fmt.Printf("https://%s/  SHA256 %x\n", host, sha256.Sum256(cert.Certificate[0]))
	return srv
}
func main() {
	syscall.Umask(0077)
	if len(os.Args) == 2 && os.Args[1] == "check" {
		fmt.Println("V3_OK")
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
	key = read("key")
	if len(key) < 20 {
		return
	}
	var ledger Ledger
	if raw := read("usage.json"); raw != "" && json.Unmarshal([]byte(raw), &ledger) != nil {
		fmt.Println("usage error")
		return
	}
	boot := read("/proc/sys/kernel/random/boot_id")
	if boot == "" {
		boot = strconv.Itoa(os.Getpid())
	}
	var srv, local *http.Server
	last := ""
	zone := time.FixedZone("CN", 28800)
	for {
		t := cmd("dumpsys", "tethering")
		ap := field(apRe, t)
		up := field(upRe, t)
		a := addr(ap)
		if a != last && srv != nil {
			srv.Close()
			srv = nil
		}
		last = a
		now := time.Now().In(zone)
		cur := counters(read("/proc/net/dev"))
		ledger.step(now.Format("2006-01-02"), boot, cur)
		ok := true
		if len(cur) > 0 || read("usage.json") == "" {
			ok = save(ledger)
		}
		sim := cmd("getprop", "gsm.sim.state")
		typ, op := "", ""
		if strings.Contains(sim, "READY") || strings.Contains(sim, "LOADED") {
			typ = cmd("getprop", "gsm.network.type")
			op = cmd("getprop", "gsm.operator.alpha")
		}
		b, _ := json.Marshal(map[string]any{"ap": ap, "up": up, "time": now.Format("01-02 15:04:05"), "sim": sim, "net": typ, "op": op, "today": ledger.Daily, "month": ledger.Monthly, "count": len(cur), "saved": ok})
		mu.Lock()
		snapshot = b
		mu.Unlock()
		if local == nil {
			local = serve("127.0.0.1")
		}
		if a != "" && srv == nil {
			srv = serve(a)
		}
		time.Sleep(30 * time.Second)
	}
}
