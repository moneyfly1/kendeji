package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

// ========== 节点采集 ==========

func adminCollectNodes(c *gin.Context) {
	var req struct {
		URLs            []string `json:"urls" binding:"required"`
		FilterKeywords  []string `json:"filter_keywords"`
		IncludeKeywords string   `json:"include_keywords"`
		ExcludeKeywords string   `json:"exclude_keywords"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}

	// 解析包含/排除关键词
	var includeKWs, excludeKWs []string
	if req.IncludeKeywords != "" {
		for _, kw := range strings.Split(req.IncludeKeywords, ",") {
			kw = strings.TrimSpace(kw)
			if kw != "" {
				includeKWs = append(includeKWs, kw)
			}
		}
	}
	if req.ExcludeKeywords != "" {
		for _, kw := range strings.Split(req.ExcludeKeywords, ",") {
			kw = strings.TrimSpace(kw)
			if kw != "" {
				excludeKWs = append(excludeKWs, kw)
			}
		}
	}
	// 兼容旧的 filter_keywords 字段（作为排除关键词）
	excludeKWs = append(excludeKWs, req.FilterKeywords...)

	client := &http.Client{Timeout: 30 * time.Second}
	linkRe := regexp.MustCompile(`(vmess|vless|trojan|ss|ssr|hysteria2|hysteria|hy2|hy|tuic|naive|anytls|socks|http|wireguard)://[^\s<>"]+`)
	var allNodes []map[string]interface{}

	for _, url := range req.URLs {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}

		content := string(body)

		// 先尝试解析为 Clash YAML
		if clashNodes := parseClashYAMLNodes(content); len(clashNodes) > 0 {
			for _, node := range clashNodes {
				if filterNode(node, includeKWs, excludeKWs) {
					allNodes = append(allNodes, node)
				}
			}
			continue
		}

		// 尝试 base64 解码
		if decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(content)); err == nil {
			content = string(decoded)
		} else if decoded, err := base64.RawStdEncoding.DecodeString(strings.TrimSpace(content)); err == nil {
			content = string(decoded)
		}

		links := linkRe.FindAllString(content, -1)
		for _, link := range links {
			node := parseProxyLink(link)
			if node == nil {
				continue
			}
			if filterNode(node, includeKWs, excludeKWs) {
				allNodes = append(allNodes, node)
			}
		}
	}

	if allNodes == nil {
		allNodes = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: allNodes, Message: fmt.Sprintf("共解析到 %d 个节点", len(allNodes))})
}

