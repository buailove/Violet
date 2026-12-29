package main

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTunnel47(t *testing.T) {
	carrier := "4: rmnet_data2 inet 100.98.1.1/30 scope global rmnet_data2\n"
	if ip, _ := tunAddr(carrier); ip != "" {
		t.Fatal("carrier")
	}
	src := carrier + "5: tun0    inet 100.77.1.1/32 scope global tun0\n"
	if ip, dev := tunAddr(src); ip != "100.77.1.1" || dev != "tun0" {
		t.Fatal(ip, dev)
	}
	if ip, _ := tunAddr(src + "6: tun1 inet 100.77.1.2/32"); ip != "" {
		t.Fatal("ambiguous")
	}
	for _, p := range []remotePair{{"100.77.1.1", "100.77.1.1"}, {"0.0.0.0", "100.77.1.1"}, {"100.77.1.1", "100.128.1.1"}, {"100.77.1.1", "192.168.1.2"}} {
		if p.valid() {
			t.Fatal(p)
		}
	}
}
func TestRemoteGuard47(t *testing.T) {
	peer := "100.77.1.2"
	h := peerOnly(peer, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, ip := range []string{"100.77.1.3", peer, "127.0.0.1"} {
		r := httptest.NewRequest("POST", "/remote", nil)
		r.RemoteAddr = ip + ":3000"
		r.Header.Set("X-Forwarded-For", peer)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if (ip == peer) != (w.Code == 204) {
			t.Fatal(ip, w.Code)
		}
	}
	w := httptest.NewRecorder()
	remoteRequest(w, httptest.NewRequest("POST", "/remote", strings.NewReader(`{"action":"enable"}`)), "100.77.1.1:8444")
	if !strings.Contains(w.Body.String(), "请连接红米热点") {
		t.Fatal(w.Body.String())
	}
}
func TestRemoteTLS47(t *testing.T) {
	ip := "100.77.1.1"
	p := filepath.Join(t.TempDir(), "pair.pem")
	pair, e := privateCert(ip, p)
	if e != nil {
		t.Fatal(e)
	}
	pin := digest(pair.Certificate[0])
	again, e := privateCert(ip, p)
	if e != nil || digest(again.Certificate[0]) != pin {
		t.Fatal("pin changed")
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0600 {
		t.Fatal(st.Mode())
	}
	cert, _ := x509.ParseCertificate(pair.Certificate[0])
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	if cert.VerifyHostname("100.77.1.2") == nil {
		t.Fatal("wrong ip accepted")
	}
	ln, e := tls.Listen("tcp4", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12})
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	done := make(chan error, 1)
	go func() {
		c, e := ln.Accept()
		if e == nil {
			e = c.(*tls.Conn).Handshake()
			c.Close()
		}
		done <- e
	}()
	c, e := tls.DialWithDialer(&net.Dialer{}, "tcp4", ln.Addr().String(), &tls.Config{RootCAs: roots, ServerName: ip, MinVersion: tls.VersionTLS12})
	if e != nil {
		t.Fatal(e)
	}
	c.Close()
	if e = <-done; e != nil {
		t.Fatal(e)
	}
}
