package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var chooseFiles = func(ctx context.Context, download, photo bool) ([]string, error) {
	script := `ObjC.import("Cocoa");var app=$.NSApplication.sharedApplication;app.setActivationPolicy(1);app.activateIgnoringOtherApps(true);var panel=$.NSOpenPanel.openPanel;`
	if download {
		script += `panel.canChooseDirectories=true;panel.canChooseFiles=false;panel.canCreateDirectories=true;panel.prompt="保存到此处";panel.message="选择下载文件夹";`
	} else {
		script += `panel.canChooseDirectories=false;panel.canChooseFiles=true;panel.allowsMultipleSelection=true;panel.prompt="上传到红米";`
		if photo {
			script += `panel.allowedFileTypes=$(["public.image"]);`
		}
	}
	script += `var result=[];if(panel.runModal==1){var urls=panel.URLs;for(var i=0;i<urls.count;i++){result.push(ObjC.unwrap(urls.objectAtIndex(i).path))}}JSON.stringify(result)`
	b, e := exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", script).Output()
	var files []string
	if e != nil || json.Unmarshal(b, &files) != nil {
		return nil, errors.New("无法打开系统选择器，请检查自动化权限或重新选择")
	}
	return files, nil
}

func transfer(r *http.Request, t *target) (string, error) {
	var q struct {
		Get, Photo bool
		Name, ID   string
		Size       int64
	}
	if json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&q) != nil {
		return "", errors.New("参数无效")
	}
	if q.Get && (q.ID == "" || q.Name == "" || q.Name != filepath.Base(q.Name) || strings.HasPrefix(q.Name, ".") || strings.ContainsAny(q.Name, "\\:\x00\n\r") || q.Size < 0) {
		return "", errors.New("文件名或大小无效")
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Hour)
	defer cancel()
	auth := t.vault.auth(r.Header.Get("Authorization"))
	call := func(path string, body io.Reader, n int64) (*http.Response, error) {
		req, e := http.NewRequestWithContext(ctx, "POST", t.base+"/drive/"+path, body)
		if e != nil {
			return nil, e
		}
		req.ContentLength = n
		req.Header.Set("Authorization", auth)
		req.Header.Set("Origin", t.base)
		resp, e := t.c.Do(req)
		if e != nil {
			return nil, errors.New("传输中断，请检查红米热点")
		}
		if resp.StatusCode != 200 {
			resp.Body.Close()
			return nil, fmt.Errorf("红米拒绝传输（%d），请检查热点及共享开关", resp.StatusCode)
		}
		return resp, nil
	}
	files, e := chooseFiles(ctx, q.Get, q.Photo)
	if e != nil {
		return "", e
	}
	if len(files) == 0 {
		return "已取消", nil
	}
	if q.Get {
		resp, e := call("get?id="+url.QueryEscape(q.ID), nil, 0)
		if e != nil {
			return "", e
		}
		defer resp.Body.Close()
		if resp.Header.Get("Content-Type") != "application/octet-stream" || resp.ContentLength != q.Size {
			return "", errors.New("文件已变化或无法读取，请刷新列表")
		}
		dst := filepath.Join(files[0], q.Name)
		f, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return "", errors.New("目标已存在或无写入权限，请换一个文件夹")
		}
		n, e := io.Copy(f, resp.Body)
		ce := f.Close()
		if e != nil || ce != nil || n != q.Size {
			os.Remove(dst)
			return "", errors.New("下载未完成，已清理不完整文件")
		}
		return "已保存到 " + dst, nil
	}
	if len(files) > 50 {
		return "", errors.New("每次最多选择 50 个文件")
	}
	count := 0
	for _, path := range files {
		f, e := os.Open(path)
		if e != nil {
			return "", errors.New("无法读取所选文件，请检查文件权限")
		}
		st, e := f.Stat()
		if e != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			f.Close()
			return "", errors.New("请选择非空普通文件")
		}
		const block int64 = 4194304
		total := st.Size()
		token := nonce()[:32]
		photo := "0"
		if q.Photo {
			photo = "1"
		}
		suffix := "?photo=" + photo + "&name=" + url.QueryEscape(filepath.Base(path))
		for off := int64(0); off < total; off += block {
			n := min(block, total-off)
			op := "put" + suffix
			if total > block {
				op = fmt.Sprintf("chunk%s&total=%d&key=%s&offset=%d", suffix, total, token, off)
			}
			resp, e := call(op, io.NewSectionReader(f, off, n), n)
			if e != nil {
				f.Close()
				return "", e
			}
			var a struct {
				Error     string
				Next      int64
				File      *json.RawMessage
				Duplicate bool
			}
			e = json.NewDecoder(io.LimitReader(resp.Body, 1048576)).Decode(&a)
			resp.Body.Close()
			if a.Error != "" {
				f.Close()
				return "", errors.New(a.Error)
			}
			if e != nil || total > block && a.Next != off+n || off+n == total && a.File == nil {
				f.Close()
				return "", errors.New("红米未确认上传，请刷新列表")
			}
			if a.Duplicate {
				count++
			}
		}
		f.Close()
	}
	return fmt.Sprintf("已上传 %d 个，跳过重复 %d 个", len(files)-count, count), nil
}
