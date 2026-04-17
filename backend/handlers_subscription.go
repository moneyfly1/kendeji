package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// ========== 订阅链接处理（多格式重写） ==========

// 4个信息节点内容
type infoNodeData struct {
	SiteName    string
	SiteURL     string
	ExpiredAt   string
	DeviceLimit int
	Contact     string
}

func buildInfoNodeData(expiredAt string, deviceLimit int) infoNodeData {
	siteName := getConfigValue("site_name")
	if siteName == "" {
		siteName = "肯の机"
	}
	siteURL := getConfigValue("site_url")
	if siteURL == "" {
		siteURL = "https://kendeji.io"
	}
	contact := getConfigValue("site_contact")
	if contact == "" {
		contact = "Telegram: @kendeji_support"
	}
	return infoNodeData{
		SiteName:    siteName,
		SiteURL:     siteURL,
		ExpiredAt:   expiredAt,
		DeviceLimit: deviceLimit,
		Contact:     contact,
	}
}

// 生成4个信息节点名称
func (info infoNodeData) names() []string {
	deviceStr := "不限"
	if info.DeviceLimit > 0 {
		deviceStr = fmt.Sprintf("%d台", info.DeviceLimit)
	}
	return []string{
		fmt.Sprintf("🌐 官网: %s", info.SiteURL),
		fmt.Sprintf("⏰ 到期: %s", info.ExpiredAt),
		fmt.Sprintf("📱 设备: %s", deviceStr),
		fmt.Sprintf("💬 售后: %s", info.Contact),
	}
}

// handleSubscription 处理 /sub/:token 请求
func handleSubscription(c *gin.Context) {
	token := c.Param("token")

	// 1. 验证 token 获取用户
	var userID int
	err := db.QueryRow(`SELECT id FROM users WHERE subscribe_token=?`, token).Scan(&userID)
	if err != nil {
		c.String(404, "Invalid subscription token")
		return
	}

	// 2. 检查有效订阅
	var planID, deviceLimit int
	var expiredAt string
	err = db.QueryRow(`SELECT plan_id, device_limit, expired_at FROM user_plans 
		WHERE user_id=? AND status='active' AND expired_at>? 
		ORDER BY id DESC LIMIT 1`, userID, nowStr()).Scan(&planID, &deviceLimit, &expiredAt)
	if err != nil {
		c.String(403, "No active subscription")
		return
	}

	// 3. 设备识别与限制检查
	ua := c.GetHeader("User-Agent")
	clientIP := c.ClientIP()
	deviceInfo := parseDeviceUA(ua)

	if deviceLimit > 0 {
		allowed, err := checkAndRegisterDevice(userID, planID, deviceLimit, deviceInfo, clientIP)
		if err != nil {
			c.String(500, "Device check error")
			return
		}
		if !allowed {
			c.String(403, fmt.Sprintf("Device limit exceeded (%d devices max)", deviceLimit))
			return
		}
	}

	// 4. 获取所有在线节点
	rows, err := db.Query(`SELECT id, name, host, port, method, protocol,
		COALESCE(obfs,''), COALESCE(obfs_param,''),
		COALESCE("group",''), COALESCE(country,''), COALESCE(tags,''),
		COALESCE(line_type,'normal')
		FROM servers WHERE status='online' ORDER BY sort ASC, id ASC`)
	if err != nil {
		c.String(500, "Server error")
		return
	}
	defer rows.Close()

	var servers []Server
	for rows.Next() {
		var s Server
		rows.Scan(&s.ID, &s.Name, &s.Host, &s.Port, &s.Method, &s.Protocol,
			&s.Obfs, &s.ObfsParam, &s.Group, &s.Country, &s.Tags, &s.LineType)
		servers = append(servers, s)
	}

	if len(servers) == 0 {
		c.String(200, "# No servers available")
		return
	}

	// 5. 构建信息节点数据
	info := buildInfoNodeData(expiredAt, deviceLimit)
	subUserinfo := buildSubUserinfo(expiredAt, deviceLimit)

	// 6. 支持 ?type= 参数强制指定格式，否则按 UA 自动判断
	clientType := c.Query("type")
	if clientType == "" {
		clientType = detectClientType(ua)
	}

	c.Header("Subscription-Userinfo", subUserinfo)
	c.Header("Profile-Update-Interval", "12")

	switch clientType {
	case "clash":
		content := generateClashYAML(servers, info)
		c.Header("Content-Type", "text/yaml; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=kendeji_clash.yaml")
		c.String(200, content)
	case "surge":
		content := generateSurgeSub(servers, info)
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=kendeji_surge.conf")
		c.String(200, content)
	case "quanx":
		content := generateQuantumultXSub(servers, info)
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=kendeji_quanx.conf")
		c.String(200, content)
	case "singbox":
		content := generateSingBoxSub(servers, info)
		c.Header("Content-Type", "application/json; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=kendeji_singbox.json")
		c.String(200, content)
	default:
		content := generateBase64Sub(servers, info)
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=kendeji_sub.txt")
		c.String(200, content)
	}
}

