package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

// startScheduler 启动所有定时任务
func startScheduler() {
	log.Println("定时任务调度器已启动")
	go startEmailQueueProcessor()
	go startExpiryChecker()
	go startDataCleaner()
	go startAutoCollector()
}

// startEmailQueueProcessor 每1分钟处理邮件队列
func startEmailQueueProcessor() {
	processEmailQueue()
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		processEmailQueue()
	}
}

// startExpiryChecker 每24小时检查到期订阅
func startExpiryChecker() {
	time.Sleep(10 * time.Second) // 启动延迟，等待系统就绪
	checkExpiringSubscriptions()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		checkExpiringSubscriptions()
	}
}

// startDataCleaner 每24小时清理过期数据
func startDataCleaner() {
	time.Sleep(30 * time.Second)
	cleanupOldEmails()
	cleanupExpiredCodes()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		cleanupOldEmails()
		cleanupExpiredCodes()
	}
}

// startAutoCollector 定时自动采集节点
func startAutoCollector() {
	time.Sleep(15 * time.Second)
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	checkAndRunCollect()
	for range ticker.C {
		checkAndRunCollect()
	}
}

func checkAndRunCollect() {
	if getConfigValue("collect_enable_schedule") != "1" {
		return
	}
	interval := 3600
	if v := getConfigValue("collect_interval"); v != "" {
		fmt.Sscanf(v, "%d", &interval)
	}
	if interval < 300 {
		interval = 300
	}

	lastUpdate := getConfigValue("collect_last_update")
	if lastUpdate != "" {
		t, err := time.Parse("2006-01-02 15:04:05", lastUpdate)
		if err == nil && time.Since(t) < time.Duration(interval)*time.Second {
			return
		}
	}

	log.Println("开始定时自动采集节点...")
	count, err := autoCollectAndImport()
	if err != nil {
		log.Printf("定时采集失败: %v", err)
	} else {
		log.Printf("定时采集成功: %d 个节点", count)
	}
}
func checkExpiringSubscriptions() {
	if !isEmailNotifyEnabled("email_notify_expiry_reminder") {
		return
	}

	siteName := getConfigValue("site_name")
	if siteName == "" {
		siteName = "肯の机"
	}
	siteURL := getConfigValue("site_url")
	if siteURL == "" {
		siteURL = "https://kendeji.io"
	}

	now := time.Now()

	// 检查 7天、3天、1天后到期 和 已过期
	checks := []struct {
		days      int
		isExpired bool
	}{
		{7, false},
		{3, false},
		{1, false},
		{0, true},
	}

	for _, check := range checks {
		sendExpiryReminders(siteName, now, check.days, check.isExpired)
	}
}

// sendExpiryReminders 发送到期提醒
func sendExpiryReminders(siteName string, now time.Time, remainingDays int, isExpired bool) {
	var rows *sql.Rows
	var err error

	if isExpired {
		yesterday := now.Add(-24 * time.Hour).Format("2006-01-02 15:04:05")
		nowStr := now.Format("2006-01-02 15:04:05")
		rows, err = db.Query(`SELECT up.id, u.email, COALESCE(u.name, u.email), COALESCE(p.name,''), up.expired_at
			FROM user_plans up
			JOIN users u ON u.id = up.user_id
			LEFT JOIN plans p ON p.id = up.plan_id
			WHERE up.status='active' AND up.expired_at <= ? AND up.expired_at > ?`, nowStr, yesterday)
	} else {
		target := now.Add(time.Duration(remainingDays) * 24 * time.Hour)
		before := target.Add(-1 * time.Hour).Format("2006-01-02 15:04:05")
		after := target.Add(1 * time.Hour).Format("2006-01-02 15:04:05")
		rows, err = db.Query(`SELECT up.id, u.email, COALESCE(u.name, u.email), COALESCE(p.name,''), up.expired_at
			FROM user_plans up
			JOIN users u ON u.id = up.user_id
			LEFT JOIN plans p ON p.id = up.plan_id
			WHERE up.status='active' AND up.expired_at >= ? AND up.expired_at <= ?`, before, after)
	}

	if err != nil {
		log.Printf("查询到期订阅失败: %v", err)
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var upID int
		var email, username, planName, expiredAt string
		if err := rows.Scan(&upID, &email, &username, &planName, &expiredAt); err != nil {
			continue
		}
		if planName == "" {
			planName = "默认套餐"
		}

		// 检查24小时内是否已发送过同类提醒
		var recentCount int
		cutoff := now.Add(-24 * time.Hour).Format("2006-01-02 15:04:05")
		emailType := fmt.Sprintf("expiry_reminder_%d", remainingDays)
		if isExpired {
			emailType = "expiry_expired"
		}
		db.QueryRow(`SELECT COUNT(*) FROM email_queue WHERE to_email=? AND email_type=? AND created_at>?`,
			email, emailType, cutoff).Scan(&recentCount)
		if recentCount > 0 {
			continue
		}

		subject, body := buildExpiryReminderEmail(siteName, username, planName, expiredAt, remainingDays, isExpired)
		queueEmail(email, subject, body, emailType)
		count++
	}

	if count > 0 {
		statusText := fmt.Sprintf("%d天后到期", remainingDays)
		if isExpired {
			statusText = "已过期"
		}
		log.Printf("发送了 %d 封%s提醒邮件", count, statusText)
	}
}
