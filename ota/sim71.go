package main

import (
	"fmt"
	"strings"
)

func slotSummary71(states, operators, types string) string {
	get := func(s string, i int) string {
		a := strings.Split(s, ",")
		if i >= len(a) {
			return ""
		}
		v := strings.TrimSpace(a[i])
		if len(v) > 72 || v == "null" || strings.EqualFold(v, "unknown") {
			return ""
		}
		return v
	}
	var labels []string
	for i := 0; i < 2; i++ {
		state := get(states, i)
		if state == "" {
			continue
		}
		title := map[string]string{"ABSENT": "未插卡", "PIN_REQUIRED": "等待 PIN", "PUK_REQUIRED": "等待 PUK", "NOT_READY": "未就绪", "CARD_IO_ERROR": "读卡异常", "NETWORK_LOCKED": "网络锁定", "CARD_RESTRICTED": "受限", "PERM_DISABLED": "已停用"}[state]
		if state == "READY" || state == "LOADED" {
			title = "已识别"
			for _, v := range []string{get(operators, i), get(types, i)} {
				if v != "" {
					title += " · " + v
				}
			}
		}
		if title == "" {
			title = "状态未确认"
		}
		labels = append(labels, fmt.Sprintf("SIM %d · %s", i+1, title))
	}
	if len(labels) == 0 {
		return "未能读取卡槽状态，请在红米系统设置中核对 SIM"
	}
	return strings.Join(labels, " / ")
}
func normalize71(r apResult) (apResult, string) {
	if len(r.Cards) == 0 || r.Error != "" {
		return apResult{}, "只读卡槽信息 · 无活动订阅或订阅服务不可用，切卡已锁定"
	}
	for _, c := range r.Cards {
		if c.ID < 0 || c.Slot < 1 || c.Slot > 2 {
			return apResult{}, "订阅信息不完整 · 只读，切卡已锁定"
		}
	}
	if len(r.Cards) == 1 {
		return r, "读取到 1 张活动 SIM · 双卡策略不可用"
	}
	if _, _, ok := pair70(r.Cards); !ok {
		return apResult{}, "默认上网卡或订阅信息不明确 · 只读，切卡已锁定"
	}
	return r, "已读取双卡订阅信息"
}