// detectClientType 根据 UA 判断客户端类型
func detectClientType(ua string) string {
	lower := strings.ToLower(ua)
	// Clash 系列
	for _, kw := range []string{"clash", "stash", "meta", "mihomo", "verge", "clashx"} {
		if strings.Contains(lower, kw) {
			return "clash"
		}
	}
	// Surge
	if strings.Contains(lower, "surge") {
		return "surge"
	}
	// Quantumult X
	for _, kw := range []string{"quantumult", "quanx"} {
		if strings.Contains(lower, kw) {
			return "quanx"
		}
	}
	// sing-box
	for _, kw := range []string{"sing-box", "singbox", "sfi", "sfa"} {
		if strings.Contains(lower, kw) {
			return "singbox"
		}
	}
	return "universal"
}

// buildSubUserinfo 构建订阅信息头
func buildSubUserinfo(expiredAt string, deviceLimit int) string {
	expireTS := parseTimeToUnix(expiredAt)
	return fmt.Sprintf("upload=0; download=0; total=107374182400; expire=%d", expireTS)
}

// ========== Base64 通用格式 ==========

func generateBase64Sub(servers []Server, info infoNodeData) string {
	var lines []string
	// 信息节点（vmess 空节点，不可用但显示名称）
	for _, name := range info.names() {
		infoVmess := map[string]interface{}{
			"v": "2", "ps": name, "add": "127.0.0.1", "port": 0,
			"id": "00000000-0000-0000-0000-000000000000", "aid": 0,
			"net": "tcp", "type": "none", "tls": "",
		}
		jsonBytes, _ := json.Marshal(infoVmess)
		lines = append(lines, "vmess://"+base64.StdEncoding.EncodeToString(jsonBytes))
	}
	// 真实节点
	for _, s := range servers {
		link := serverToLink(s)
		if link != "" {
			lines = append(lines, link)
		}
	}
	content := strings.Join(lines, "\n")
	return base64.StdEncoding.EncodeToString([]byte(content))
}

// ========== Surge 格式 ==========

func generateSurgeSub(servers []Server, info infoNodeData) string {
	var b strings.Builder
	b.WriteString("[General]\n")
	b.WriteString(fmt.Sprintf("# %s 订阅配置\n\n", info.SiteName))

	// 信息节点注释
	for _, name := range info.names() {
		b.WriteString(fmt.Sprintf("# %s\n", name))
	}
	b.WriteString("\n[Proxy]\n")
	b.WriteString("DIRECT = direct\n")

	var proxyNames []string
	for _, s := range servers {
		line := serverToSurgeLine(s)
		if line != "" {
			b.WriteString(line + "\n")
			proxyNames = append(proxyNames, s.Name)
		}
	}

	b.WriteString("\n[Proxy Group]\n")
	allNames := strings.Join(proxyNames, ", ")
	b.WriteString(fmt.Sprintf("🚀 节点选择 = select, ❤️ 自动选择, DIRECT, %s\n", allNames))
	b.WriteString(fmt.Sprintf("❤️ 自动选择 = url-test, %s, url=http://www.gstatic.com/generate_204, interval=300\n", allNames))

	b.WriteString("\n[Rule]\n")
	for _, domain := range proxyDomains() {
		b.WriteString(fmt.Sprintf("DOMAIN-SUFFIX,%s,🚀 节点选择\n", domain))
	}
	b.WriteString("GEOIP,CN,DIRECT\n")
	b.WriteString("FINAL,🚀 节点选择\n")

	return b.String()
}

