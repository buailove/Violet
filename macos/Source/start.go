package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed window.js
var windowScript string

func window(u string, quit <-chan struct{}) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	icon, _ := json.Marshal(filepath.Join(filepath.Dir(exe), "..", "Resources", "Violet.icns"))
	url, _ := json.Marshal(u)
	code := "var VIOLET_ICON=" + string(icon) + ", VIOLET_URL=" + string(url) + ";\n" + windowScript
	cmd := exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-")
	cmd.Stdin = strings.NewReader(code)
	cmd.Stderr = os.Stderr
	if err = cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case e := <-done:
		return e
	case <-quit:
		time.Sleep(350 * time.Millisecond)
		cmd.Process.Kill()
		<-done
		return nil
	}
}
func warn(err error) {
	fmt.Fprintln(os.Stderr, err)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	exec.CommandContext(ctx, "/usr/bin/osascript", "-e", `display alert "Violet Pad 独立窗口未能启动" message "请使用随包的窗口诊断.command 查看错误，原 6.5.1 仍可使用。"`).Run()
}
