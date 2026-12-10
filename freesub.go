package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// freesub-v2 家宽专区：免费节点池里按真实出口 IP 筛出的家宽节点（量少）。
// 面板列表里单独一区展示，可逐个复制节点链接导入 Clash/v2rayN/sing-box。
// 与 VPN Gate 的 .ovpn 列表分开，避免小白分不清哪个能打包。

type freeSubNode struct {
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Server   string `json:"server"`
	Link     string `json:"link"`
	Suspect  bool   `json:"suspect"` // 疑似家宽（弱判定）
}

var freeSubSources = []struct {
	url     string
	suspect bool
}{
	{"https://cdn.jsdelivr.net/gh/cheshi888/freesub-v2@main/output/residential.txt", false},
	{"https://cdn.jsdelivr.net/gh/cheshi888/freesub-v2@main/output/residential-suspected.txt", true},
}

var (
	freeSubMu       sync.Mutex
	freeSubCache    []freeSubNode
	freeSubCachedAt time.Time
)

// parseFreeSub 解码 base64 订阅（也兼容明文一行一链接），解析节点名/协议/服务器。
func parseFreeSub(body string, suspect bool) []freeSubNode {
	text := strings.TrimSpace(body)
	if decoded, err := base64.StdEncoding.DecodeString(text); err == nil {
		text = string(decoded)
	} else if decoded, err := base64.RawStdEncoding.DecodeString(text); err == nil {
		text = string(decoded)
	}
	var out []freeSubNode
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		idx := strings.Index(line, "://")
		if idx <= 0 {
			continue
		}
		proto := line[:idx]
		name := proto + " 节点"
		server := ""
		if u, err := url.Parse(line); err == nil {
			if u.Fragment != "" {
				name = u.Fragment
			}
			server = u.Host
		}
		if proto == "vmess" {
			// vmess:// 后面是 base64 JSON，名字在 ps、服务器在 add:port
			raw := strings.TrimPrefix(line, "vmess://")
			for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
				if decoded, err := enc.DecodeString(raw); err == nil {
					var v struct {
						Ps   string `json:"ps"`
						Add  string `json:"add"`
						Port interface{} `json:"port"`
					}
					if json.Unmarshal(decoded, &v) == nil {
						if v.Ps != "" {
							name = v.Ps
						}
						if v.Add != "" {
							server = fmt.Sprintf("%s:%v", v.Add, v.Port)
						}
					}
					break
				}
			}
		}
		out = append(out, freeSubNode{Name: name, Protocol: proto, Server: server, Link: line, Suspect: suspect})
	}
	return out
}

func fetchFreeSub() ([]freeSubNode, error) {
	freeSubMu.Lock()
	defer freeSubMu.Unlock()
	if freeSubCache != nil && time.Since(freeSubCachedAt) < time.Hour {
		return freeSubCache, nil
	}
	client := &http.Client{Timeout: 10 * time.Second}
	var all []freeSubNode
	var lastErr error
	for _, src := range freeSubSources {
		resp, err := client.Get(src.url)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("%s HTTP %d", src.url, resp.StatusCode)
			continue
		}
		all = append(all, parseFreeSub(string(body), src.suspect)...)
	}
	if len(all) == 0 {
		if freeSubCache != nil {
			return freeSubCache, nil // 上游挂了先发旧缓存
		}
		if lastErr != nil {
			return nil, lastErr
		}
		return nil, fmt.Errorf("freesub-v2 家宽订阅为空")
	}
	freeSubCache = all
	freeSubCachedAt = time.Now()
	return all, nil
}

func freeSubHandler(w http.ResponseWriter, r *http.Request) {
	nodes, err := fetchFreeSub()
	if err != nil {
		writeJSON(w, map[string]interface{}{"error": err.Error(), "nodes": []freeSubNode{}})
		return
	}
	writeJSON(w, map[string]interface{}{"nodes": nodes, "total": len(nodes)})
}

