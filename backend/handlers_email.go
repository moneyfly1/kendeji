package main

import (
	"crypto/tls"
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"net/smtp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// getConfigValue 从 system_config 表读取配置值
func getConfigValue(key string) string {
	var value string
	err := db.QueryRow(`SELECT value FROM system_config WHERE key = ?`, key).Scan(&value)
	if err != nil {
		return ""
	}
	return value
}

// generateEmailCode 生成6位数字验证码
func generateEmailCode() string {
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

// sendEmailCode 生成验证码并通过SMTP发送
func sendEmailCode(email, codeType string) error {
	// 防暴力：60秒内不能重复发送
	var lastCreated string
	err := db.QueryRow(`SELECT created_at FROM email_codes WHERE email = ? AND type = ? ORDER BY id DESC LIMIT 1`, email, codeType).Scan(&lastCreated)
	if err == nil && lastCreated != "" {
		t, parseErr := time.Parse("2006-01-02 15:04:05", lastCreated)
		if parseErr == nil && time.Since(t) < 60*time.Second {
			return fmt.Errorf("发送过于频繁，请60秒后再试")
		}
	}

	code := generateEmailCode()
	now := nowStr()
	expiredAt := time.Now().Add(5 * time.Minute).Format("2006-01-02 15:04:05")

	_, err = db.Exec(`INSERT INTO email_codes (email, code, type, used, created_at, expired_at) VALUES (?, ?, ?, 0, ?, ?)`,
		email, code, codeType, now, expiredAt)
	if err != nil {
		log.Printf("insert email_codes error: %v", err)
		return fmt.Errorf("验证码生成失败")
	}

	// 获取站点名称
	siteName := getConfigValue("site_name")
	if siteName == "" {
		siteName = "肯の机"
	}

	subject, body := buildVerificationCodeEmail(siteName, code)

	err = sendSMTPEmail(email, subject, body)
	if err != nil {
		log.Printf("send email error: %v", err)
		return fmt.Errorf("邮件发送失败: %v", err)
	}

	return nil
}

// verifyEmailCode 验证邮箱验证码，成功返回nil
func verifyEmailCode(email, code, codeType string) error {
	var id int
	var expiredAt string
	var used int
	err := db.QueryRow(`SELECT id, expired_at, used FROM email_codes WHERE email = ? AND code = ? AND type = ? ORDER BY id DESC LIMIT 1`,
		email, code, codeType).Scan(&id, &expiredAt, &used)
	if err == sql.ErrNoRows {
		return fmt.Errorf("验证码错误")
	}
	if err != nil {
		return fmt.Errorf("验证失败")
	}

	if used == 1 {
		return fmt.Errorf("验证码已使用")
	}

	t, parseErr := time.Parse("2006-01-02 15:04:05", expiredAt)
	if parseErr != nil || time.Now().After(t) {
		return fmt.Errorf("验证码已过期")
	}

	// 标记已使用
	db.Exec(`UPDATE email_codes SET used = 1 WHERE id = ?`, id)

	return nil
}

// POST /v1/admin/test-email - 管理员测试邮件发送
func adminTestEmail(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "请输入正确的邮箱")
		return
	}

	siteName := getConfigValue("site_name")
	if siteName == "" {
		siteName = "肯の机"
	}

	subject := fmt.Sprintf("[%s] 测试邮件", siteName)
	body := fmt.Sprintf(`<div style="max-width:600px;margin:0 auto;padding:20px;font-family:sans-serif;">
<h2 style="color:#333;">%s</h2>
<p>这是一封测试邮件，如果您收到此邮件，说明 SMTP 邮件配置正确。</p>
<p style="color:#999;font-size:12px;">发送时间: %s</p>
</div>`, siteName, nowStr())

	err := sendSMTPEmail(req.Email, subject, body)
	if err != nil {
		fail(c, 500, fmt.Sprintf("邮件发送失败: %v", err))
		return
	}

	success(c, nil, "测试邮件发送成功")
}

// sendSMTPEmail 底层SMTP发送函数
func sendSMTPEmail(to, subject, htmlBody string) error {
	host := getConfigValue("smtp_host")
	port := getConfigValue("smtp_port")
	user := getConfigValue("smtp_user")
	pass := getConfigValue("smtp_pass")
	fromName := getConfigValue("smtp_from_name")
	encryption := getConfigValue("smtp_encryption")

	if host == "" || port == "" || user == "" || pass == "" {
		return fmt.Errorf("SMTP 未配置，请在系统设置中配置邮件服务")
	}

	if fromName == "" {
		fromName = "肯の机"
	}

	from := user
	addr := host + ":" + port

	headers := make(map[string]string)
	headers["From"] = fmt.Sprintf("%s <%s>", fromName, from)
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	var msg strings.Builder
	for k, v := range headers {
		msg.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	msg.WriteString("\r\n")
	msg.WriteString(htmlBody)

	auth := smtp.PlainAuth("", user, pass, host)

	if encryption == "ssl" || encryption == "SSL" || port == "465" {
		// SSL/TLS 直连
		tlsConfig := &tls.Config{
			ServerName: host,
		}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("TLS连接失败: %v", err)
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, host)
		if err != nil {
			return fmt.Errorf("SMTP客户端创建失败: %v", err)
		}
		defer client.Close()

		if err = client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP认证失败: %v", err)
		}
		if err = client.Mail(from); err != nil {
			return fmt.Errorf("MAIL FROM失败: %v", err)
		}
		if err = client.Rcpt(to); err != nil {
			return fmt.Errorf("RCPT TO失败: %v", err)
		}
		w, err := client.Data()
		if err != nil {
			return fmt.Errorf("DATA失败: %v", err)
		}
		_, err = w.Write([]byte(msg.String()))
		if err != nil {
			return fmt.Errorf("写入邮件内容失败: %v", err)
		}
		err = w.Close()
		if err != nil {
			return fmt.Errorf("关闭写入失败: %v", err)
		}
		return client.Quit()
	}

	// STARTTLS 或明文
	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg.String()))
}
