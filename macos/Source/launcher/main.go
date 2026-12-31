package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

func launch() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	bin := filepath.Join(filepath.Dir(exe), "..", "Helpers", "VioletService")
	cmd := exec.Command(bin, "--open")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err = cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
func main() {
	if err := launch(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if runtime.GOOS == "darwin" {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			exec.CommandContext(ctx, "/usr/bin/osascript", "-e", `display alert "Violet Pad 无法启动" message "请完整解压后使用「备用启动.command」查看错误信息。"`).Run()
		}
		os.Exit(1)
	}
}
