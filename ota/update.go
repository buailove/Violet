package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

const releaseCode = 75
const releaseVersion = "7.5"
const repo = "https://raw.githubusercontent.com/buailove/Violet/main/"
const target = "violet-android17-arm64"

//go:embed release-v2.pub
var publicKey string

type Release struct {
	Code                  int
	Target, Digest, Notes string
}

func (x Release) version() string { return fmt.Sprintf("%d.%d", x.Code/10, x.Code%10) }
func manifest(b []byte, key string) (Release, error) {
	var env struct{ Payload, Signature []byte }
	var x Release
	k, e := base64.StdEncoding.DecodeString(strings.TrimSpace(key))
	if e != nil || len(k) != 32 || json.Unmarshal(b, &env) != nil || !ed25519.Verify(k, env.Payload, env.Signature) || json.Unmarshal(env.Payload, &x) != nil {
		return x, errors.New("更新清单签名无效")
	}
	hash, e := hex.DecodeString(x.Digest)
	if e != nil || len(hash) != 32 || x.Target != target || x.Code < releaseCode || x.Code > 99999 {
		return x, errors.New("不适用的设备或旧版本")
	}
	return x, nil
}

// Standalone Android builds lack libc DNS. Resolve one fixed host with
// the system resolver when available. TLS still checks the GitHub hostname.
func githubDial(ctx context.Context, network, addr string) (net.Conn, error) {
	const host = "raw.githubusercontent.com"
	if addr != host+":443" {
		return nil, errors.New("host")
	}
	d := net.Dialer{Timeout: 8 * time.Second}
	if runtime.GOOS == "android" {
		probe, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		out, _ := exec.CommandContext(probe, "/system/bin/ping", "-c", "1", "-W", "1", host).Output()
		hit := regexp.MustCompile(`(?m)^PING [^(]*\(([0-9.]+)\)`).FindSubmatch(out)
		if len(hit) == 2 {
			ip := net.ParseIP(string(hit[1]))
			if ip.To4() != nil && ip.IsGlobalUnicast() && !ip.IsPrivate() {
				if c, e := d.DialContext(ctx, "tcp4", ip.String()+":443"); e == nil {
					return c, nil
				}
			}
		}
	}
	return d.DialContext(ctx, network, addr)
}
func download(ctx context.Context, path string, max int64) ([]byte, error) {
	cli := http.Client{Timeout: 32 * time.Second, Transport: &http.Transport{DialContext: githubDial, DisableCompression: true, DisableKeepAlives: true, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, "GET", repo+path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New("http")
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if int64(len(b)) > max {
		return nil, errors.New("size")
	}
	return b, e
}
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func unpack(raw []byte, x Release) ([]byte, error) {
	_, enc, ok := bytes.Cut(raw, []byte("\nPAYLOAD\n"))
	if !ok {
		return nil, errors.New("格式错误")
	}
	z, e := gzip.NewReader(base64.NewDecoder(base64.StdEncoding, bytes.NewReader(enc)))
	if e != nil {
		return nil, e
	}
	defer z.Close()
	b, e := io.ReadAll(io.LimitReader(z, 24<<20+1))
	if e != nil || len(b) > 24<<20 || digest(b) != x.Digest || !bytes.HasPrefix(b, []byte("\x7fELF")) {
		return nil, errors.New("服务程序校验失败")
	}
	return b, nil
}

var updateLock sync.Mutex
var pending Release
var until time.Time
var ticket string
var installing bool
var fetch = download

func updateRequest(w http.ResponseWriter, r *http.Request) {
	send := func(v any) { json.NewEncoder(w).Encode(v) }
	fail := func(v string) { send(map[string]any{"error": v}) }
	var q struct{ Action, Ticket string }
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 512))
	if e != nil || json.Unmarshal(b, &q) != nil {
		w.WriteHeader(400)
		return
	}
	if !updateLock.TryLock() {
		fail("正在处理另一项更新")
		return
	}
	defer updateLock.Unlock()
	if installing {
		fail("升级已启动，请稍后刷新")
		return
	}
	switch q.Action {
	case "check":
		ticket = ""
		raw, e := fetch(r.Context(), "releases/stable-v2.json", 8192)
		if e != nil {
			fail("红米无法读取 GitHub 更新清单，请检查网络与时间")
			return
		}
		x, err := manifest(raw, publicKey)
		if err != nil {
			fail(err.Error())
			return
		}
		if x.Code > releaseCode {
			t := make([]byte, 24)
			if _, e = rand.Read(t); e != nil {
				fail("无法生成确认码")
				return
			}
			ticket = hex.EncodeToString(t)
			until = time.Now().Add(5 * time.Minute)
			pending = x
		}
		send(map[string]any{"version": x.version(), "ticket": ticket, "notes": x.Notes})
	case "install":
		if !trial.TryLock() {
			fail("热点忙，请稍后再试")
			return
		}
		busyAP := trial.phase != ""
		trial.Unlock()
		if busyAP {
			fail("请先结束热点试用")
			return
		}
		if ticket == "" || q.Ticket != ticket || time.Now().After(until) || pending.Code <= releaseCode {
			fail("请重新检查更新")
			return
		}
		ticket = ""
		if cmd("getprop", "ro.product.device") != "violet" || cmd("getprop", "ro.build.version.release") != "17" {
			fail("设备或系统版本不匹配")
			return
		}
		raw, e := fetch(r.Context(), fmt.Sprintf("dist/Violet%d.sh", pending.Code), 12<<20)
		if e != nil {
			fail("下载失败，旧版本未更改")
			return
		}
		bin, e := unpack(raw, pending)
		if e != nil {
			fail("升级文件校验失败，旧版本未更改")
			return
		}
		if !prepare(bin, pending) {
			fail("升级预检失败，请检查红米存储空间与 2.1 服务")
			return
		}
		c := exec.Command("./monitor", "activate", pending.Digest, pending.version())
		c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if c.Start() != nil {
			fail("无法启动升级进程")
			return
		}
		installing = true
		go func() { c.Wait(); updateLock.Lock(); installing = false; updateLock.Unlock() }()
		send(map[string]bool{"started": true})
	default:
		w.WriteHeader(400)
	}
}
func runFor(seconds int, args ...string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(seconds)*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, args[0], args[1:]...).Run() == nil
}
func prepare(bin []byte, x Release) bool {
	os.Remove(".next")
	if os.WriteFile(".next", bin, 0700) != nil || os.Chmod(".next", 0700) != nil {
		return false
	}
	b, e := os.ReadFile(".next")
	if e != nil || digest(b) != x.Digest {
		return false
	}
	return runFor(6, "./.next", "check") && runFor(16, "./.next", "verify")
}
func health(want string) bool {
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(read(certFile))) {
		return false
	}
	c := http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}, DisableKeepAlives: true}, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, _ := http.NewRequest("POST", "https://127.0.0.1:8444/status", nil)
	r.Header.Set("Authorization", "Bearer "+read(passFile))
	resp, e := c.Do(r)
	if e != nil {
		return false
	}
	defer resp.Body.Close()
	var s struct{ Version string }
	return resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&s) == nil && s.Version == want
}
func state(s string) { os.WriteFile("upgrade.status", []byte(s), 0600) }
func swap(stop, start, healthy func() bool) string {
	if !stop() {
		return "停止失败，请检查旧服务"
	}
	if os.Rename(".next", "monitor") != nil {
		start()
		return "替换失败，已尝试恢复"
	}
	if start() && healthy() {
		return "升级成功"
	}
	if !stop() {
		return "新服务异常，需手动检查"
	}
	if os.Rename("previous.ota", "monitor") == nil && start() {
		return "启动检查失败，已回退"
	}
	return "恢复失败，请通过 ADB 检查"
}
func activate(hash, want string) {
	if os.Chdir("/data/adb/violet3") != nil {
		return
	}
	syscall.Umask(0077)
	time.Sleep(2 * time.Second)
	b, e := os.ReadFile(".next")
	if e != nil || digest(b) != hash {
		state("更新文件已变化")
		return
	}
	old, e := os.ReadFile("monitor")
	if e != nil || os.WriteFile(".old.tmp", old, 0700) != nil || os.Chmod(".old.tmp", 0700) != nil || os.Rename(".old.tmp", "previous.ota") != nil {
		state("创建备份失败")
		return
	}
	stop := func() bool {
		id := read("pid")
		if id == "" {
			return false
		}
		if !runFor(5, "/system/bin/sh", "stop") {
			return false
		}
		for i := 0; i < 30; i++ {
			if _, err := os.Stat("/proc/" + id + "/exe"); os.IsNotExist(err) {
				return true
			}
			time.Sleep(200 * time.Millisecond)
		}
		return false
	}
	start := func() bool { return runFor(35, "/system/bin/sh", "start") }
	state("正在更新")
	state(swap(stop, start, func() bool { return health(want) }))
}
