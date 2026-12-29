package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Only a selected overlay address on a tunnel interface, never carrier CGNAT.
var tailRange = netip.MustParsePrefix("100.64.0.0/10")
var tunName = regexp.MustCompile(`^(tun[0-9]+|tailscale[0-9]+)$`)

func overlay(ip string) bool { a, e := netip.ParseAddr(ip); return e == nil && tailRange.Contains(a) }
func tunAddr(lines string) (string, string) {
	ip, dev := "", ""
	for _, line := range strings.Split(lines, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 || !tunName.MatchString(f[1]) || f[2] != "inet" {
			continue
		}
		p, e := netip.ParsePrefix(f[3])
		if e != nil || !tailRange.Contains(p.Addr()) {
			continue
		}
		if ip != "" {
			return "", ""
		}
		ip, dev = p.Addr().String(), f[1]
	}
	return ip, dev
}
func currentTun() (string, string) { return tunAddr(cmd("ip", "-4", "-o", "addr", "show")) }

type remotePair struct{ Host, Peer string }

func (p remotePair) valid() bool { return overlay(p.Host) && overlay(p.Peer) && p.Peer != p.Host }

const remoteConfig = "private-network.json"

var private struct {
	sync.Mutex
	pair                remotePair
	server              *http.Server
	iface, pin, problem string
}

func privateCert(host, path string) (tls.Certificate, error) {
	if pair, e := tls.LoadX509KeyPair(path, path); e == nil {
		leaf, e := x509.ParseCertificate(pair.Certificate[0])
		if e == nil && leaf.VerifyHostname(host) == nil && time.Now().Before(leaf.NotAfter) {
			return pair, nil
		}
	}
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return tls.Certificate{}, e
	}
	serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 126))
	if e != nil {
		return tls.Certificate{}, e
	}
	now := time.Now()
	t := &x509.Certificate{SerialNumber: serial.Add(serial, big.NewInt(1)), NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(1, 0, 0), IPAddresses: []net.IP{net.ParseIP(host)}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, t, t, &k.PublicKey, k)
	if e != nil {
		return tls.Certificate{}, e
	}
	b, e := x509.MarshalECPrivateKey(k)
	if e != nil {
		return tls.Certificate{}, e
	}
	data := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: b})...)
	if e = writePrivate(path, data); e != nil {
		return tls.Certificate{}, e
	}
	return tls.X509KeyPair(data, data)
}
func writePrivate(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".private-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	if ce := f.Close(); e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func closePrivate() {
	if s := private.server; s != nil {
		private.server = nil
		s.Close()
	}
	private.iface = ""
	private.pin = ""
}
func peerOnly(peer string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, e := net.SplitHostPort(r.RemoteAddr)
		if e != nil || ip != peer || !overlay(peer) {
			w.WriteHeader(403)
			return
		}
		h.ServeHTTP(w, r)
	})
}
func listenPrivate(p remotePair, dev string) (net.Listener, error) {
	if !p.valid() || !tunName.MatchString(dev) {
		return nil, errors.New("invalid tunnel")
	}
	lc := net.ListenConfig{Control: func(_, addr string, c syscall.RawConn) error {
		var err error
		if e := c.Control(func(fd uintptr) {
			err = syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, dev)
		}); e != nil {
			return e
		}
		return err
	}}
	return lc.Listen(context.Background(), "tcp4", p.Host+":8444")
}
func reconcilePrivate(ip, dev string) {
	p := private.pair
	private.problem = ""
	if !p.valid() {
		closePrivate()
		return
	}
	if p.Host != ip || !tunName.MatchString(dev) {
		closePrivate()
		private.problem = "红米私网未连接或地址已变化，请核对 Tailscale"
		return
	}
	if private.server != nil && private.iface == dev {
		return
	}
	closePrivate()
	cert, e := privateCert(ip, "private-network.pem")
	if e != nil {
		private.problem = "无法生成私网证书"
		return
	}
	ln, e := listenPrivate(p, dev)
	if e != nil {
		private.problem = "无法绑定私网接口，请检查 VPN 和系统权限"
		return
	}
	s := &http.Server{Handler: peerOnly(p.Peer, handler(ip+":8444")), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 65 * time.Second, IdleTimeout: 12 * time.Second, MaxHeaderBytes: 4096}
	private.server = s
	private.iface = dev
	private.pin = digest(cert.Certificate[0])
	go func() {
		s.Serve(tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}))
		private.Lock()
		defer private.Unlock()
		if private.server == s {
			private.server = nil
			private.pin = ""
			private.problem = "监听中断，正在重试"
		}
	}()
}
func watchPrivate() {
	private.Lock()
	var p remotePair
	if json.Unmarshal([]byte(read(remoteConfig)), &p) == nil && p.valid() {
		private.pair = p
	}
	private.Unlock()
	for {
		private.Lock()
		on := private.pair.valid()
		private.Unlock()
		if on {
			ip, dev := currentTun()
			private.Lock()
			reconcilePrivate(ip, dev)
			private.Unlock()
		}
		time.Sleep(15 * time.Second)
	}
}
func remoteRequest(w http.ResponseWriter, r *http.Request, address string) {
	enc := json.NewEncoder(w)
	fail := func(msg string) { enc.Encode(map[string]string{"error": msg}) }
	var q struct{ Action, Host, Peer string }
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
	if e != nil || json.Unmarshal(b, &q) != nil {
		fail("请求无效")
		return
	}
	h, _, _ := net.SplitHostPort(address)
	remote := overlay(h)
	if remote && q.Action != "status" {
		fail("请连接红米热点修改授权")
		return
	}
	ip, dev := currentTun()
	private.Lock()
	defer private.Unlock()
	if q.Action == "enable" || q.Action == "disable" {
		p := remotePair{}
		if q.Action == "enable" {
			p = remotePair{q.Host, q.Peer}
			if !p.valid() || p.Host != ip || !tunName.MatchString(dev) {
				fail("请核对两台手机的 Tailscale IPv4，不能相同")
				return
			}
		}
		b, _ := json.Marshal(p)
		if writePrivate(remoteConfig, b) != nil {
			fail("无法保存私网配置")
			return
		}
		if private.pair != p {
			closePrivate()
		}
		private.pair = p
	} else if q.Action != "status" {
		fail("不支持的操作")
		return
	}
	if !remote {
		reconcilePrivate(ip, dev)
	}
	enc.Encode(map[string]any{"host": ip, "peer": private.pair.Peer, "enabled": private.pair.valid(), "ready": private.server != nil, "pin": private.pin, "message": private.problem, "remote": remote})
}
