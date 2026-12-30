package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLocalDrive76(t *testing.T) {
	lines := "5: wlan2    inet 192.168.33.1/24 brd 192.168.33.255 scope global wlan2"
	for _, v := range []struct {
		peer string
		yes  bool
	}{{"192.168.33.4:80", true}, {"192.168.34.4:80", false}, {"127.0.0.1:80", false}, {"100.71.1.1:80", false}, {"192.168.33.1:80", false}} {
		if local76("192.168.33.1", v.peer, lines) != v.yes {
			t.Fatal(v)
		}
	}
	oldPass := passFile
	defer func() { passFile = oldPass }()
	passFile = t.TempDir() + "/password"
	os.WriteFile(passFile, []byte("sample-credential"), 0600)
	for _, auth := range []bool{false, true} {
		r := httptest.NewRequest("POST", "https://127.0.0.1:8444/drive/on", nil)
		expect := 401
		if auth {
			r.Header.Set("Authorization", "Bearer sample-credential")
			expect = 403
		}
		w := httptest.NewRecorder()
		handler("127.0.0.1:8444")(w, r)
		if w.Code != expect {
			t.Fatal(w.Code)
		}
	}
}
func TestFileStorage76(t *testing.T) {
	d := drive76{dir: t.TempDir() + "/drive"}
	req := func(path, b string, extra ...int64) string {
		r := httptest.NewRequest("POST", "/drive/"+path, strings.NewReader(b))
		if len(extra) > 0 {
			r.ContentLength = extra[0]
		}
		w := httptest.NewRecorder()
		d.serve(w, r)
		return w.Body.String()
	}
	check := func(s, sub string) {
		t.Helper()
		if !strings.Contains(s, sub) {
			t.Fatal(s, sub)
		}
	}
	check(req("put?name=a", "123"), "error")
	check(req("on", ""), "true")
	for _, s := range []string{"..", ".", "../a", "a/b", "a\\b", "a\n", "\u202Etxt", ""} {
		if validName76(s) {
			t.Fatal(s)
		}
	}
	check(req("put?name=..%2Fmonitor", "x"), "error")
	check(req("put?name=a", "x", 44), "error")
	check(req("put?name=a", "x", maxFile76+1), "error")
	check(req("list", ""), "\"used\":0")
	var got struct{ File entry76 }
	if json.Unmarshal([]byte(req("put?name=one", "abc")), &got) != nil || got.File.Size != 3 {
		t.Fatal(got)
	}
	id := got.File.ID
	check(req("put?name=two", "abc"), "duplicate")
	check(req("put?name=one", "another"), "file")
	check(req("put?name=image&photo=1", "abc"), "file")
	check(req("list", ""), "\"used\":13")
	check(req("off", ""), "false")
	check(req("get?id="+id, ""), "error")
	check(req("on", ""), "true")
	check(req("remove", fmt.Sprintf(`{"id":%q}`, id)), "error")
	if req("get?id="+id, "") != "abc" {
		t.Fatal("overwritten")
	}
	check(req("remove", fmt.Sprintf(`{"id":%q,"confirm":"yes"}`, id)), "removed")
	check(req("get?id="+id, ""), "error")
	check(req("list", ""), "\"used\":10")
}
