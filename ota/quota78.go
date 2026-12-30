package main

import (
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type quota78 struct {
	Value             string
	At, Last          int64
	State, Hour, Slot int
}

var amt78 = regexp.MustCompile(`^[0-9]{1,7}(\.[0-9]{1,6})? [KMG]B$`)

func parse78(data string, now int64) *quota78 {
	p := strings.Split(data, "|")
	if len(p) != 6 {
		return nil
	}
	var n [6]int64
	for i, s := range p {
		if i != 1 {
			v, e := strconv.ParseInt(s, 10, 64)
			if e != nil {
				return nil
			}
			n[i] = v
		}
	}
	if n[0] < 0 || n[0] > now || n[3] < 1 || n[3] > now || n[2] < 0 || n[2] > 7 || n[4] < -1 || n[4] > 21 || n[5] < 1 || n[5] > 2 {
		return nil
	}
	if (n[0] == 0 && p[1] != "") || (n[0] > 0 && !amt78.MatchString(p[1])) {
		return nil
	}
	if n[2] == 1 && now-n[3] > 600000 {
		n[2] = 5
	}
	return &quota78{p[1], n[0], n[3], int(n[2]), int(n[4]), int(n[5])}
}
func read78() *quota78 {
	f, e := os.OpenFile("/data/user/0/cn.violet.quota/files/quota78", os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return nil
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Size() > 128 {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(f, 129))
	if e != nil || len(b) > 128 {
		return nil
	}
	return parse78(string(b), time.Now().UnixMilli())
}