func parseProxyLink(link string) map[string]interface{} {
	parts := strings.SplitN(link, "://", 2)
	if len(parts) != 2 {
		return nil
	}
	protocol := parts[0]
	payload := parts[1]

	node := map[string]interface{}{
		"protocol": protocol,
		"raw":      link,
	}

	switch protocol {
	case "vmess":
		// vmess:// 后面是 base64 编码的 JSON
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(payload))
		if err != nil {
			decoded, err = base64.RawStdEncoding.DecodeString(strings.TrimSpace(payload))
			if err != nil {
				return nil
			}
		}
		// 简单提取字段
		s := string(decoded)
		node["name"] = extractJSON(s, "ps")
		node["host"] = extractJSON(s, "add")
		node["port"] = extractJSON(s, "port")
		node["method"] = "auto"

	case "vless", "trojan":
		// vless://uuid@host:port?params#name 或 trojan://password@host:port?params#name
		if idx := strings.LastIndex(payload, "#"); idx >= 0 {
			node["name"] = decodeURIComponent(payload[idx+1:])
			payload = payload[:idx]
		}
		var queryParams string
		if idx := strings.Index(payload, "?"); idx >= 0 {
			queryParams = payload[idx+1:]
			payload = payload[:idx]
		}
		if idx := strings.Index(payload, "@"); idx >= 0 {
			node["method"] = payload[:idx] // uuid 或 password
			hostPort := payload[idx+1:]
			if colonIdx := strings.LastIndex(hostPort, ":"); colonIdx >= 0 {
				node["host"] = hostPort[:colonIdx]
				node["port"] = hostPort[colonIdx+1:]
			}
		}
		if queryParams != "" {
			node["obfs_param"] = queryParamsToJSON(queryParams)
		}

	case "ssr", "shadowsocksr":
		// ssr://base64(host:port:protocol:method:obfs:base64pass)
		decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(payload))
		if err != nil {
			return nil
		}
		s := string(decoded)
		mainParts := strings.SplitN(s, "/?", 2)
		fields := strings.SplitN(mainParts[0], ":", 6)
		if len(fields) >= 6 {
			node["host"] = fields[0]
			node["port"] = fields[1]
			node["method"] = fields[3]
			node["obfs"] = fields[4]
			if pw, err := base64.RawURLEncoding.DecodeString(fields[5]); err == nil {
				node["obfs_param"] = fmt.Sprintf(`{"password":"%s","protocol":"%s","obfs":"%s"}`, string(pw), fields[2], fields[4])
			}
		}
		if len(mainParts) > 1 {
			// 提取 remarks
			if idx := strings.Index(mainParts[1], "remarks="); idx >= 0 {
				val := mainParts[1][idx+8:]
				if end := strings.Index(val, "&"); end >= 0 {
					val = val[:end]
				}
				if decoded, err := base64.RawURLEncoding.DecodeString(val); err == nil {
					node["name"] = string(decoded)
				}
			}
		}

	case "hysteria2", "hy2":
		// hysteria2://password@host:port?params#name
		if idx := strings.LastIndex(payload, "#"); idx >= 0 {
			node["name"] = decodeURIComponent(payload[idx+1:])
			payload = payload[:idx]
		}
		var queryParams string
		if idx := strings.Index(payload, "?"); idx >= 0 {
			queryParams = payload[idx+1:]
			payload = payload[:idx]
		}
		if idx := strings.Index(payload, "@"); idx >= 0 {
			node["method"] = payload[:idx]
			hostPort := payload[idx+1:]
			if colonIdx := strings.LastIndex(hostPort, ":"); colonIdx >= 0 {
				node["host"] = hostPort[:colonIdx]
				node["port"] = hostPort[colonIdx+1:]
			}
		}
		node["protocol"] = "hysteria2"
		if queryParams != "" {
			node["obfs_param"] = queryParamsToJSON(queryParams)
		}

	case "hysteria", "hy":
		// hysteria://host:port?params#name
		if idx := strings.LastIndex(payload, "#"); idx >= 0 {
			node["name"] = decodeURIComponent(payload[idx+1:])
			payload = payload[:idx]
		}
		var queryParams string
		if idx := strings.Index(payload, "?"); idx >= 0 {
			queryParams = payload[idx+1:]
			payload = payload[:idx]
		}
		if colonIdx := strings.LastIndex(payload, ":"); colonIdx >= 0 {
			node["host"] = payload[:colonIdx]
			node["port"] = payload[colonIdx+1:]
		}
		node["protocol"] = "hysteria"
		if queryParams != "" {
			node["obfs_param"] = queryParamsToJSON(queryParams)
			// 提取 auth
			if idx := strings.Index(queryParams, "auth="); idx >= 0 {
				val := queryParams[idx+5:]
				if end := strings.Index(val, "&"); end >= 0 {
					val = val[:end]
				}
				node["method"] = val
			}
		}

	case "tuic":
		// tuic://uuid:password@host:port?params#name
		if idx := strings.LastIndex(payload, "#"); idx >= 0 {
			node["name"] = decodeURIComponent(payload[idx+1:])
			payload = payload[:idx]
		}
		var queryParams string
		if idx := strings.Index(payload, "?"); idx >= 0 {
			queryParams = payload[idx+1:]
			payload = payload[:idx]
		}
		if idx := strings.Index(payload, "@"); idx >= 0 {
			userInfo := payload[:idx]
			hostPort := payload[idx+1:]
			if colonIdx := strings.Index(userInfo, ":"); colonIdx >= 0 {
				node["method"] = userInfo[:colonIdx]
				node["obfs"] = userInfo[colonIdx+1:]
			}
			if colonIdx := strings.LastIndex(hostPort, ":"); colonIdx >= 0 {
				node["host"] = hostPort[:colonIdx]
				node["port"] = hostPort[colonIdx+1:]
			}
		}
		if queryParams != "" {
			node["obfs_param"] = queryParamsToJSON(queryParams)
		}

	case "ss":
		// ss://base64(method:password)@host:port#name 或 ss://base64#name
		if idx := strings.LastIndex(payload, "#"); idx >= 0 {
			node["name"] = decodeURIComponent(payload[idx+1:])
			payload = payload[:idx]
		}
		if idx := strings.Index(payload, "@"); idx >= 0 {
			userInfo := payload[:idx]
			hostPort := payload[idx+1:]
			// 解码 userInfo
			if decoded, err := base64.RawURLEncoding.DecodeString(userInfo); err == nil {
				if mIdx := strings.Index(string(decoded), ":"); mIdx >= 0 {
					node["method"] = string(decoded)[:mIdx]
				}
			}
			if colonIdx := strings.LastIndex(hostPort, ":"); colonIdx >= 0 {
				node["host"] = hostPort[:colonIdx]
				node["port"] = hostPort[colonIdx+1:]
			}
		} else {
			// 整体 base64
			if decoded, err := base64.RawURLEncoding.DecodeString(payload); err == nil {
				s := string(decoded)
				if idx := strings.Index(s, "@"); idx >= 0 {
					if mIdx := strings.Index(s[:idx], ":"); mIdx >= 0 {
						node["method"] = s[:mIdx]
					}
					hostPort := s[idx+1:]
					if colonIdx := strings.LastIndex(hostPort, ":"); colonIdx >= 0 {
						node["host"] = hostPort[:colonIdx]
						node["port"] = hostPort[colonIdx+1:]
					}
				}
			}
		}
	default:
		// 通用 protocol://[userinfo@]host:port[?params][#name] 格式
		if idx := strings.LastIndex(payload, "#"); idx >= 0 {
			node["name"] = decodeURIComponent(payload[idx+1:])
			payload = payload[:idx]
		}
		if idx := strings.Index(payload, "?"); idx >= 0 {
			payload = payload[:idx]
		}
		if idx := strings.Index(payload, "@"); idx >= 0 {
			node["method"] = payload[:idx]
			payload = payload[idx+1:]
		}
		if colonIdx := strings.LastIndex(payload, ":"); colonIdx >= 0 {
			node["host"] = payload[:colonIdx]
			node["port"] = payload[colonIdx+1:]
		}
	}

	// 确保有 host
	if node["host"] == nil || node["host"] == "" {
		return nil
	}
	if node["name"] == nil {
		node["name"] = fmt.Sprintf("%s:%v", node["host"], node["port"])
	}
	return node
}

