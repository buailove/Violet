package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type vault struct {
	account         string
	mu              sync.Mutex
	token, password string
}

const service = "cn.violet.pad.autologin"

var security = func(input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/security", args...)
	cmd.Stdin = strings.NewReader(input)
	b, e := cmd.Output()
	return strings.TrimSpace(string(b)), e
}

func (v *vault) read() string {
	s, e := security("", "find-generic-password", "-s", service, "-a", v.account, "-w")
	if e != nil {
		return ""
	}
	b, e := base64.RawStdEncoding.DecodeString(s)
	if e != nil || len(b) < 12 {
		return ""
	}
	return string(b)
}
func (v *vault) restore() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.password = v.read()
	v.token = ""
	if v.password != "" {
		v.token = nonce()
	}
	return v.token
}
func (v *vault) auth(h string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.token != "" && h == "Bearer "+v.token {
		return "Bearer " + v.password
	}
	return h
}
func (v *vault) save(p string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(p) < 12 || len(p) > 512 {
		return false
	}
	input := fmt.Sprintf("add-generic-password -U -a %s -s %s -w %s\n", v.account, service, base64.RawStdEncoding.EncodeToString([]byte(p)))
	_, e := security(input, "-i")
	return e == nil && v.read() == p
}
func (v *vault) forget() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.token = ""
	v.password = ""
	_, e := security("", "delete-generic-password", "-s", service, "-a", v.account)
	if x, ok := e.(*exec.ExitError); ok && x.ExitCode() == 44 {
		return true
	}
	return e == nil
}
