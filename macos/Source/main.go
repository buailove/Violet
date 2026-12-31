package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed panel.html
var panel []byte

//go:embed connect.html
var connect []byte

//go:embed bridge.js
var js []byte
var mismatch = errors.New("证书指纹不一致，请在红米核对")
var tail = netip.MustParsePrefix("100.64.0.0/10")

func valid(ip string) bool {
	a, e := netip.ParseAddr(ip)
	return e == nil && a.Is4() && (a.IsPrivate() || tail.Contains(a))
}
func gateway() string {
	b, _ := exec.Command("/sbin/route", "-n", "get", "default").Output()
	f := strings.Fields(string(b))
	for i, v := range f {
		if v == "gateway:" && i+1 < len(f) && valid(f[i+1]) && !tail.Contains(netip.MustParseAddr(f[i+1])) {
			return f[i+1]
		}
	}
	return ""
}
func nonce() string { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func pinned(ip, pin string) *http.Client {
	// Self-signed device leaf is authenticated by the out-of-band SHA256 pin on every TLS handshake.
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: true, VerifyConnection: func(s tls.ConnectionState) error {
		if len(s.PeerCertificates) == 0 {
			return mismatch
		}
		c := s.PeerCertificates[0]
		if fmt.Sprintf("%x", sha256.Sum256(c.Raw)) != pin {
			return mismatch
		}
		if time.Now().Before(c.NotBefore) || time.Now().After(c.NotAfter) {
			return errors.New("证书时间异常")
		}
		return c.VerifyHostname(ip)
	}}
	return &http.Client{Transport: &http.Transport{TLSClientConfig: cfg, TLSHandshakeTimeout: 7 * time.Second, DialContext: (&net.Dialer{Timeout: 6 * time.Second}).DialContext, IdleConnTimeout: 15 * time.Second}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Timeout: 130 * time.Second}
}

