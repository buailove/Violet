package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestSignedUpdate(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	key := base64.StdEncoding.EncodeToString(pub)
	bin := []byte("\x7fELFx")
	x := Release{releaseCode + 1, target, digest(bin), "test"}
	sign := func(v Release) []byte {
		b, _ := json.Marshal(v)
		env, _ := json.Marshal(map[string][]byte{"Payload": b, "Signature": ed25519.Sign(priv, b)})
		return env
	}
	ok := sign(x)
	if _, e := manifest(ok, key); e != nil {
		t.Fatal(e)
	}
	wrong := x
	wrong.Target = "other"
	if _, e := manifest(sign(wrong), key); e == nil {
		t.Fatal("device")
	}
	old := x
	old.Code = releaseCode - 1
	if _, e := manifest(sign(old), key); e == nil {
		t.Fatal("downgrade")
	}
	if _, e := manifest(ok, publicKey); e == nil {
		t.Fatal("key")
	}
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	z.Write(bin)
	z.Close()
	raw := []byte("ignore shell\nPAYLOAD\n" + base64.StdEncoding.EncodeToString(buf.Bytes()))
	if _, e := unpack(raw, x); e != nil {
		t.Fatal(e)
	}
	if _, e := unpack(raw[:len(raw)-6], x); e == nil {
		t.Fatal("truncated")
	}
	bad := x
	bad.Digest = digest([]byte("bad"))
	if _, e := unpack(raw, bad); e == nil {
		t.Fatal("digest")
	}
	orig, of := publicKey, fetch
	defer func() { publicKey = orig; fetch = of; ticket = "" }()
	publicKey = key
	fetch = func(context.Context, string, int64) ([]byte, error) { return ok, nil }
	call := func(body string) string {
		r := httptest.NewRequest("POST", "/ota", strings.NewReader(body))
		w := httptest.NewRecorder()
		updateRequest(w, r)
		return w.Body.String()
	}
	if !strings.Contains(call(`{"Action":"check"}`), "ticket") || ticket == "" {
		t.Fatal("check")
	}
	if !strings.Contains(call(`{"Action":"install","Ticket":"invalid"}`), "error") {
		t.Fatal("unconfirmed")
	}
}
func TestSwap(t *testing.T) {
	t.Chdir(t.TempDir())
	yes := func() bool { return true }
	for _, pass := range []bool{false, true} {
		os.WriteFile("monitor", []byte("old"), 0700)
		os.WriteFile("previous.ota", []byte("old"), 0700)
		os.WriteFile(".next", []byte("new"), 0700)
		status := swap(yes, yes, func() bool { return pass })
		if pass && read("monitor") != "new" || !pass && read("monitor") != "old" {
			t.Fatal(status)
		}
	}
}

func TestPublished41(t *testing.T) {
	if testing.Short() {
		t.Skip("release check")
	}
	b, err := os.ReadFile("../releases/stable-v2.json")
	if err != nil {
		t.Fatal(err)
	}
	x, err := manifest(b, publicKey)
	if err != nil {
		t.Fatal(err)
	}
	pkg, e := os.ReadFile(fmt.Sprintf("../dist/Violet%d.sh", x.Code))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = unpack(pkg, x); e != nil {
		t.Fatal(e)
	}
	if x.Code == releaseCode {
		orig := fetch
		defer func() { fetch = orig }()
		fetch = func(context.Context, string, int64) ([]byte, error) { return b, nil }
		r := httptest.NewRequest("POST", "/ota", strings.NewReader(`{"action":"check"}`))
		w := httptest.NewRecorder()
		updateRequest(w, r)
		if !strings.Contains(w.Body.String(), `"ticket":""`) {
			t.Fatal(w.Body.String())
		}
	}
}
