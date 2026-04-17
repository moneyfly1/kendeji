package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// DeviceInfo 设备信息
type DeviceInfo struct {
	DeviceName    string `json:"device_name"`
	DeviceType    string `json:"device_type"`
	ClientName    string `json:"client_name"`
	ClientVersion string `json:"client_version"`
	UserAgent     string `json:"user_agent"`
	Fingerprint   string `json:"fingerprint"`
}

// parseDeviceUA 从 User-Agent 解析设备信息
func parseDeviceUA(ua string) DeviceInfo {
	info := DeviceInfo{UserAgent: ua}
	lower := strings.ToLower(ua)

	// 识别客户端名称和版本
	clients := []struct {
		keyword string
		name    string
	}{
		{"clash-verge", "Clash Verge"},
		{"clashx", "ClashX"},
		{"clash.meta", "Clash Meta"},
		{"mihomo", "Mihomo"},
		{"stash", "Stash"},
		{"clash", "Clash"},
		{"shadowrocket", "Shadowrocket"},
		{"quantumult", "Quantumult X"},
		{"surge", "Surge"},
		{"v2rayn", "V2RayN"},
		{"v2rayng", "V2RayNG"},
		{"v2raya", "V2RayA"},
		{"nekoray", "NekoRay"},
		{"nekobox", "NekoBox"},
		{"hiddify", "Hiddify"},
		{"singbox", "sing-box"},
		{"sing-box", "sing-box"},
	}
	for _, c := range clients {
		if strings.Contains(lower, c.keyword) {
			info.ClientName = c.name
			// 尝试提取版本号
			idx := strings.Index(lower, c.keyword)
			rest := ua[idx+len(c.keyword):]
			rest = strings.TrimLeft(rest, "/ ")
			if len(rest) > 0 {
				ver := strings.FieldsFunc(rest, func(r rune) bool {
					return r == ' ' || r == '(' || r == ')'
				})
				if len(ver) > 0 {
					info.ClientVersion = ver[0]
				}
			}
			break
		}
	}

	// 识别设备类型
	if strings.Contains(lower, "iphone") || strings.Contains(lower, "ios") {
		info.DeviceType = "iOS"
		info.DeviceName = "iPhone"
	} else if strings.Contains(lower, "ipad") {
		info.DeviceType = "iOS"
		info.DeviceName = "iPad"
	} else if strings.Contains(lower, "android") {
		info.DeviceType = "Android"
		info.DeviceName = "Android"
	} else if strings.Contains(lower, "mac") || strings.Contains(lower, "darwin") {
		info.DeviceType = "macOS"
		info.DeviceName = "Mac"
	} else if strings.Contains(lower, "windows") || strings.Contains(lower, "win") {
		info.DeviceType = "Windows"
		info.DeviceName = "Windows PC"
	} else if strings.Contains(lower, "linux") {
		info.DeviceType = "Linux"
		info.DeviceName = "Linux"
	} else {
		info.DeviceType = "Unknown"
		info.DeviceName = "Unknown Device"
	}

	// 生成指纹：基于客户端+设备类型
	info.Fingerprint = generateDeviceFingerprint(info)

	return info
}

// generateDeviceFingerprint 生成设备指纹
func generateDeviceFingerprint(info DeviceInfo) string {
	raw := info.ClientName + "|" + info.DeviceType + "|" + info.UserAgent
	// 简单哈希
	h := uint64(0)
	for _, c := range raw {
		h = h*31 + uint64(c)
	}
	return fmt.Sprintf("%016x", h)
}

// checkAndRegisterDevice 检查设备限制并注册设备
// 返回 (是否允许, 错误)
func checkAndRegisterDevice(userID, planID, deviceLimit int, info DeviceInfo, ip string) (bool, error) {
	now := time.Now()
	nowStr := now.Format("2006-01-02 15:04:05")

	// 获取用户当前活跃的 user_plan
	var userPlanID int
	err := db.QueryRow(`SELECT id FROM user_plans WHERE user_id=? AND plan_id=? AND status='active' ORDER BY id DESC LIMIT 1`,
		userID, planID).Scan(&userPlanID)
	if err != nil {
		// 没有活跃套餐，允许通过（由上层判断）
		return true, nil
	}

	// 查找是否已有该指纹的设备
	var existingID int
	err = db.QueryRow(`SELECT id FROM devices WHERE user_id=? AND user_plan_id=? AND fingerprint=?`,
		userID, userPlanID, info.Fingerprint).Scan(&existingID)

	if err == nil {
		// 已存在的设备，更新最后活跃时间
		db.Exec(`UPDATE devices SET last_active_at=?, ip_address=? WHERE id=?`, nowStr, ip, existingID)
		return true, nil
	}

	// 新设备 - 检查设备数量
	// 只统计最近30天活跃的设备
	threshold := now.AddDate(0, 0, -30).Format("2006-01-02 15:04:05")
	var activeCount int
	db.QueryRow(`SELECT COUNT(*) FROM devices WHERE user_id=? AND user_plan_id=? AND last_active_at>?`,
		userID, userPlanID, threshold).Scan(&activeCount)

	if deviceLimit > 0 && activeCount >= deviceLimit {
		// 超出设备限制
		return false, nil
	}

	// 注册新设备
	_, err = db.Exec(`INSERT INTO devices (user_id, user_plan_id, device_name, device_type, client_name, client_version, user_agent, fingerprint, ip_address, last_active_at, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		userID, userPlanID, info.DeviceName, info.DeviceType, info.ClientName, info.ClientVersion,
		info.UserAgent, info.Fingerprint, ip, nowStr, nowStr)
	if err != nil {
		return false, err
	}

	// 更新 user_plans 的 current_devices
	db.Exec(`UPDATE user_plans SET current_devices=current_devices+1 WHERE id=?`, userPlanID)

	return true, nil
}

// jsonUnmarshalString 解析 JSON 字符串到 map
func jsonUnmarshalString(s string, v interface{}) error {
	return json.Unmarshal([]byte(s), v)
}
