package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestChunk77(t *testing.T) {
	d := drive76{dir: t.TempDir() + "/data"}
	call := func(path string, body []byte) map[string]any {
		r := httptest.NewRequest("POST", "/drive/"+path, bytes.NewReader(body))
		w := httptest.NewRecorder()
		d.serve(w, r)
		var a map[string]any
		if json.Unmarshal(w.Body.Bytes(), &a) != nil {
			t.Fatal(w.Body.String())
		}
		return a
	}
	call("on", nil)
	defer call("off", nil)
	total := chunk77*2 + 73
	if os.Getenv("VIOLET_LARGE_TEST") == "1" {
		total = (4 << 30) + 73
	}
	_, _, free, e := d.scan()
	if e != nil || free < total {
		t.Fatal("not enough test storage", free)
	}
	url := func(offset, size int64) string {
		return fmt.Sprintf("chunk?name=test.bin&key=0123456789abcdef0123456789abcdef&total=%d&offset=%d", size, offset)
	}
	b := make([]byte, chunk77)
	if call(url(0, free+1), b)["error"] == nil || call(url(chunk77, total), b)["error"] == nil {
		t.Fatal("space or offset")
	}
	h := sha256.New()
	for off := int64(0); off < total; off += chunk77 {
		data := b[:min(total-off, chunk77)]
		data[0] = byte(off / chunk77)
		h.Write(data)
		a := call(url(off, total), data)
		if a["next"] != float64(off+int64(len(data))) {
			t.Fatal(off, a)
		}
		if off == 0 {
			if call(url(off, total), data)["next"] != a["next"] {
				t.Fatal("retry")
			}
			data[1] = 1
			if call(url(off, total), data)["error"] == nil {
				t.Fatal("mixed retry")
			}
			data[1] = 0
			if len(call("list", nil)["files"].([]any)) != 0 {
				t.Fatal("published partial")
			}
		}
		if off+int64(len(data)) == total && call(url(off, total), data)["file"] == nil {
			t.Fatal("lost final reply")
		}
	}
	rows, used, _, err := d.scan()
	if err != nil || len(rows) != 1 || used != total || rows[0].ID != fmt.Sprintf("f%x", h.Sum(nil)) {
		t.Fatal(rows, used, err)
	}
	f, err := os.Open(d.dir + "/" + rows[0].ID + "/data")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := sha256.New()
	stream77(&sink77{out}, f)
	if !bytes.Equal(out.Sum(nil), h.Sum(nil)) {
		t.Fatal("download content")
	}
	t.Log("verified upload and download", total)
	call("off", nil)
	call("on", nil)
	call(url(0, chunk77*2), b)
	call("off", nil)
	if _, err := os.Stat(d.dir + "/.parts77"); !os.IsNotExist(err) {
		t.Fatal("stale partial")
	}
}

type sink77 struct{ io.Writer }

func (*sink77) Header() http.Header { return http.Header{} }
func (*sink77) WriteHeader(int)     {}
