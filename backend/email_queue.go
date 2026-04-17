package main

import (
	"log"
	"time"
)

// queueEmail 将邮件加入发送队列
func queueEmail(toEmail, subject, content, emailType string) error {
	now := nowStr()
	_, err := db.Exec(`INSERT INTO email_queue (to_email, subject, content, email_type, status, created_at, updated_at) VALUES (?,?,?,?,'pending',?,?)`,
		toEmail, subject, content, emailType, now, now)
	if err != nil {
		log.Printf("邮件入队失败: to=%s, type=%s, err=%v", toEmail, emailType, err)
	}
	return err
}

// isEmailNotifyEnabled 检查邮件通知开关是否开启
func isEmailNotifyEnabled(notifyKey string) bool {
	val := getConfigValue(notifyKey)
	return val == "1" || val == ""
}

// processEmailQueue 处理待发送邮件队列
func processEmailQueue() {
	rows, err := db.Query(`SELECT id, to_email, subject, content, retry_count, max_retries FROM email_queue WHERE status='pending' AND retry_count < max_retries ORDER BY created_at ASC LIMIT 10`)
	if err != nil {
		log.Printf("查询邮件队列失败: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id, retryCount, maxRetries int
		var toEmail, subject, content string
		if err := rows.Scan(&id, &toEmail, &subject, &content, &retryCount, &maxRetries); err != nil {
			continue
		}

		err := sendSMTPEmail(toEmail, subject, content)
		now := nowStr()
		if err != nil {
			retryCount++
			status := "pending"
			if retryCount >= maxRetries {
				status = "failed"
			}
			db.Exec(`UPDATE email_queue SET status=?, retry_count=?, error_message=?, updated_at=? WHERE id=?`,
				status, retryCount, err.Error(), now, id)
			log.Printf("邮件发送失败: id=%d, to=%s, retry=%d/%d, err=%v", id, toEmail, retryCount, maxRetries, err)
		} else {
			db.Exec(`UPDATE email_queue SET status='sent', sent_at=?, updated_at=? WHERE id=?`, now, now, id)
		}
	}
}

// getEmailQueueStats 获取邮件队列统计
func getEmailQueueStats() map[string]int {
	stats := map[string]int{"pending": 0, "sent": 0, "failed": 0}
	rows, err := db.Query(`SELECT status, COUNT(*) FROM email_queue GROUP BY status`)
	if err != nil {
		return stats
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err == nil {
			stats[status] = count
		}
	}
	return stats
}

// cleanupOldEmails 清理30天前已发送的邮件记录
func cleanupOldEmails() {
	cutoff := time.Now().AddDate(0, 0, -30).Format("2006-01-02 15:04:05")
	result, err := db.Exec(`DELETE FROM email_queue WHERE status='sent' AND sent_at < ?`, cutoff)
	if err == nil {
		if n, _ := result.RowsAffected(); n > 0 {
			log.Printf("清理了 %d 条旧邮件记录", n)
		}
	}
}

// cleanupExpiredCodes 清理过期验证码
func cleanupExpiredCodes() {
	cutoff := time.Now().AddDate(0, 0, -7).Format("2006-01-02 15:04:05")
	db.Exec(`DELETE FROM email_codes WHERE created_at < ?`, cutoff)
}