func serverToSurgeLine(s Server) string {
	extra := parseExtraParams(s.ObfsParam)
	switch strings.ToLower(s.Protocol) {
	case "vmess":
		cipher := getOrDefault(extra, "cipher", "auto")
		line := fmt.Sprintf("%s = vmess, %s, %d, username=%s, encrypt-method=%s", s.Name, s.Host, s.Port, s.Method, cipher)
		if tls := getOrDefault(extra, "tls", ""); tls != "" {
			line += ", tls=true"
			if sni := getOrDefault(extra, "sni", ""); sni != "" {
				line += fmt.Sprintf(", sni=%s", sni)
			}
		}
		net := getOrDefault(extra, "net", "tcp")
		if net == "ws" {
			line += ", ws=true"
			if path := getOrDefault(extra, "path", ""); path != "" {
				line += fmt.Sprintf(", ws-path=%s", path)
			}
		}
		return line
	case "trojan":
		sni := getOrDefault(extra, "sni", s.Host)
		return fmt.Sprintf("%s = trojan, %s, %d, password=%s, sni=%s", s.Name, s.Host, s.Port, s.Method, sni)
	case "ss", "shadowsocks":
		cipher := s.Method
		if cipher == "" {
			cipher = "aes-256-gcm"
		}
		password := s.Obfs
		if password == "" {
			password = "default"
		}
		return fmt.Sprintf("%s = ss, %s, %d, encrypt-method=%s, password=%s", s.Name, s.Host, s.Port, cipher, password)
	case "hysteria2", "hy2":
		return fmt.Sprintf("%s = hysteria2, %s, %d, password=%s", s.Name, s.Host, s.Port, s.Method)
	default:
		return ""
	}
}

// ========== Quantumult X 格式 ==========