type target struct {
	vault    *vault
	base, id string
	c        *http.Client
}
type app struct {
	host, token, file string
	mu                sync.Mutex
	pins              map[string]string
	active            atomic.Pointer[target]
	last              atomic.Int64
	quit              chan struct{}
	once              sync.Once
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

var paths = regexp.MustCompile("^/(api|enhance|homewifi|hotspot|status|remote|adguard|subscriptions|ota|mobile|drive/(chunk|list|on|off|remove|get|put))$")

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if r.Host != a.host {
		w.WriteHeader(403)
		return
	}
	p := r.URL.Path
	if r.Method == "GET" {
		h.Set("Content-Type", "text/html; charset=utf-8")
		switch p {
		case "/":
			w.Write(connect)
		case "/panel":
			w.Write(panel)
		case "/bridge.js":
			h.Set("Content-Type", "text/javascript")
			w.Write(js)
		default:
			w.WriteHeader(404)
		}
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+a.host || r.Header.Get("X-Violet") != a.token {
		w.WriteHeader(403)
		return
	}
	a.last.Store(time.Now().Unix())
	switch p {
	case "/quit":
		a.once.Do(func() { close(a.quit) })
		reply(w, true)
		return
	case "/ping":
		reply(w, true)
		return
	case "/info":
		a.mu.Lock()
		defer a.mu.Unlock()
		ips := []string{}
		for ip := range a.pins {
			ips = append(ips, ip)
		}
		last, _ := os.ReadFile(a.file + ".last")
		reply(w, map[string]any{"gateway": gateway(), "saved": ips, "last": string(last)})
		return
	case "/bind":
		a.mu.Lock()
		defer a.mu.Unlock()
		var q struct {
			IP, Pin string
			Save    bool
		}
		fail := func(s string) { reply(w, map[string]string{"error": s}) }
		if json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&q) != nil || !valid(q.IP) {
			fail("请填写红米热点网关或 Tailscale IPv4 地址")
			return
		}
		if q.Pin == "" {
			q.Pin = a.pins[q.IP]
		}
		if b, e := hex.DecodeString(q.Pin); e != nil || len(b) != 32 {
			fail("请先填写红米上的 64 位证书指纹")
			return
		}
		t := &target{&vault{account: q.IP + "-" + strings.ToLower(q.Pin)}, "https://" + q.IP + ":8444", nonce(), pinned(q.IP, strings.ToLower(q.Pin))}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, "GET", t.base+"/", nil)
		resp, e := t.c.Do(req)
		if errors.Is(e, mismatch) {
			fail(mismatch.Error() + "。已停止连接，未发送密码。")
			return
		}
		if e != nil {
			fail("无法建立可信连接，请检查红米地址、8444 服务、证书有效期和网络。")
			return
		}
		resp.Body.Close()
		if resp.StatusCode != 200 {
			fail("红米未允许本机访问，请检查远程授权")
			return
		}
		if q.Save {
			a.pins[q.IP] = q.Pin
		} else {
			delete(a.pins, q.IP)
		}
		b, _ := json.Marshal(a.pins)
		saved := atomicWrite(a.file, b) == nil
		if saved && q.Save {
			saved = atomicWrite(a.file+".last", []byte(q.IP)) == nil
		}
		if prev := a.active.Swap(t); prev != nil {
			prev.c.CloseIdleConnections()
		}
		reply(w, map[string]any{"id": t.id, "saved": saved})
		return
	}
	t := a.active.Load()
	if t == nil || r.Header.Get("X-Device") != t.id || !(paths.MatchString(p) || p == "/pick76" || p == "/saved" || p == "/forget") {
		w.WriteHeader(403)
		return
	}
	if p == "/pick76" {
		http.NewResponseController(w).SetWriteDeadline(time.Now().Add(61 * time.Minute))
		msg, e := transfer(r, t)
		if e != nil {
			reply(w, map[string]string{"error": e.Error()})
		} else {
			reply(w, map[string]string{"message": msg})
		}
		return
	}
	if p == "/saved" {
		reply(w, map[string]string{"token": t.vault.restore()})
		return
	}
	if p == "/forget" {
		reply(w, map[string]bool{"ok": t.vault.forget()})
		return
	}
	u := t.base + p
	if r.URL.RawQuery != "" {
		u += "?" + r.URL.RawQuery
	}
	req, e := http.NewRequestWithContext(r.Context(), "POST", u, r.Body)
	if e != nil {
		w.WriteHeader(400)
		return
	}
	req.ContentLength = r.ContentLength
	req.Header.Set("Origin", t.base)
	auth := r.Header.Get("Authorization")
	req.Header.Set("Authorization", t.vault.auth(auth))
	req.Header.Set("Content-Type", r.Header.Get("Content-Type"))
	resp, e := t.c.Do(req)
	if e != nil {
		w.WriteHeader(502)
		reply(w, map[string]string{"err": "红米连接中断，请重新核对网络与证书"})
		return
	}
	defer resp.Body.Close()
	if p == "/api" && resp.StatusCode == 200 && r.Header.Get("X-Remember") == "yes" && strings.HasPrefix(auth, "Bearer ") && auth == req.Header.Get("Authorization") {
		h.Set("X-Remembered", fmt.Sprint(t.vault.save(strings.TrimPrefix(auth, "Bearer "))))
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		w.WriteHeader(502)
		return
	}
	if resp.Header.Get("Content-Type") == "application/octet-stream" {
		h.Set("Content-Type", "application/octet-stream")
	} else {
		h.Set("Content-Type", "application/json")
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
func atomicWrite(name string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(name), ".pins-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(data); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), name)
}
func main() {
	dir, e := os.UserConfigDir()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	dir = filepath.Join(dir, "VioletPad")
	os.MkdirAll(dir, 0700)
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	a := &app{host: ln.Addr().String(), token: nonce(), file: filepath.Join(dir, "pins.json"), quit: make(chan struct{})}
	b, _ := os.ReadFile(a.file)
	if json.Unmarshal(b, &a.pins) != nil || a.pins == nil {
		a.pins = map[string]string{}
	}
	a.last.Store(time.Now().Unix())
	s := &http.Server{Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 150 * time.Second, WriteTimeout: 160 * time.Second, IdleTimeout: 30 * time.Second}
	go s.Serve(ln)
	u := "http://" + a.host + "/#" + a.token
	if runtime.GOOS == "darwin" {

		if err := window(u, a.quit); err != nil {
			warn(err)
		}
		s.Close()
		return
	}
	fmt.Println(u)
	for {
		select {
		case <-a.quit:
			time.Sleep(300 * time.Millisecond)
			s.Close()
			return
		case <-time.After(15 * time.Second):
			if time.Now().Unix()-a.last.Load() > 300 {
				s.Close()
				return
			}
		}
	}
}
