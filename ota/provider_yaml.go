package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type subEdit struct {
	intervalLocked            bool
	host, link                string
	seconds                   int
	name                      string
	address, interval, insert *yaml.Node
	flow                      bool
}

func mapping(n *yaml.Node) map[string]*yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	m := map[string]*yaml.Node{}
	for i := 0; i < len(n.Content); i += 2 {
		k := n.Content[i]
		if k.Kind != yaml.ScalarNode || m[k.Value] != nil {
			return nil
		}
		m[k.Value] = n.Content[i+1]
	}
	return m
}
func readProviders(raw []byte) map[string]*yaml.Node {
	var doc, extra yaml.Node
	d := yaml.NewDecoder(bytes.NewReader(raw))
	if d.Decode(&doc) != nil || len(doc.Content) != 1 || d.Decode(&extra) != io.EOF {
		return nil
	}
	return mapping(mapping(doc.Content[0])["proxy-providers"])
}
func subBlock(lines []string, name string) (subEdit, bool) {
	x, reason := providerEdit(readProviders([]byte(strings.Join(lines, "\n")))[name], name)
	return x, reason == ""
}
func providerEdit(n *yaml.Node, name string) (subEdit, string) {
	x := subEdit{name: name}
	if n == nil {
		return x, "未在配置文件中找到同名订阅"
	}
	if n.Anchor != "" || n.Kind != yaml.MappingNode {
		return x, "该订阅由其他配置共享，不能单独改写"
	}
	m := mapping(n)
	if m == nil {
		return x, "配置键重复，无法确定要修改的地址"
	}
	base := map[string]*yaml.Node{}
	if merge := m["<<"]; merge != nil {
		if merge.Kind != yaml.AliasNode {
			return x, "不支持多重配置合并"
		}
		base = mapping(merge.Alias)
		if base == nil || base["<<"] != nil {
			return x, "不支持多层模板"
		}
	}
	get := func(k string) *yaml.Node {
		if m[k] != nil {
			return m[k]
		}
		return base[k]
	}
	if t := get("type"); t == nil || !strings.EqualFold(t.Value, "http") {
		return x, "未识别 HTTP 类型"
	}
	if h := get("header"); h != nil {
		headers := mapping(h)
		if headers == nil {
			return x, "请求头由其他配置管理"
		}
		for key := range headers {
			if !strings.EqualFold(key, "user-agent") {
				return x, "含自定义请求头，请在原配置中修改"
			}
		}
	}
	x.address = m["url"]
	x.interval = m["interval"]
	x.flow = n.Style&yaml.FlowStyle != 0
	a := x.address
	if a == nil || a.Kind != yaml.ScalarNode || a.Anchor != "" || a.Style&^(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0 {
		return x, "地址来自共享模板或多行内容"
	}
	u, e := url.Parse(a.Value)
	if e != nil || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || len(a.Value) > 4096 || strings.ContainsAny(a.Value, " \t\r\n") {
		return x, "地址格式无法直接编辑"
	}
	if i := get("interval"); i != nil {
		// A shared or unsupported interval must never prevent access to a direct URL.
		value := i
		if i.Kind == yaml.AliasNode && i.Alias != nil {
			value = i.Alias
		}
		sec, err := strconv.Atoi(value.Value)
		if err == nil && value.Kind == yaml.ScalarNode && sec >= 0 && sec <= 2147483647 {
			x.seconds = sec
		} else {
			x.intervalLocked = true
		}
		if i.Anchor != "" || i.Kind != yaml.ScalarNode || i.Style&^(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0 {
			x.intervalLocked = true
		}
	}
	x.host = u.Hostname()
	x.link = a.Value
	x.insert = n.Content[0]
	return x, ""
}

// Replace only the two selected scalar tokens. The rest of the original YAML,
// including comments, other providers and shared anchors, remains byte-identical.
func (s subEdit) patch(lines []string, link string, sec int) []byte {
	type change struct {
		line, col int
		old, new  string
	}
	edits := []change{}
	token := func(n *yaml.Node, replacement string) bool {
		if n.Line <= 0 || n.Line > len(lines) || n.Column < 1 {
			return false
		}
		r := []rune(lines[n.Line-1])
		if n.Column > len(r) {
			return false
		}
		tail := string(r[n.Column-1:])
		old := n.Value
		switch n.Style {
		case yaml.SingleQuotedStyle:
			old = "'" + strings.ReplaceAll(old, "'", "''") + "'"
		case yaml.DoubleQuotedStyle:
			var v string
			d := json.NewDecoder(strings.NewReader(tail))
			if d.Decode(&v) != nil || v != n.Value {
				return false
			}
			old = tail[:d.InputOffset()]
		case 0:
		default:
			return false
		}
		if !strings.HasPrefix(tail, old) {
			return false
		}
		edits = append(edits, change{n.Line - 1, n.Column - 1, old, replacement})
		return true
	}
	if link != "" {
		b, _ := json.Marshal(link)
		if !token(s.address, string(b)) {
			return nil
		}
	} else {
		link = s.link
	}
	if sec == 0 || sec == s.seconds {
		// Preserve omitted intervals, aliases and anchors byte for byte.
		sec = s.seconds
	} else if s.intervalLocked {
		return nil
	} else if s.interval != nil {
		if !token(s.interval, strconv.Itoa(sec)) {
			return nil
		}
	} else {
		k := s.insert
		sep := "\n" + strings.Repeat(" ", k.Column-1)
		if s.flow {
			sep = ", "
		}
		edits = append(edits, change{k.Line - 1, k.Column - 1, "", "interval: " + strconv.Itoa(sec) + sep})
	}
	sort.Slice(edits, func(i, j int) bool {
		return edits[i].line > edits[j].line || edits[i].line == edits[j].line && edits[i].col > edits[j].col
	})
	out := append([]string(nil), lines...)
	for _, e := range edits {
		r := []rune(out[e.line])
		end := e.col + len([]rune(e.old))
		if e.col < 0 || end > len(r) {
			return nil
		}
		out[e.line] = string(r[:e.col]) + e.new + string(r[end:])
	}
	raw := []byte(strings.Join(out, "\n"))
	check, why := providerEdit(readProviders(raw)[s.name], s.name)
	if why != "" || check.link != link || check.seconds != sec {
		return nil
	}
	return raw
}
