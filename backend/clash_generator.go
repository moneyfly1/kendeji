package main

import (
	"fmt"
	"strings"
	"time"
)

// generateClashYAML 生成 Clash/Mihomo 配置（含信息节点）
func generateClashYAML(servers []Server, info infoNodeData) string {
	var b strings.Builder

	b.WriteString("# " + info.SiteName + " Clash 配置\n")
	b.WriteString("# 到期时间: " + info.ExpiredAt + "\n\n")
	b.WriteString("mixed-port: 7890\n")
	b.WriteString("allow-lan: false\n")
	b.WriteString("mode: rule\n")
	b.WriteString("log-level: info\n")
	b.WriteString("external-controller: 127.0.0.1:9090\n\n")

	b.WriteString("dns:\n")
	b.WriteString("  enable: true\n")
	b.WriteString("  enhanced-mode: fake-ip\n")
	b.WriteString("  fake-ip-range: 198.18.0.1/16\n")
	b.WriteString("  nameserver:\n")
	b.WriteString("    - https://dns.alidns.com/dns-query\n")
	b.WriteString("    - https://doh.pub/dns-query\n\n")

	// 代理节点
	b.WriteString("proxies:\n")

	// 4个信息节点 — http 类型指向 127.0.0.1:0，不可用但显示名称
	infoNames := info.names()
	for _, name := range infoNames {
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", name))
		b.WriteString("    type: http\n")
		b.WriteString("    server: 127.0.0.1\n")
		b.WriteString("    port: 0\n")
	}

	var proxyNames []string
	var normalNames []string
	var dedicatedNames []string

	for _, s := range servers {
		name := s.Name
		proxyNames = append(proxyNames, name)
		if s.LineType == "dedicated" {
			dedicatedNames = append(dedicatedNames, name)
		} else {
			normalNames = append(normalNames, name)
		}
		b.WriteString(serverToClashProxy(s))
	}

	// 代理组
	b.WriteString("\nproxy-groups:\n")

	// 📋 信息展示组
	b.WriteString("  - name: \"📋 订阅信息\"\n")
	b.WriteString("    type: select\n")
	b.WriteString("    proxies:\n")
	for _, name := range infoNames {
		b.WriteString(fmt.Sprintf("      - \"%s\"\n", name))
	}

	// 🚀 节点选择
	b.WriteString("  - name: \"🚀 节点选择\"\n")
	b.WriteString("    type: select\n")
	b.WriteString("    proxies:\n")
	b.WriteString("      - \"❤️ 自动选择\"\n")
	if len(dedicatedNames) > 0 {
		b.WriteString("      - \"👑 专线节点\"\n")
	}
	b.WriteString("      - DIRECT\n")
	for _, n := range proxyNames {
		b.WriteString(fmt.Sprintf("      - \"%s\"\n", n))
	}

	// ❤️ 自动选择
	b.WriteString("  - name: \"❤️ 自动选择\"\n")
	b.WriteString("    type: url-test\n")
	b.WriteString("    url: http://www.gstatic.com/generate_204\n")
	b.WriteString("    interval: 300\n")
	b.WriteString("    proxies:\n")
	allNames := proxyNames
	if len(allNames) == 0 {
		allNames = []string{"DIRECT"}
	}
	for _, n := range allNames {
		b.WriteString(fmt.Sprintf("      - \"%s\"\n", n))
	}

	// 👑 专线节点组
	if len(dedicatedNames) > 0 {
		b.WriteString("  - name: \"👑 专线节点\"\n")
		b.WriteString("    type: select\n")
		b.WriteString("    proxies:\n")
		for _, n := range dedicatedNames {
			b.WriteString(fmt.Sprintf("      - \"%s\"\n", n))
		}
	}

	// 规则
	b.WriteString("\nrules:\n")
	for _, domain := range proxyDomains() {
		b.WriteString(fmt.Sprintf("  - DOMAIN-SUFFIX,%s,\"🚀 节点选择\"\n", domain))
	}
	b.WriteString("  - GEOIP,LAN,DIRECT\n")
	b.WriteString("  - GEOIP,CN,DIRECT\n")
	b.WriteString("  - MATCH,\"🚀 节点选择\"\n")

	return b.String()
}

