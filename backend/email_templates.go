package main

import (
	"fmt"
	"time"
)

// 邮件基础模板
func emailBaseTemplate(siteName, title, content, footerText string) string {
	year := time.Now().Year()
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s</title>
    <style>
        body {margin:0;padding:0;font-family:"Helvetica Neue",Helvetica,Arial,sans-serif;background-color:#f4f4f4;color:#333;}
        .email-container {max-width:600px;margin:0 auto;background-color:#ffffff;box-shadow:0 4px 12px rgba(0,0,0,0.1);}
        .header {background:linear-gradient(135deg,#667eea 0%%,#764ba2 100%%);color:white;padding:30px 20px;text-align:center;}
        .header h1 {margin:0;font-size:28px;font-weight:300;}
        .header .subtitle {margin:10px 0 0 0;font-size:16px;opacity:0.9;}
        .content {padding:40px 30px;}
        .content h2 {color:#333;font-size:24px;margin-bottom:20px;font-weight:400;}
        .content p {line-height:1.6;margin-bottom:16px;color:#555;}
        .info-box {background-color:#f8f9fa;border-left:4px solid #667eea;padding:20px;margin:20px 0;border-radius:4px;}
        .info-table {width:100%%;border-collapse:collapse;margin:20px 0;}
        .info-table th,.info-table td {padding:12px;text-align:left;border-bottom:1px solid #e9ecef;}
        .info-table th {background-color:#f8f9fa;font-weight:600;color:#495057;width:30%%;}
        .warning-box {background-color:#fff3cd;border:1px solid #ffeaa7;border-radius:4px;padding:15px;margin:20px 0;color:#856404;}
        .success-box {background-color:#d4edda;border:1px solid #c3e6cb;border-radius:4px;padding:15px;margin:20px 0;color:#155724;}
        .code-block {text-align:center;margin:30px 0;}
        .code-value {display:inline-block;background:linear-gradient(135deg,#667eea 0%%,#764ba2 100%%);padding:20px 40px;border-radius:8px;font-size:32px;font-weight:bold;color:#ffffff;letter-spacing:8px;font-family:'Courier New',monospace;}
        .url-item {background-color:#f8f9fa;border:1px solid #e9ecef;border-radius:6px;padding:15px;margin:10px 0;border-left:4px solid #667eea;}
        .url-item strong {color:#333;font-size:14px;display:block;margin-bottom:8px;}
        .url-code {background-color:#ffffff;border:1px solid #dee2e6;border-radius:4px;padding:10px;margin:5px 0;word-break:break-all;font-family:'Courier New',monospace;font-size:12px;color:#495057;display:block;line-height:1.4;}
        .footer {background-color:#f8f9fa;padding:30px;text-align:center;border-top:1px solid #e9ecef;}
        .footer p {margin:5px 0;color:#6c757d;font-size:14px;}
    </style>
</head>
<body>
    <div class="email-container">
        <div class="header">
            <h1>%s</h1>
            <p class="subtitle">%s</p>
        </div>
        <div class="content">%s</div>
        <div class="footer">
            <p><strong>%s</strong></p>
            <p>%s</p>
            <p style="font-size:12px;color:#999;">此邮件由系统自动发送，请勿直接回复</p>
            <p style="font-size:12px;color:#999;">&copy; %d %s. All rights reserved.</p>
        </div>
    </div>
</body>
</html>`, title, siteName, title, content, siteName, footerText, year, siteName)
}

// 验证码邮件
func buildVerificationCodeEmail(siteName, code string) (string, string) {
	subject := fmt.Sprintf("[%s] 邮箱验证码", siteName)
	content := fmt.Sprintf(`<h2>邮箱验证码</h2>
            <p>您好，您正在进行邮箱验证操作，请使用以下验证码：</p>
            <div class="code-block"><div class="code-value">%s</div></div>
            <div class="info-box">
                <p><strong>使用说明：</strong></p>
                <ul><li>此验证码有效期为 <strong>5 分钟</strong></li>
                <li>验证码仅限本次使用，使用后自动失效</li></ul>
            </div>
            <div class="warning-box">
                <p><strong>安全提示：</strong>请勿将验证码告知他人。如果这不是您本人的操作，请忽略此邮件。</p>
            </div>`, code)
	body := emailBaseTemplate(siteName, subject, content, "完成验证，开启您的专属体验")
	return subject, body
}

// 密码重置验证码邮件
func buildPasswordResetEmail(siteName, username, code string) (string, string) {
	subject := fmt.Sprintf("[%s] 密码重置验证码", siteName)
	content := fmt.Sprintf(`<h2>密码重置验证码</h2>
            <p>亲爱的 <strong>%s</strong>，</p>
            <p>您正在重置账户密码，请使用以下验证码完成重置：</p>
            <div class="code-block"><div class="code-value">%s</div></div>
            <div class="info-box">
                <p><strong>使用说明：</strong></p>
                <ul><li>此验证码有效期为 <strong>5 分钟</strong></li>
                <li>请在密码重置页面输入此验证码和新密码</li>
                <li>验证码仅限本次使用</li></ul>
            </div>
            <div class="warning-box">
                <p><strong>安全提示：</strong>请勿将验证码告知他人。如果这不是您本人的操作，请立即忽略此邮件。</p>
            </div>`, username, code)
	body := emailBaseTemplate(siteName, subject, content, "安全重置您的账户密码")
	return subject, body
}

// 欢迎邮件
func buildWelcomeEmail(siteName, username, loginURL string) (string, string) {
	subject := fmt.Sprintf("[%s] 欢迎加入", siteName)
	content := fmt.Sprintf(`<h2>欢迎加入 %s</h2>
            <p>亲爱的 <strong>%s</strong>，</p>
            <p>感谢您注册成为我们的用户！您的账户已成功创建。</p>
            <div class="success-box">
                <p><strong>账户信息</strong></p>
                <table class="info-table">
                    <tr><th>用户账号</th><td><strong>%s</strong></td></tr>
                    <tr><th>账户状态</th><td style="color:#27ae60;font-weight:bold;">已激活</td></tr>
                </table>
            </div>
            <div class="info-box">
                <p><strong>快速开始：</strong></p>
                <ul><li>选择适合您的订阅套餐</li>
                <li>完成支付后即可获取订阅链接</li>
                <li>将订阅链接导入客户端即可使用</li></ul>
            </div>`, siteName, username, username)
	body := emailBaseTemplate(siteName, subject, content, "开启您的专属网络体验")
	return subject, body
}

// 订单支付成功邮件
func buildOrderPaidEmail(siteName, username, orderNo, planName string, amount float64, paymentTime string) (string, string) {
	subject := fmt.Sprintf("[%s] 订单支付成功", siteName)
	content := fmt.Sprintf(`<h2>订单支付成功</h2>
            <p>亲爱的 <strong>%s</strong>，</p>
            <p>感谢您的购买！您的订单已支付成功，详情如下：</p>
            <div class="success-box">
                <table class="info-table">
                    <tr><th>订单号</th><td><strong>%s</strong></td></tr>
                    <tr><th>套餐名称</th><td>%s</td></tr>
                    <tr><th>支付金额</th><td style="color:#e74c3c;font-weight:bold;font-size:18px;">￥%.2f</td></tr>
                    <tr><th>支付时间</th><td>%s</td></tr>
                    <tr><th>订单状态</th><td style="color:#27ae60;font-weight:bold;">已支付</td></tr>
                </table>
            </div>
            <div class="info-box">
                <p><strong>提示：</strong>您的订阅服务已自动激活，请前往用户中心查看订阅信息。</p>
            </div>`, username, orderNo, planName, amount, paymentTime)
	body := emailBaseTemplate(siteName, subject, content, "感谢您的支持")
	return subject, body
}

// 订阅配置信息邮件
func buildSubscriptionInfoEmail(siteName, username, subURL, expireTime string, deviceLimit int) (string, string) {
	subject := fmt.Sprintf("[%s] 订阅配置信息", siteName)
	deviceStr := "不限"
	if deviceLimit > 0 {
		deviceStr = fmt.Sprintf("%d 台设备", deviceLimit)
	}
	content := fmt.Sprintf(`<h2>您的订阅配置信息</h2>
            <p>亲爱的 <strong>%s</strong>，</p>
            <p>您的订阅配置已生成，请查收以下信息：</p>
            <div class="success-box">
                <table class="info-table">
                    <tr><th>到期时间</th><td style="font-weight:bold;">%s</td></tr>
                    <tr><th>设备限制</th><td style="color:#27ae60;font-weight:bold;">%s</td></tr>
                </table>
            </div>
            <div class="url-item">
                <strong>通用订阅地址</strong>
                <p style="margin:5px 0;color:#666;font-size:12px;">适用于大部分客户端，复制后导入即可使用</p>
                <code class="url-code">%s</code>
            </div>
            <div class="warning-box">
                <p><strong>安全提醒：</strong></p>
                <ul><li>请妥善保管您的订阅地址，切勿分享给他人</li>
                <li>如发现地址泄露，请及时在用户中心重置</li>
                <li>建议定期更换订阅地址以确保安全</li></ul>
            </div>`, username, expireTime, deviceStr, subURL)
	body := emailBaseTemplate(siteName, subject, content, "享受高速稳定的网络服务")
	return subject, body
}

// 订阅重置通知邮件
func buildSubscriptionResetEmail(siteName, username, newSubURL, resetTime string) (string, string) {
	subject := fmt.Sprintf("[%s] 订阅地址已重置", siteName)
	content := fmt.Sprintf(`<h2>订阅地址已重置</h2>
            <p>亲爱的 <strong>%s</strong>，</p>
            <p>您的订阅地址已于 <strong>%s</strong> 成功重置。旧的订阅地址已失效，请使用新地址：</p>
            <div class="url-item">
                <strong>新订阅地址</strong>
                <code class="url-code">%s</code>
            </div>
            <div class="warning-box">
                <p><strong>重要提醒：</strong></p>
                <ul><li>旧的订阅地址已立即失效</li>
                <li>请在所有客户端中更新为新地址</li>
                <li>如非本人操作，请立即联系客服</li></ul>
            </div>`, username, resetTime, newSubURL)
	body := emailBaseTemplate(siteName, subject, content, "保护您的账户安全")
	return subject, body
}

// 到期提醒邮件
func buildExpiryReminderEmail(siteName, username, planName, expireDate string, remainingDays int, isExpired bool) (string, string) {
	var subject, title, statusText, statusColor string
	if isExpired {
		subject = fmt.Sprintf("[%s] 订阅已过期", siteName)
		title = "订阅已过期"
		statusText = "已过期"
		statusColor = "#e74c3c"
	} else {
		subject = fmt.Sprintf("[%s] 订阅即将到期", siteName)
		title = "订阅即将到期"
		statusText = fmt.Sprintf("%d 天后到期", remainingDays)
		statusColor = "#ffc107"
	}
	content := fmt.Sprintf(`<h2>%s</h2>
            <p>亲爱的 <strong>%s</strong>，</p>
            <div class="info-box">
                <table class="info-table">
                    <tr><th>套餐名称</th><td><strong>%s</strong></td></tr>
                    <tr><th>到期时间</th><td>%s</td></tr>
                    <tr><th>状态</th><td style="color:%s;font-weight:bold;">%s</td></tr>
                </table>
            </div>`, title, username, planName, expireDate, statusColor, statusText)
	if isExpired {
		content += `<div class="warning-box">
                <p><strong>您的订阅已过期</strong>，服务已暂停。请尽快续费以恢复服务。</p>
            </div>`
	} else {
		content += fmt.Sprintf(`<div class="warning-box">
                <p><strong>温馨提醒：</strong>您的订阅将在 <strong>%d 天</strong>后到期，请及时续费以避免服务中断。</p>
            </div>`, remainingDays)
	}
	body := emailBaseTemplate(siteName, subject, content, "感谢您的支持")
	return subject, body
}

// 密码修改通知邮件
func buildPasswordChangedEmail(siteName, username, changeTime string) (string, string) {
	subject := fmt.Sprintf("[%s] 密码修改成功", siteName)
	content := fmt.Sprintf(`<h2>密码修改成功</h2>
            <p>亲爱的 <strong>%s</strong>，</p>
            <p>您的账户密码已于 <strong>%s</strong> 成功修改。</p>
            <div class="success-box">
                <p>如果这是您本人的操作，无需进行任何处理。</p>
            </div>
            <div class="warning-box">
                <p><strong>安全提示：</strong>如果这不是您本人的操作，请立即联系客服处理。</p>
            </div>`, username, changeTime)
	body := emailBaseTemplate(siteName, subject, content, "保护您的账户安全")
	return subject, body
}