func extractJSON(jsonStr, key string) string {
	// 简单提取 JSON 字段值（避免引入 encoding/json 解析到 map）
	search := fmt.Sprintf(`"%s"`, key)
	idx := strings.Index(jsonStr, search)
	if idx < 0 {
		return ""
	}
	rest := jsonStr[idx+len(search):]
	// 跳过 : 和空格
	rest = strings.TrimLeft(rest, ": \t")
	if len(rest) == 0 {
		return ""
	}
	if rest[0] == '"' {
		end := strings.Index(rest[1:], `"`)
		if end >= 0 {
			return rest[1 : end+1]
		}
	}
	// 数字等非字符串值
	end := strings.IndexAny(rest, ",}\n")
	if end >= 0 {
		return strings.Trim(rest[:end], `" `)
	}
	return ""
}

func decodeURIComponent(s string) string {
	// 简单 URL 解码
	result := strings.ReplaceAll(s, "%20", " ")
	result = strings.ReplaceAll(result, "%23", "#")
	result = strings.ReplaceAll(result, "%25", "%")
	result = strings.ReplaceAll(result, "+", " ")
	return result
}

// queryParamsToJSON 将 URL query 参数转为 JSON 字符串
func queryParamsToJSON(query string) string {
	pairs := strings.Split(query, "&")
	parts := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) == 2 && kv[0] != "" {
			parts = append(parts, fmt.Sprintf(`"%s":"%s"`, kv[0], kv[1]))
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// ========== 节点批量导入 ==========

func adminImportNodes(c *gin.Context) {
	var req struct {
		Nodes []struct {
			Name      string      `json:"name"`
			Host      string      `json:"host"`
			Server    string      `json:"server"`
			Port      interface{} `json:"port"`
			Method    string      `json:"method"`
			Protocol  string      `json:"protocol"`
			Obfs      string      `json:"obfs"`
			ObfsParam string      `json:"obfs_param"`
			Group     string      `json:"group"`
			Country   string      `json:"country"`
			City      string      `json:"city"`
			Tags      string      `json:"tags"`
			LineType  string      `json:"line_type"`
			Raw       string      `json:"raw"`
		} `json:"nodes" binding:"required"`
		DeleteOld   bool `json:"delete_old"`
		SourceIndex int  `json:"source_index"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}

	// 删除旧的采集节点（非手动创建的，line_type != 'dedicated'）
	if req.DeleteOld {
		if req.SourceIndex > 0 {
			// 只删除同一来源的节点
			db.Exec(`DELETE FROM servers WHERE source_index = ? AND is_manual = 0`, req.SourceIndex)
		} else {
			db.Exec(`DELETE FROM servers WHERE (line_type='normal' OR line_type='' OR line_type IS NULL) AND is_manual = 0`)
		}
	}

	now := nowStr()
	imported := 0
	skipped := 0
	for _, n := range req.Nodes {
		host := n.Host
		if host == "" {
			host = n.Server
		}
		if host == "" {
			skipped++
			continue
		}

		// 解析端口
		port := 0
		switch v := n.Port.(type) {
		case float64:
			port = int(v)
		case string:
			fmt.Sscanf(v, "%d", &port)
		}

		// 按 host:port 去重
		var exists int
		db.QueryRow(`SELECT COUNT(*) FROM servers WHERE host=? AND port=?`, host, port).Scan(&exists)
		if exists > 0 {
			skipped++
			continue
		}
		if n.Name == "" {
			n.Name = fmt.Sprintf("%s:%d", host, port)
		}
		if n.LineType == "" {
			n.LineType = "normal"
		}
		_, err := db.Exec(`INSERT INTO servers (name, host, port, method, protocol, obfs, obfs_param, "group", country, city, status, sort, tags, line_type, config, is_manual, source_index, is_active, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,'online',0,?,?,?,0,?,1,?)`,
			n.Name, host, port, n.Method, n.Protocol, n.Obfs, n.ObfsParam, n.Group, n.Country, n.City, n.Tags, n.LineType, n.Raw, req.SourceIndex, now)
		if err == nil {
			imported++
		}
	}

	c.JSON(200, Response{Code: 0, Message: fmt.Sprintf("导入成功 %d 个，跳过重复 %d 个", imported, skipped)})
}

// filterNode 统一的关键词过滤
func filterNode(node map[string]interface{}, includeKWs, excludeKWs []string) bool {
	name, _ := node["name"].(string)
	server, _ := node["host"].(string)
	if server == "" {
		server, _ = node["server"].(string)
	}
	combined := name + " " + server

	for _, kw := range excludeKWs {
		if kw != "" && (strings.Contains(name, kw) || strings.Contains(server, kw)) {
			return false
		}
	}
	if len(includeKWs) > 0 {
		for _, kw := range includeKWs {
			if strings.Contains(combined, kw) {
				return true
			}
		}
		return false
	}
	return true
}

// parseClashYAMLNodes 解析 Clash YAML 配置中的代理节点
func parseClashYAMLNodes(content string) []map[string]interface{} {
	// 快速检查是否像 YAML
	if !strings.Contains(content, "proxies:") {
		return nil
	}

	var config struct {
		Proxies []map[string]interface{} `yaml:"proxies"`
	}
	if err := yaml.Unmarshal([]byte(content), &config); err != nil {
		return nil
	}
	if len(config.Proxies) == 0 {
		return nil
	}

	var nodes []map[string]interface{}
	for _, p := range config.Proxies {
		node := clashProxyToNode(p)
		if node != nil {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

// clashProxyToNode 将 Clash proxy 配置转为统一节点格式
func clashProxyToNode(p map[string]interface{}) map[string]interface{} {
	pType, _ := p["type"].(string)
	name, _ := p["name"].(string)
	server, _ := p["server"].(string)
	if server == "" {
		return nil
	}

	port := 0
	switch v := p["port"].(type) {
	case int:
		port = v
	case float64:
		port = int(v)
	case string:
		port, _ = strconv.Atoi(v)
	}

	node := map[string]interface{}{
		"name":     name,
		"host":     server,
		"port":     strconv.Itoa(port),
		"protocol": pType,
	}

	// 收集额外参数到 obfs_param JSON
	extra := make(map[string]string)

	switch strings.ToLower(pType) {
	case "vmess":
		if uuid, ok := p["uuid"].(string); ok {
			node["method"] = uuid
		}
		if net, ok := p["network"].(string); ok {
			extra["net"] = net
		}
		if cipher, ok := p["cipher"].(string); ok {
			extra["cipher"] = cipher
		}
		if tls, ok := p["tls"].(bool); ok && tls {
			extra["tls"] = "tls"
			if sni, ok := p["servername"].(string); ok {
				extra["sni"] = sni
			}
		}
		if wsOpts, ok := p["ws-opts"].(map[string]interface{}); ok {
			if path, ok := wsOpts["path"].(string); ok {
				extra["path"] = path
			}
			if headers, ok := wsOpts["headers"].(map[string]interface{}); ok {
				if host, ok := headers["Host"].(string); ok {
					extra["host"] = host
				}
			}
		}

	case "vless":
		if uuid, ok := p["uuid"].(string); ok {
			node["method"] = uuid
		}
		if flow, ok := p["flow"].(string); ok {
			extra["flow"] = flow
		}
		if net, ok := p["network"].(string); ok {
			extra["type"] = net
		}
		if sni, ok := p["servername"].(string); ok {
			extra["sni"] = sni
		}
		if realityOpts, ok := p["reality-opts"].(map[string]interface{}); ok {
			extra["security"] = "reality"
			if pbk, ok := realityOpts["public-key"].(string); ok {
				extra["pbk"] = pbk
			}
			if sid, ok := realityOpts["short-id"].(string); ok {
				extra["sid"] = sid
			}
		} else if tls, ok := p["tls"].(bool); ok && tls {
			extra["security"] = "tls"
		}

	case "trojan":
		if pw, ok := p["password"].(string); ok {
			node["method"] = pw
		}
		if sni, ok := p["sni"].(string); ok {
			extra["sni"] = sni
		}
		extra["security"] = "tls"

	case "ss":
		node["protocol"] = "ss"
		if cipher, ok := p["cipher"].(string); ok {
			node["method"] = cipher
		}
		if pw, ok := p["password"].(string); ok {
			node["obfs"] = pw
		}

	case "ssr":
		node["protocol"] = "ssr"
		if cipher, ok := p["cipher"].(string); ok {
			node["method"] = cipher
		}
		if pw, ok := p["password"].(string); ok {
			node["obfs"] = pw
		}
		if proto, ok := p["protocol"].(string); ok {
			extra["protocol"] = proto
		}
		if obfs, ok := p["obfs"].(string); ok {
			extra["obfs"] = obfs
		}

	case "hysteria2":
		if pw, ok := p["password"].(string); ok {
			node["method"] = pw
		}
		if sni, ok := p["sni"].(string); ok {
			extra["sni"] = sni
		}

	case "hysteria":
		if auth, ok := p["auth-str"].(string); ok {
			node["method"] = auth
		}
		if sni, ok := p["sni"].(string); ok {
			extra["sni"] = sni
		}

	case "tuic":
		if uuid, ok := p["uuid"].(string); ok {
			node["method"] = uuid
		}
		if pw, ok := p["password"].(string); ok {
			node["obfs"] = pw
		}

	default:
		return nil
	}

	// 将 extra 参数序列化为 JSON 存入 obfs_param
	if len(extra) > 0 {
		parts := make([]string, 0, len(extra))
		for k, v := range extra {
			parts = append(parts, fmt.Sprintf(`"%s":"%s"`, k, v))
		}
		node["obfs_param"] = "{" + strings.Join(parts, ",") + "}"
	}

	return node
}

// ========== 自动采集 ==========

// autoCollectAndImport 从配置的URL自动采集节点并入库
func autoCollectAndImport() (int, error) {
	urlsStr := getConfigValue("collect_urls")
	if urlsStr == "" {
		return 0, fmt.Errorf("未配置采集地址")
	}
	var urls []string
	for _, u := range strings.Split(urlsStr, "\n") {
		u = strings.TrimSpace(u)
		if u != "" {
			urls = append(urls, u)
		}
	}
	if len(urls) == 0 {
		return 0, fmt.Errorf("未配置有效采集地址")
	}

	var excludeKWs []string
	kwStr := getConfigValue("collect_filter_keywords")
	for _, kw := range strings.Split(kwStr, "\n") {
		kw = strings.TrimSpace(kw)
		if kw != "" {
			excludeKWs = append(excludeKWs, kw)
		}
	}

	client := &http.Client{Timeout: 30 * time.Second}
	linkRe := regexp.MustCompile(`(vmess|vless|trojan|ss|ssr|hysteria2|hysteria|hy2|hy|tuic|naive|anytls|socks|http|wireguard)://[^\s<>"]+`)
	var allNodes []map[string]interface{}

	for sourceIdx, url := range urls {
		resp, err := client.Get(url)
		if err != nil {
			log.Printf("采集URL失败: %s, err=%v", url, err)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			continue
		}
		content := string(body)
		if clashNodes := parseClashYAMLNodes(content); len(clashNodes) > 0 {
			for _, nd := range clashNodes {
				if filterNode(nd, nil, excludeKWs) {
					nd["source_index"] = sourceIdx + 1
					allNodes = append(allNodes, nd)
				}
			}
			continue
		}
		if decoded, e := base64.StdEncoding.DecodeString(strings.TrimSpace(content)); e == nil {
			content = string(decoded)
		} else if decoded, e := base64.RawStdEncoding.DecodeString(strings.TrimSpace(content)); e == nil {
			content = string(decoded)
		}
		links := linkRe.FindAllString(content, -1)
		for _, link := range links {
			nd := parseProxyLink(link)
			if nd != nil && filterNode(nd, nil, excludeKWs) {
				nd["source_index"] = sourceIdx + 1
				allNodes = append(allNodes, nd)
			}
		}
	}

	if len(allNodes) == 0 {
		return 0, fmt.Errorf("未采集到任何节点")
	}

	db.Exec(`DELETE FROM servers WHERE is_manual=0 AND (line_type='normal' OR line_type='' OR line_type IS NULL)`)
	now := nowStr()
	imported := 0
	seen := make(map[string]bool)
	for _, n := range allNodes {
		host, _ := n["host"].(string)
		if host == "" {
			host, _ = n["server"].(string)
		}
		if host == "" {
			continue
		}
		portVal := fmt.Sprintf("%v", n["port"])
		port := 0
		fmt.Sscanf(portVal, "%d", &port)
		key := fmt.Sprintf("%s:%d", host, port)
		if seen[key] {
			continue
		}
		seen[key] = true
		name, _ := n["name"].(string)
		if name == "" {
			name = key
		}
		method, _ := n["method"].(string)
		protocol, _ := n["protocol"].(string)
		obfs, _ := n["obfs"].(string)
		obfsParam, _ := n["obfs_param"].(string)
		group, _ := n["group"].(string)
		country, _ := n["country"].(string)
		city, _ := n["city"].(string)
		raw, _ := n["raw"].(string)
		sourceIndex := 0
		if si, ok := n["source_index"].(int); ok {
			sourceIndex = si
		}
		_, err := db.Exec(`INSERT INTO servers (name,host,port,method,protocol,obfs,obfs_param,"group",country,city,status,sort,tags,line_type,config,is_manual,source_index,is_active,created_at) VALUES(?,?,?,?,?,?,?,?,?,?,'online',0,'','normal',?,0,?,1,?)`,
			name, host, port, method, protocol, obfs, obfsParam, group, country, city, raw, sourceIndex, now)
		if err == nil {
			imported++
		}
	}
	db.Exec(`UPDATE system_config SET value=? WHERE key='collect_last_update'`, now)
	log.Printf("自动采集完成: %d 个节点入库", imported)
	return imported, nil
}

func adminAutoCollect(c *gin.Context) {
	count, err := autoCollectAndImport()
	if err != nil {
		fail(c, 400, err.Error())
		return
	}
	success(c, map[string]int{"imported": count}, fmt.Sprintf("采集完成，共导入 %d 个节点", count))
}

func adminGetCollectConfig(c *gin.Context) {
	var nodeCount int
	db.QueryRow(`SELECT COUNT(*) FROM servers WHERE is_manual=0`).Scan(&nodeCount)
	success(c, map[string]interface{}{
		"urls": getConfigValue("collect_urls"), "filter_keywords": getConfigValue("collect_filter_keywords"),
		"enable_schedule": getConfigValue("collect_enable_schedule"), "interval": getConfigValue("collect_interval"),
		"last_update": getConfigValue("collect_last_update"), "node_count": nodeCount,
	}, "")
}

func adminUpdateCollectConfig(c *gin.Context) {
	var req struct {
		URLs           string `json:"urls"`
		FilterKeywords string `json:"filter_keywords"`
		EnableSchedule string `json:"enable_schedule"`
		Interval       string `json:"interval"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	now := nowStr()
	db.Exec(`INSERT OR REPLACE INTO system_config (key,value,description,updated_at) VALUES('collect_urls',?,'采集订阅地址',?)`, req.URLs, now)
	db.Exec(`INSERT OR REPLACE INTO system_config (key,value,description,updated_at) VALUES('collect_filter_keywords',?,'过滤关键词',?)`, req.FilterKeywords, now)
	db.Exec(`INSERT OR REPLACE INTO system_config (key,value,description,updated_at) VALUES('collect_enable_schedule',?,'启用定时采集',?)`, req.EnableSchedule, now)
	db.Exec(`INSERT OR REPLACE INTO system_config (key,value,description,updated_at) VALUES('collect_interval',?,'采集间隔(秒)',?)`, req.Interval, now)
	success(c, nil, "配置已保存")
}