// serverToClashProxy 将服务器转为 Clash proxy 配置
func serverToClashProxy(s Server) string {
	var b strings.Builder
	protocol := strings.ToLower(s.Protocol)
	extra := parseExtraParams(s.ObfsParam)

	switch protocol {
	case "vmess":
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: vmess\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		b.WriteString(fmt.Sprintf("    uuid: %s\n", s.Method))
		b.WriteString("    alterId: 0\n")
		b.WriteString(fmt.Sprintf("    cipher: %s\n", getOrDefault(extra, "cipher", "auto")))
		net := getOrDefault(extra, "net", "tcp")
		b.WriteString(fmt.Sprintf("    network: %s\n", net))
		if tls := getOrDefault(extra, "tls", ""); tls != "" {
			b.WriteString("    tls: true\n")
			if sni := getOrDefault(extra, "sni", ""); sni != "" {
				b.WriteString(fmt.Sprintf("    servername: %s\n", sni))
			}
		}
		if net == "ws" {
			b.WriteString("    ws-opts:\n")
			if path := getOrDefault(extra, "path", ""); path != "" {
				b.WriteString(fmt.Sprintf("      path: %s\n", path))
			}
			if host := getOrDefault(extra, "host", ""); host != "" {
				b.WriteString("      headers:\n")
				b.WriteString(fmt.Sprintf("        Host: %s\n", host))
			}
		}

	case "vless":
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: vless\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		b.WriteString(fmt.Sprintf("    uuid: %s\n", s.Method))
		flow := getOrDefault(extra, "flow", "")
		if flow != "" {
			b.WriteString(fmt.Sprintf("    flow: %s\n", flow))
		}
		net := getOrDefault(extra, "type", "tcp")
		b.WriteString(fmt.Sprintf("    network: %s\n", net))
		security := getOrDefault(extra, "security", "reality")
		if security == "reality" {
			b.WriteString("    tls: true\n")
			b.WriteString("    reality-opts:\n")
			if pbk := getOrDefault(extra, "pbk", ""); pbk != "" {
				b.WriteString(fmt.Sprintf("      public-key: %s\n", pbk))
			}
			if sid := getOrDefault(extra, "sid", ""); sid != "" {
				b.WriteString(fmt.Sprintf("      short-id: %s\n", sid))
			}
			if sni := getOrDefault(extra, "sni", ""); sni != "" {
				b.WriteString(fmt.Sprintf("    servername: %s\n", sni))
			}
		} else if security == "tls" {
			b.WriteString("    tls: true\n")
			if sni := getOrDefault(extra, "sni", ""); sni != "" {
				b.WriteString(fmt.Sprintf("    servername: %s\n", sni))
			}
		}

	case "trojan":
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: trojan\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		b.WriteString(fmt.Sprintf("    password: %s\n", s.Method))
		sni := getOrDefault(extra, "sni", s.Host)
		b.WriteString(fmt.Sprintf("    sni: %s\n", sni))
		skipVerify := getOrDefault(extra, "skip-cert-verify", "false")
		b.WriteString(fmt.Sprintf("    skip-cert-verify: %s\n", skipVerify))

	case "ss", "shadowsocks":
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: ss\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		cipher := s.Method
		if cipher == "" {
			cipher = "aes-256-gcm"
		}
		b.WriteString(fmt.Sprintf("    cipher: %s\n", cipher))
		password := s.Obfs
		if password == "" {
			password = "default"
		}
		b.WriteString(fmt.Sprintf("    password: \"%s\"\n", password))

	case "ssr", "shadowsocksr":
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: ssr\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		b.WriteString(fmt.Sprintf("    cipher: %s\n", s.Method))
		b.WriteString(fmt.Sprintf("    password: \"%s\"\n", s.Obfs))
		b.WriteString(fmt.Sprintf("    protocol: %s\n", getOrDefault(extra, "protocol", "origin")))
		b.WriteString(fmt.Sprintf("    obfs: %s\n", getOrDefault(extra, "obfs", "plain")))

	case "hysteria2", "hy2":
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: hysteria2\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		b.WriteString(fmt.Sprintf("    password: %s\n", s.Method))
		if sni := getOrDefault(extra, "sni", ""); sni != "" {
			b.WriteString(fmt.Sprintf("    sni: %s\n", sni))
		}
		skipVerify := getOrDefault(extra, "insecure", "false")
		b.WriteString(fmt.Sprintf("    skip-cert-verify: %s\n", skipVerify))

	case "hysteria", "hy":
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: hysteria\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		if s.Method != "" {
			b.WriteString(fmt.Sprintf("    auth-str: %s\n", s.Method))
		}
		if sni := getOrDefault(extra, "sni", ""); sni != "" {
			b.WriteString(fmt.Sprintf("    sni: %s\n", sni))
		}
		skipVerify := getOrDefault(extra, "insecure", "false")
		b.WriteString(fmt.Sprintf("    skip-cert-verify: %s\n", skipVerify))

	case "tuic":
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: tuic\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		b.WriteString(fmt.Sprintf("    uuid: %s\n", s.Method))
		b.WriteString(fmt.Sprintf("    password: %s\n", s.Obfs))
		b.WriteString("    congestion-controller: bbr\n")
		if sni := getOrDefault(extra, "sni", ""); sni != "" {
			b.WriteString(fmt.Sprintf("    sni: %s\n", sni))
		}
		skipVerify := getOrDefault(extra, "insecure", "false")
		b.WriteString(fmt.Sprintf("    skip-cert-verify: %s\n", skipVerify))

	default:
		b.WriteString(fmt.Sprintf("  - name: \"%s\"\n", s.Name))
		b.WriteString("    type: vless\n")
		b.WriteString(fmt.Sprintf("    server: %s\n", s.Host))
		b.WriteString(fmt.Sprintf("    port: %d\n", s.Port))
		b.WriteString(fmt.Sprintf("    uuid: %s\n", s.Method))
		b.WriteString("    network: tcp\n")
	}

	return b.String()
}

// parseExtraParams 解析 obfs_param JSON 中的额外参数
func parseExtraParams(obfsParam string) map[string]string {
	extra := make(map[string]string)
	if obfsParam != "" {
		var m map[string]string
		if err := jsonUnmarshalString(obfsParam, &m); err == nil {
			return m
		}
	}
	return extra
}

func getOrDefault(m map[string]string, key, defaultVal string) string {
	if v, ok := m[key]; ok && v != "" {
		return v
	}
	return defaultVal
}

// parseTimeToUnix 解析时间字符串为 Unix 时间戳
func parseTimeToUnix(timeStr string) int64 {
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, timeStr); err == nil {
			return t.Unix()
		}
	}
	return time.Now().AddDate(0, 1, 0).Unix()
}
