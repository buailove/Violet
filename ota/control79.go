package main

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"strconv"
	"sync"
	"time"
)

type task79 struct {
	sync.Mutex
	token, owner, op, note string
	until, next            time.Time
	pending, busy          bool
	seq                    uint64
}

var maintenance79 task79

func (t *task79) handle(action, peer, token string, now time.Time, dispatch func(string, uint64)) map[string]string {
	t.Lock()
	defer t.Unlock()
	reply := func(s string) map[string]string { return map[string]string{"message": s} }
	fail := func(s string) map[string]string { return map[string]string{"error": s} }
	if action == "check79" {
		if t.pending {
			return map[string]string{"message": "等待重启，可立即取消", "pending": "yes"}
		}
		if t.busy {
			return reply("正在执行，请稍后查询")
		}
		if t.note == "" {
			return reply("本次服务启动后暂无操作")
		}
		return reply(t.note)
	}
	if action == "cancel79" {
		if !t.pending {
			return fail("当前没有可取消的重启，请查询状态")
		}
		t.pending = false
		t.note = "重启已取消"
		return reply(t.note)
	}
	if t.busy || t.pending {
		return fail("正在维护，请稍后再试")
	}
	if now.Before(t.next) {
		return fail("操作冷却中，请稍后再试")
	}
	if action == "prepareAP79" || action == "prepareReboot79" {
		b := make([]byte, 16)
		if _, e := rand.Read(b); e != nil {
			return fail("无法准备操作")
		}
		t.op = "recover79"
		if action == "prepareReboot79" {
			t.op = "reboot79"
		}
		t.owner = peer
		t.token = hex.EncodeToString(b)
		t.until = now.Add(45 * time.Second)
		return map[string]string{"ticket": t.token}
	}
	if action != "wake79" {
		if token == "" || token != t.token || t.op != action || peer != t.owner || !now.Before(t.until) {
			return fail("确认已失效，请重新操作")
		}
	}
	t.token = ""
	t.next = now.Add(3 * time.Second)
	if action == "reboot79" {
		t.pending = true
		t.note = "10 秒后尝试重启，可在执行前取消"
	} else {
		t.busy = true
		t.note = "已提交，稍后查询执行结果"
	}
	t.seq++
	dispatch(action, t.seq)
	return reply(t.note)
}
func (t *task79) run(action string, seq uint64) {
	if action == "reboot79" {
		time.Sleep(10 * time.Second)
		t.Lock()
		if t.seq != seq || !t.pending {
			t.Unlock()
			return
		}
		t.pending = false
		t.busy = true
		t.Unlock()
	}
	result := execute79(action)
	t.Lock()
	t.busy = false
	t.note = time.Now().In(time.FixedZone("CN", 28800)).Format("15:04:05") + " · " + result
	if action != "wake79" {
		t.next = time.Now().Add(30 * time.Second)
	}
	t.Unlock()
}
func control79(action, addr, token string) map[string]string {
	ip, _, e := net.SplitHostPort(addr)
	if e != nil {
		return map[string]string{"error": "来源地址无效"}
	}
	return maintenance79.handle(action, ip, token, time.Now(), func(op string, n uint64) { go maintenance79.run(op, n) })
}
func execute79(action string) string {
	if action == "wake79" {
		if runFor(5, "/system/bin/input", "keyevent", "KEYCODE_WAKEUP") {
			return "已发送唤醒键，不会解锁或重新授权录屏"
		}
		return "系统未能执行唤醒"
	}
	if action != "recover79" && action != "reboot79" {
		return "未知操作"
	}
	if !updateLock.TryLock() {
		return "更新中，未执行"
	}
	defer updateLock.Unlock()
	if installing || !trial.TryLock() {
		return "升级或热点操作中，未执行"
	}
	defer trial.Unlock()
	if trial.phase != "" || !disk76.TryLock() {
		return "热点试用或文件传输中，未执行"
	}
	defer disk76.Unlock()
	if disk76.partial != nil {
		return "有未完成的分片上传，未执行"
	}
	if action == "reboot79" {
		if runFor(6, "/system/bin/svc", "power", "reboot") {
			return "已提交系统重启"
		}
		return "未确认系统重启，请检查在线状态"
	}
	now := time.Now().In(time.FixedZone("CN", 28800))
	temp, e := strconv.Atoi(read("/sys/class/power_supply/battery/temp"))
	if e != nil || temp < 0 || temp >= 400 {
		return "温度异常或不可读，已跳过"
	}
	if quiet78(summary72(), now.Hour()*60+now.Minute()) {
		return "定时暂停中，已跳过"
	}
	if cmd("settings", "get", "global", "airplane_mode_on") != "0" {
		return "请检查飞行模式"
	}
	call := func(a string) apResult { return bridgeAP(map[string]any{"action": a}) }
	r := call("read")
	if r.Error != "" || r.Security < 1 || r.Security > 3 || r.SSID == "" {
		return "未确认加密热点配置，已跳过"
	}
	if r.Running {
		call("sleep72")
	}
	for i := 0; i < 2; i++ {
		if call("wake72").Running {
			if v := call("read"); v.Error == "" && v.Running && v.SSID == r.SSID && v.Security == r.Security {
				return "热点已开启，名称及加密方式与操作前一致"
			}
			return "热点已启动，请核对名称和加密方式"
		}
		time.Sleep(2 * time.Second)
	}
	return "热点未确认开启，请在红米上检查"
}