func generateQuantumultXSub(servers []Server, info infoNodeData) string {
	var lines []string
	// 信息节点作为注释
	for _, name := range info.names() {
		lines = append(lines, "# "+name)
	}
	lines = append(lines, "")
	for _, s := range servers {
		line := serverToQuanXLine(s)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func serverToQuanXLine(s Server) string {
	extra := parseExtraParams(s.ObfsParam)
	switch strings.ToLower(s.Protocol) {
	case "vmess":
		cipher := getOrDefault(extra, "cipher", "auto")
		line := fmt.Sprintf("vmess=%s:%d, method=%s, password=%s, tag=%s", s.Host, s.Port, cipher, s.Method, s.Name)
		if tls := getOrDefault(extra, "tls", ""); tls != "" {
			line += ", obfs=over-tls"
		}
		net := getOrDefault(extra, "net", "tcp")
		if net == "ws" {
			line += ", obfs=ws"
			if host := getOrDefault(extra, "host", ""); host != "" {
				line += fmt.Sprintf(", obfs-host=%s", host)
			}
			if path := getOrDefault(extra, "path", ""); path != "" {
				line += fmt.Sprintf(", obfs-uri=%s", path)
			}
		}
		return line
	case "trojan":
		sni := getOrDefault(extra, "sni", s.Host)
		return fmt.Sprintf("trojan=%s:%d, password=%s, over-tls=true, tls-host=%s, tag=%s", s.Host, s.Port, s.Method, sni, s.Name)
	case "ss", "shadowsocks":
		cipher := s.Method
		if cipher == "" {
			cipher = "aes-256-gcm"
		}
		password := s.Obfs
		if password == "" {
			password = "default"
		}
		return fmt.Sprintf("shadowsocks=%s:%d, method=%s, password=%s, tag=%s", s.Host, s.Port, cipher, password, s.Name)
	default:
		return ""
	}
}

// ========== sing-box JSON 格式 ==========

func generateSingBoxSub(servers []Server, info infoNodeData) string {
	var outbounds []map[string]interface{}

	// 信息节点 — block 类型
	for _, name := range info.names() {
		outbounds = append(outbounds, map[string]interface{}{
			"type": "block", "tag": name,
		})
	}

	var proxyTags []string
	for _, s := range servers {
		ob := serverToSingBoxOutbound(s)
		if ob != nil {
			outbounds = append(outbounds, ob)
			proxyTags = append(proxyTags, s.Name)
		}
	}

	// selector + urltest
	allTags := append([]string{"auto"}, proxyTags...)
	outbounds = append(outbounds, map[string]interface{}{
		"type": "selector", "tag": "proxy", "outbounds": allTags, "default": "auto",
	})
	outbounds = append(outbounds, map[string]interface{}{
		"type": "urltest", "tag": "auto", "outbounds": proxyTags,
		"url": "http://www.gstatic.com/generate_204", "interval": "3m",
	})
	outbounds = append(outbounds, map[string]interface{}{"type": "direct", "tag": "direct"})
	outbounds = append(outbounds, map[string]interface{}{"type": "block", "tag": "block"})
	outbounds = append(outbounds, map[string]interface{}{"type": "dns", "tag": "dns-out"})

	config := map[string]interface{}{
		"log": map[string]interface{}{"level": "info"},
		"dns": map[string]interface{}{
			"servers": []map[string]interface{}{
				{"tag": "google", "address": "https://dns.google/dns-query", "detour": "proxy"},
				{"tag": "local", "address": "https://dns.alidns.com/dns-query", "detour": "direct"},
			},
		},
		"outbounds": outbounds,
		"route": map[string]interface{}{
			"rules": []map[string]interface{}{
				{"protocol": "dns", "outbound": "dns-out"},
				{"geoip": []string{"cn"}, "outbound": "direct"},
				{"geosite": []string{"cn"}, "outbound": "direct"},
			},
			"final": "proxy",
		},
	}

	jsonBytes, _ := json.MarshalIndent(config, "", "  ")
	return string(jsonBytes)
}

func serverToSingBoxOutbound(s Server) map[string]interface{} {
	extra := parseExtraParams(s.ObfsParam)
	switch strings.ToLower(s.Protocol) {
	case "vmess":
		ob := map[string]interface{}{
			"type": "vmess", "tag": s.Name, "server": s.Host, "server_port": s.Port,
			"uuid": s.Method, "alter_id": 0, "security": getOrDefault(extra, "cipher", "auto"),
		}
		if tls := getOrDefault(extra, "tls", ""); tls != "" {
			ob["tls"] = map[string]interface{}{"enabled": true, "server_name": getOrDefault(extra, "sni", s.Host)}
		}
		net := getOrDefault(extra, "net", "tcp")
		if net == "ws" {
			wsOpts := map[string]interface{}{}
			if path := getOrDefault(extra, "path", ""); path != "" {
				wsOpts["path"] = path
			}
			ob["transport"] = map[string]interface{}{"type": "ws", "path": getOrDefault(extra, "path", "/")}
		}
		return ob
	case "vless":
		ob := map[string]interface{}{
			"type": "vless", "tag": s.Name, "server": s.Host, "server_port": s.Port,
			"uuid": s.Method,
		}
		if flow := getOrDefault(extra, "flow", ""); flow != "" {
			ob["flow"] = flow
		}
		security := getOrDefault(extra, "security", "reality")
		if security == "reality" {
			tlsObj := map[string]interface{}{
				"enabled":     true,
				"server_name": getOrDefault(extra, "sni", ""),
				"reality": map[string]interface{}{
					"enabled":    true,
					"public_key": getOrDefault(extra, "pbk", ""),
					"short_id":   getOrDefault(extra, "sid", ""),
				},
				"utls": map[string]interface{}{"enabled": true, "fingerprint": getOrDefault(extra, "fp", "chrome")},
			}
			ob["tls"] = tlsObj
		} else if security == "tls" {
			ob["tls"] = map[string]interface{}{"enabled": true, "server_name": getOrDefault(extra, "sni", s.Host)}
		}
		return ob
	case "trojan":
		sni := getOrDefault(extra, "sni", s.Host)
		return map[string]interface{}{
			"type": "trojan", "tag": s.Name, "server": s.Host, "server_port": s.Port,
			"password": s.Method,
			"tls":      map[string]interface{}{"enabled": true, "server_name": sni},
		}
	case "ss", "shadowsocks":
		cipher := s.Method
		if cipher == "" {
			cipher = "aes-256-gcm"
		}
		password := s.Obfs
		if password == "" {
			password = "default"
		}
		return map[string]interface{}{
			"type": "shadowsocks", "tag": s.Name, "server": s.Host, "server_port": s.Port,
			"method": cipher, "password": password,
		}
	case "hysteria2", "hy2":
		ob := map[string]interface{}{
			"type": "hysteria2", "tag": s.Name, "server": s.Host, "server_port": s.Port,
			"password": s.Method,
		}
		if sni := getOrDefault(extra, "sni", ""); sni != "" {
			ob["tls"] = map[string]interface{}{"enabled": true, "server_name": sni}
		}
		return ob
	case "hysteria", "hy":
		ob := map[string]interface{}{
			"type": "hysteria", "tag": s.Name, "server": s.Host, "server_port": s.Port,
		}
		if s.Method != "" {
			ob["auth_str"] = s.Method
		}
		return ob
	case "tuic":
		return map[string]interface{}{
			"type": "tuic", "tag": s.Name, "server": s.Host, "server_port": s.Port,
			"uuid": s.Method, "password": s.Obfs, "congestion_control": "bbr",
		}
	default:
		return nil
	}
}

// ========== 协议链接生成（base64格式用） ==========

func serverToLink(s Server) string {
	switch strings.ToLower(s.Protocol) {
	case "vmess":
		return serverToVmessLink(s)
	case "vless":
		return serverToVlessLink(s)
	case "trojan":
		return serverToTrojanLink(s)
	case "ss", "shadowsocks":
		return serverToSSLink(s)
	case "ssr", "shadowsocksr":
		return serverToSSRLink(s)
	case "hysteria2", "hy2":
		return serverToHysteria2Link(s)
	case "hysteria", "hy":
		return serverToHysteriaLink(s)
	case "tuic":
		return serverToTuicLink(s)
	default:
		return serverToVlessLink(s)
	}
}

func serverToVmessLink(s Server) string {
	vmessObj := map[string]interface{}{
		"v": "2", "ps": s.Name, "add": s.Host, "port": s.Port,
		"id": s.Method, "aid": 0, "net": "tcp", "type": "none", "tls": "",
	}
	if s.ObfsParam != "" {
		var extra map[string]interface{}
		if json.Unmarshal([]byte(s.ObfsParam), &extra) == nil {
			for k, v := range extra {
				vmessObj[k] = v
			}
		}
	}
	jsonBytes, _ := json.Marshal(vmessObj)
	return "vmess://" + base64.StdEncoding.EncodeToString(jsonBytes)
}

func serverToVlessLink(s Server) string {
	uuid := s.Method
	if uuid == "" {
		uuid = generateRandomString(32)
	}
	params := url.Values{}
	params.Set("type", "tcp")
	params.Set("security", "reality")
	if s.ObfsParam != "" {
		var extra map[string]string
		if json.Unmarshal([]byte(s.ObfsParam), &extra) == nil {
			for k, v := range extra {
				params.Set(k, v)
			}
		}
	}
	name := url.PathEscape(s.Name)
	return fmt.Sprintf("vless://%s@%s:%d?%s#%s", uuid, s.Host, s.Port, params.Encode(), name)
}

func serverToTrojanLink(s Server) string {
	password := s.Method
	if password == "" {
		password = "default"
	}
	params := url.Values{}
	params.Set("type", "tcp")
	params.Set("security", "tls")
	if s.ObfsParam != "" {
		var extra map[string]string
		if json.Unmarshal([]byte(s.ObfsParam), &extra) == nil {
			for k, v := range extra {
				params.Set(k, v)
			}
		}
	}
	name := url.PathEscape(s.Name)
	return fmt.Sprintf("trojan://%s@%s:%d?%s#%s", password, s.Host, s.Port, params.Encode(), name)
}

func serverToSSLink(s Server) string {
	method := s.Method
	if method == "" {
		method = "aes-256-gcm"
	}
	password := s.Obfs
	if password == "" {
		password = "default"
	}
	userinfo := base64.RawURLEncoding.EncodeToString([]byte(method + ":" + password))
	name := url.PathEscape(s.Name)
	return fmt.Sprintf("ss://%s@%s:%d#%s", userinfo, s.Host, s.Port, name)
}

func serverToSSRLink(s Server) string {
	method := s.Method
	if method == "" {
		method = "aes-256-cfb"
	}
	password := s.Obfs
	if password == "" {
		password = "default"
	}
	protocol := "origin"
	obfs := "plain"
	if s.ObfsParam != "" {
		var extra map[string]string
		if json.Unmarshal([]byte(s.ObfsParam), &extra) == nil {
			if v, ok := extra["protocol"]; ok {
				protocol = v
			}
			if v, ok := extra["obfs"]; ok {
				obfs = v
			}
		}
	}
	raw := fmt.Sprintf("%s:%d:%s:%s:%s:%s",
		s.Host, s.Port, protocol, method, obfs,
		base64.RawURLEncoding.EncodeToString([]byte(password)))
	return "ssr://" + base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func serverToHysteria2Link(s Server) string {
	password := s.Method
	if password == "" {
		password = "default"
	}
	params := url.Values{}
	if s.ObfsParam != "" {
		var extra map[string]string
		if json.Unmarshal([]byte(s.ObfsParam), &extra) == nil {
			for k, v := range extra {
				params.Set(k, v)
			}
		}
	}
	name := url.PathEscape(s.Name)
	paramStr := ""
	if len(params) > 0 {
		paramStr = "?" + params.Encode()
	}
	return fmt.Sprintf("hysteria2://%s@%s:%d%s#%s", password, s.Host, s.Port, paramStr, name)
}

func serverToHysteriaLink(s Server) string {
	params := url.Values{}
	params.Set("protocol", "udp")
	if s.Method != "" {
		params.Set("auth", s.Method)
	}
	if s.ObfsParam != "" {
		var extra map[string]string
		if json.Unmarshal([]byte(s.ObfsParam), &extra) == nil {
			for k, v := range extra {
				params.Set(k, v)
			}
		}
	}
	name := url.PathEscape(s.Name)
	return fmt.Sprintf("hysteria://%s:%d?%s#%s", s.Host, s.Port, params.Encode(), name)
}

func serverToTuicLink(s Server) string {
	uuid := s.Method
	if uuid == "" {
		uuid = generateRandomString(32)
	}
	password := s.Obfs
	if password == "" {
		password = "default"
	}
	params := url.Values{}
	params.Set("congestion_control", "bbr")
	if s.ObfsParam != "" {
		var extra map[string]string
		if json.Unmarshal([]byte(s.ObfsParam), &extra) == nil {
			for k, v := range extra {
				params.Set(k, v)
			}
		}
	}
	name := url.PathEscape(s.Name)
	return fmt.Sprintf("tuic://%s:%s@%s:%d?%s#%s", uuid, password, s.Host, s.Port, params.Encode(), name)
}

// proxyDomains 常用代理域名列表
func proxyDomains() []string {
	return []string{
		"google.com", "youtube.com", "github.com", "openai.com", "chatgpt.com",
		"telegram.org", "t.me", "twitter.com", "x.com", "facebook.com",
		"instagram.com", "netflix.com", "spotify.com",
	}
}
