package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ========== 用户信息 ==========

func getUserInfo(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var u User
	err := db.QueryRow(`SELECT id, email, COALESCE(name,''), COALESCE(avatar,''), balance, commission_rate, commission_balance, COALESCE(telegram_id,''), COALESCE(invite_code,''), is_admin, status, created_at FROM users WHERE id=?`, claims.UserID).Scan(
		&u.ID, &u.Email, &u.Name, &u.Avatar, &u.Balance, &u.CommissionRate, &u.CommissionBalance, &u.TelegramID, &u.InviteCode, &u.IsAdmin, &u.Status, &u.CreatedAt)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取用户信息失败"})
		return
	}
	c.JSON(200, Response{Code: 0, Data: u})
}

func updateUserInfo(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var req struct {
		Name   string `json:"name"`
		Avatar string `json:"avatar"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	_, err := db.Exec(`UPDATE users SET name=?, avatar=?, updated_at=? WHERE id=?`, req.Name, req.Avatar, nowStr(), claims.UserID)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "更新失败"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: "更新成功"})
}

func changePassword(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	var hash string
	db.QueryRow(`SELECT password FROM users WHERE id=?`, claims.UserID).Scan(&hash)
	if !checkPassword(req.OldPassword, hash) {
		c.JSON(400, Response{Code: 400, Message: "旧密码错误"})
		return
	}
	newHash, _ := hashPassword(req.NewPassword)
	db.Exec(`UPDATE users SET password=?, updated_at=? WHERE id=?`, newHash, nowStr(), claims.UserID)

	// 异步发送密码修改通知
	go func() {
		if !isEmailNotifyEnabled("email_notify_password_changed") {
			return
		}
		var email, name string
		db.QueryRow(`SELECT email, COALESCE(name, email) FROM users WHERE id=?`, claims.UserID).Scan(&email, &name)
		sn := getConfigValue("site_name")
		if sn == "" {
			sn = "肯の机"
		}
		subj, body := buildPasswordChangedEmail(sn, name, nowStr())
		queueEmail(email, subj, body, "password_changed")
	}()

	c.JSON(200, Response{Code: 0, Message: "密码修改成功"})
}

func handleLogout(c *gin.Context) {
	c.JSON(200, Response{Code: 0, Message: "登出成功"})
}

func updateNotifySettings(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var req NotifySettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	db.Exec(`UPDATE users SET telegram_id=?, updated_at=? WHERE id=?`, req.TelegramID, nowStr(), claims.UserID)
	c.JSON(200, Response{Code: 0, Message: "设置已更新"})
}

// ========== 订阅 ==========

func getSubscribe(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var info SubscribeInfo
	var planName sql.NullString
	err := db.QueryRow(`SELECT up.id, up.plan_id, COALESCE(p.name,''), up.device_limit, up.current_devices, up.expired_at, up.status
		FROM user_plans up LEFT JOIN plans p ON up.plan_id=p.id
		WHERE up.user_id=? AND up.status='active' ORDER BY up.id DESC LIMIT 1`, claims.UserID).Scan(
		&info.ID, &info.PlanID, &planName, &info.DeviceLimit, &info.CurrentDevices, &info.ExpiredAt, &info.Status)
	if err != nil {
		c.JSON(200, Response{Code: 0, Data: nil})
		return
	}
	if planName.Valid {
		info.PlanName = planName.String
	}
	// 获取订阅 token
	var token sql.NullString
	db.QueryRow(`SELECT subscribe_token FROM users WHERE id=?`, claims.UserID).Scan(&token)
	if token.Valid {
		info.SubscribeToken = token.String
	}
	c.JSON(200, Response{Code: 0, Data: info})
}

func getSubscribeURL(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var token sql.NullString
	db.QueryRow(`SELECT subscribe_token FROM users WHERE id=?`, claims.UserID).Scan(&token)
	if !token.Valid || token.String == "" {
		t := generateSubscribeToken()
		db.Exec(`UPDATE users SET subscribe_token=? WHERE id=?`, t, claims.UserID)
		token.String = t
	}
	var siteURL string
	db.QueryRow(`SELECT value FROM system_config WHERE key='site_url'`).Scan(&siteURL)
	if siteURL == "" {
		siteURL = "https://kendeji.io"
	}
	c.JSON(200, Response{Code: 0, Data: map[string]string{"url": siteURL + "/sub/" + token.String}})
}

func resetSubscribeToken(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	t := generateSubscribeToken()
	db.Exec(`UPDATE users SET subscribe_token=?, updated_at=? WHERE id=?`, t, nowStr(), claims.UserID)

	// 异步发送订阅重置通知
	go func() {
		if !isEmailNotifyEnabled("email_notify_subscription_reset") {
			return
		}
		var email, name string
		db.QueryRow(`SELECT email, COALESCE(name, email) FROM users WHERE id=?`, claims.UserID).Scan(&email, &name)
		sn := getConfigValue("site_name")
		if sn == "" {
			sn = "肯の机"
		}
		siteURL := getConfigValue("site_url")
		if siteURL == "" {
			siteURL = "https://kendeji.io"
		}
		newURL := siteURL + "/sub/" + t
		subj, body := buildSubscriptionResetEmail(sn, name, newURL, nowStr())
		queueEmail(email, subj, body, "subscription_reset")
	}()

	c.JSON(200, Response{Code: 0, Message: "订阅链接已重置", Data: map[string]string{"token": t}})
}

// ========== 服务器 ==========

func getServers(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	// 检查用户是否有有效订阅
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM user_plans WHERE user_id=? AND status='active' AND expired_at>?`, claims.UserID, nowStr()).Scan(&count)
	if count == 0 {
		c.JSON(200, Response{Code: 0, Data: []Server{}})
		return
	}
	rows, err := db.Query(`SELECT id, name, host, port, method, protocol, COALESCE(obfs,''), COALESCE(obfs_param,''), COALESCE("group",''), COALESCE(country,''), COALESCE(city,''), status FROM servers WHERE status='online' ORDER BY sort ASC, id ASC`)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取服务器失败"})
		return
	}
	defer rows.Close()
	var servers []Server
	for rows.Next() {
		var s Server
		rows.Scan(&s.ID, &s.Name, &s.Host, &s.Port, &s.Method, &s.Protocol, &s.Obfs, &s.ObfsParam, &s.Group, &s.Country, &s.City, &s.Status)
		servers = append(servers, s)
	}
	if servers == nil {
		servers = []Server{}
	}
	c.JSON(200, Response{Code: 0, Data: servers})
}


// ========== 套餐与购买 ==========

func getActivePaymentMethods(c *gin.Context) {
	rows, err := db.Query(`SELECT id, name, type, COALESCE(icon,''), sort FROM payment_configs WHERE status='active' ORDER BY sort ASC`)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取支付方式失败"})
		return
	}
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, sort int
		var name, typ, icon string
		rows.Scan(&id, &name, &typ, &icon, &sort)
		list = append(list, map[string]interface{}{
			"id": id, "name": name, "type": typ, "icon": icon, "sort": sort,
		})
	}
	if list == nil {
		list = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: list})
}

func getPlans(c *gin.Context) {
	rows, err := db.Query(`SELECT id, name, COALESCE(description,''), price, cycle, device_limit, COALESCE(features,'[]'), sort, status FROM plans WHERE status='active' ORDER BY sort ASC`)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取套餐失败"})
		return
	}
	defer rows.Close()
	var plans []map[string]interface{}
	for rows.Next() {
		var id, sort, deviceLimit int
		var name, desc, cycle, featuresJSON, status string
		var price float64
		rows.Scan(&id, &name, &desc, &price, &cycle, &deviceLimit, &featuresJSON, &sort, &status)
		plans = append(plans, map[string]interface{}{
			"id": id, "name": name, "description": desc, "price": price,
			"cycle": cycle, "device_limit": deviceLimit, "features": parseJSONArray(featuresJSON),
			"sort": sort, "status": status,
		})
	}
	if plans == nil {
		plans = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: plans})
}

func buyPlan(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var req BuyPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	// 查询套餐
	var plan Plan
	var featuresJSON string
	err := db.QueryRow(`SELECT id, name, price, cycle, device_limit, COALESCE(features,'[]') FROM plans WHERE id=? AND status='active'`, req.PlanID).Scan(
		&plan.ID, &plan.Name, &plan.Price, &plan.Cycle, &plan.DeviceLimit, &featuresJSON)
	if err != nil {
		c.JSON(400, Response{Code: 400, Message: "套餐不存在"})
		return
	}

	// 计算价格（支持 duration 倍数和折扣）
	duration := req.Duration
	if duration <= 0 {
		duration = 1
	}
	totalPrice := plan.Price * float64(duration)
	// 折扣：3个月95折，6个月9折，12个月8折
	switch duration {
	case 3:
		totalPrice *= 0.95
	case 6:
		totalPrice *= 0.9
	case 12:
		totalPrice *= 0.8
	}
	totalPrice = math.Round(totalPrice*100) / 100

	paymentMethod := req.PaymentMethod
	if paymentMethod == "" {
		paymentMethod = "balance"
	}

	// 创建订单
	orderNo := generateOrderNo()
	now := nowStr()
	_, err = db.Exec(`INSERT INTO orders (order_no, user_id, plan_id, amount, duration, payment_method, status, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		orderNo, claims.UserID, plan.ID, totalPrice, duration, paymentMethod, "pending", now, now)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建订单失败"})
		return
	}

	// 余额支付：直接扣款并完成订单
	if paymentMethod == "balance" {
		var balance float64
		db.QueryRow(`SELECT balance FROM users WHERE id=?`, claims.UserID).Scan(&balance)
		if balance < totalPrice {
			// 余额不足，订单保持 pending，提示充值
			c.JSON(200, Response{Code: 0, Data: map[string]interface{}{
				"order_no": orderNo, "amount": totalPrice, "plan_name": plan.Name,
				"status": "pending", "message": "余额不足，请先充值或选择其他支付方式",
			}})
			return
		}
		// 开始事务扣款
		tx, txErr := db.Begin()
		if txErr != nil {
			c.JSON(500, Response{Code: 500, Message: "服务器错误"})
			return
		}
		// 扣余额
		if _, txErr = tx.Exec(`UPDATE users SET balance=balance-?, updated_at=? WHERE id=? AND balance>=?`, totalPrice, now, claims.UserID, totalPrice); txErr != nil {
			tx.Rollback()
			c.JSON(500, Response{Code: 500, Message: "扣款失败"})
			return
		}
		// 记录余额日志
		tx.Exec(`INSERT INTO balance_logs (user_id, amount, type, description, created_at) VALUES (?,?,'purchase',?,?)`,
			claims.UserID, -totalPrice, fmt.Sprintf("购买套餐: %s", plan.Name), now)
		// 更新订单状态
		tx.Exec(`UPDATE orders SET status='paid', paid_at=?, updated_at=? WHERE order_no=?`, now, now, orderNo)
		// 计算过期时间（基于 duration 月数）
		expiredAt := time.Now().AddDate(0, duration, 0).Format("2006-01-02 15:04:05")
		// 创建用户订阅
		tx.Exec(`INSERT INTO user_plans (user_id, plan_id, device_limit, expired_at, status, created_at, updated_at) VALUES (?,?,?,?,'active',?,?)`,
			claims.UserID, plan.ID, plan.DeviceLimit, expiredAt, now, now)
		// 处理邀请佣金
		var invitedBy sql.NullInt64
		var commRate float64
		db.QueryRow(`SELECT invited_by, commission_rate FROM users WHERE id=?`, claims.UserID).Scan(&invitedBy, &commRate)
		if invitedBy.Valid && commRate > 0 {
			commission := totalPrice * commRate
			tx.Exec(`UPDATE users SET commission_balance=commission_balance+? WHERE id=?`, commission, invitedBy.Int64)
			tx.Exec(`INSERT INTO balance_logs (user_id, amount, type, description, created_at) VALUES (?,?,'commission','推广佣金',?)`, invitedBy.Int64, commission, now)
		}
		if txErr = tx.Commit(); txErr != nil {
			c.JSON(500, Response{Code: 500, Message: "支付失败"})
			return
		}
		c.JSON(200, Response{Code: 0, Data: map[string]interface{}{
			"order_no": orderNo, "amount": totalPrice, "plan_name": plan.Name,
			"status": "paid", "message": "余额支付成功",
		}})
		return
	}

	// 第三方支付：查询支付配置，生成支付链接
	var payConfig string
	var payType string
	err = db.QueryRow(`SELECT type, COALESCE(config,'{}') FROM payment_configs WHERE type=? AND status='active'`, paymentMethod).Scan(&payType, &payConfig)
	if err != nil {
		c.JSON(200, Response{Code: 0, Data: map[string]interface{}{
			"order_no": orderNo, "amount": totalPrice, "plan_name": plan.Name,
			"status": "pending",
		}})
		return
	}

	// 生成支付信息（根据支付类型返回不同数据）
	paymentData := map[string]interface{}{
		"order_no":  orderNo,
		"amount":    totalPrice,
		"plan_name": plan.Name,
		"status":    "pending",
		"pay_type":  payType, // 告诉前端支付类型，用于区分跳转/扫码
	}

	// 解析支付配置生成支付URL
	payURL := generatePaymentURL(payType, payConfig, orderNo, totalPrice)
	if payURL != "" {
		paymentData["pay_url"] = payURL
		paymentData["qr_code"] = payURL // 所有第三方支付都返回二维码URL
	}

	c.JSON(200, Response{Code: 0, Data: paymentData})
}

func getOrders(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	page, pageSize, offset := getPagination(c)
	var total int
	db.QueryRow(`SELECT COUNT(*) FROM orders WHERE user_id=?`, claims.UserID).Scan(&total)

	rows, err := db.Query(`SELECT o.id, o.order_no, o.plan_id, COALESCE(p.name,'已删除套餐'), o.amount, COALESCE(o.payment_method,''), o.status, COALESCE(o.paid_at,''), o.created_at
		FROM orders o LEFT JOIN plans p ON o.plan_id=p.id
		WHERE o.user_id=? ORDER BY o.id DESC LIMIT ? OFFSET ?`, claims.UserID, pageSize, offset)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "获取订单失败"})
		return
	}
	defer rows.Close()
	var orders []OrderDetail
	for rows.Next() {
		var o OrderDetail
		rows.Scan(&o.ID, &o.OrderNo, &o.PlanID, &o.PlanName, &o.Amount, &o.PaymentMethod, &o.Status, &o.PaidAt, &o.CreatedAt)
		orders = append(orders, o)
	}
	if orders == nil {
		orders = []OrderDetail{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: orders, Total: total, Page: page, PageSize: pageSize})
}

func getOrderDetail(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	id := c.Param("id")
	var o OrderDetail
	// Support lookup by order_no or numeric id
	err := db.QueryRow(`SELECT o.id, o.order_no, o.plan_id, COALESCE(p.name,'已删除套餐'), o.amount, COALESCE(o.payment_method,''), o.status, COALESCE(o.paid_at,''), o.created_at
		FROM orders o LEFT JOIN plans p ON o.plan_id=p.id
		WHERE (o.id=? OR o.order_no=?) AND o.user_id=?`, id, id, claims.UserID).Scan(
		&o.ID, &o.OrderNo, &o.PlanID, &o.PlanName, &o.Amount, &o.PaymentMethod, &o.Status, &o.PaidAt, &o.CreatedAt)
	if err != nil {
		c.JSON(404, Response{Code: 404, Message: "订单不存在"})
		return
	}
	c.JSON(200, Response{Code: 0, Data: o})
}

// ========== 钱包 ==========

func getWalletInfo(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var balance, commBalance float64
	db.QueryRow(`SELECT balance, commission_balance FROM users WHERE id=?`, claims.UserID).Scan(&balance, &commBalance)
	c.JSON(200, Response{Code: 0, Data: map[string]interface{}{
		"balance": balance, "commission_balance": commBalance,
	}})
}

func rechargeWallet(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Amount <= 0 {
		c.JSON(400, Response{Code: 400, Message: "金额无效"})
		return
	}
	orderNo := generateOrderNo()
	now := nowStr()
	db.Exec(`INSERT INTO orders (order_no, user_id, amount, status, payment_method, created_at, updated_at) VALUES (?,?,?,'pending','balance',?,?)`,
		orderNo, claims.UserID, req.Amount, now, now)
	c.JSON(200, Response{Code: 0, Data: map[string]interface{}{"order_no": orderNo, "amount": req.Amount}})
}

func withdrawCommission(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Amount <= 0 {
		c.JSON(400, Response{Code: 400, Message: "金额无效"})
		return
	}
	var commBalance float64
	db.QueryRow(`SELECT commission_balance FROM users WHERE id=?`, claims.UserID).Scan(&commBalance)
	if req.Amount > commBalance {
		c.JSON(400, Response{Code: 400, Message: "佣金余额不足"})
		return
	}
	now := nowStr()
	tx, err := db.Begin()
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "服务器错误"})
		return
	}
	if _, err = tx.Exec(`UPDATE users SET commission_balance=commission_balance-?, balance=balance+?, updated_at=? WHERE id=?`, req.Amount, req.Amount, now, claims.UserID); err != nil {
		tx.Rollback()
		c.JSON(500, Response{Code: 500, Message: "提现失败"})
		return
	}
	tx.Exec(`INSERT INTO balance_logs (user_id, amount, type, description, created_at) VALUES (?,?,'commission_withdraw','佣金提现到余额',?)`, claims.UserID, req.Amount, now)
	if err = tx.Commit(); err != nil {
		c.JSON(500, Response{Code: 500, Message: "提现失败"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: fmt.Sprintf("成功提现 %.2f 到余额", req.Amount)})
}

func getBalanceLogs(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	page, pageSize, offset := getPagination(c)
	var total int
	db.QueryRow(`SELECT COUNT(*) FROM balance_logs WHERE user_id=?`, claims.UserID).Scan(&total)
	rows, _ := db.Query(`SELECT id, amount, type, COALESCE(description,''), created_at FROM balance_logs WHERE user_id=? ORDER BY id DESC LIMIT ? OFFSET ?`, claims.UserID, pageSize, offset)
	defer rows.Close()
	var logs []BalanceLog
	for rows.Next() {
		var l BalanceLog
		rows.Scan(&l.ID, &l.Amount, &l.Type, &l.Description, &l.CreatedAt)
		l.UserID = claims.UserID
		logs = append(logs, l)
	}
	if logs == nil {
		logs = []BalanceLog{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: logs, Total: total, Page: page, PageSize: pageSize})
}

// ========== 推介 ==========

func getAffiliateInfo(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var inviteCode string
	var commRate, commBalance float64
	db.QueryRow(`SELECT COALESCE(invite_code,''), commission_rate, commission_balance FROM users WHERE id=?`, claims.UserID).Scan(&inviteCode, &commRate, &commBalance)
	if inviteCode == "" {
		inviteCode = generateInviteCode()
		db.Exec(`UPDATE users SET invite_code=? WHERE id=?`, inviteCode, claims.UserID)
	}
	var totalInvited int
	db.QueryRow(`SELECT COUNT(*) FROM invite_records WHERE inviter_id=?`, claims.UserID).Scan(&totalInvited)
	var totalCommission float64
	db.QueryRow(`SELECT COALESCE(SUM(commission_amount),0) FROM invite_records WHERE inviter_id=? AND status='paid'`, claims.UserID).Scan(&totalCommission)

	var siteURL string
	db.QueryRow(`SELECT value FROM system_config WHERE key='site_url'`).Scan(&siteURL)

	c.JSON(200, Response{Code: 0, Data: map[string]interface{}{
		"invite_code": inviteCode, "invite_url": siteURL + "/#/auth?invite=" + inviteCode,
		"commission_rate": commRate, "commission_balance": commBalance,
		"total_invited": totalInvited, "total_commission": totalCommission,
	}})
}

func getAffiliateRecords(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	page, pageSize, offset := getPagination(c)
	var total int
	db.QueryRow(`SELECT COUNT(*) FROM invite_records WHERE inviter_id=?`, claims.UserID).Scan(&total)
	rows, _ := db.Query(`SELECT ir.id, ir.invitee_id, COALESCE(u.email,''), ir.commission_amount, ir.status, ir.created_at
		FROM invite_records ir LEFT JOIN users u ON ir.invitee_id=u.id
		WHERE ir.inviter_id=? ORDER BY ir.id DESC LIMIT ? OFFSET ?`, claims.UserID, pageSize, offset)
	defer rows.Close()
	var records []AffiliateItem
	for rows.Next() {
		var r AffiliateItem
		rows.Scan(&r.ID, &r.InviteeID, &r.InviteeEmail, &r.Commission, &r.Status, &r.CreatedAt)
		records = append(records, r)
	}
	if records == nil {
		records = []AffiliateItem{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: records, Total: total, Page: page, PageSize: pageSize})
}

// ========== 工单 ==========

func getTickets(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	page, pageSize, offset := getPagination(c)
	var total int
	db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE user_id=?`, claims.UserID).Scan(&total)
	rows, _ := db.Query(`SELECT id, subject, status, created_at, updated_at FROM tickets WHERE user_id=? ORDER BY id DESC LIMIT ? OFFSET ?`, claims.UserID, pageSize, offset)
	defer rows.Close()
	var tickets []Ticket
	for rows.Next() {
		var t Ticket
		rows.Scan(&t.ID, &t.Subject, &t.Status, &t.CreatedAt, &t.UpdatedAt)
		t.UserID = claims.UserID
		tickets = append(tickets, t)
	}
	if tickets == nil {
		tickets = []Ticket{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: tickets, Total: total, Page: page, PageSize: pageSize})
}

func createTicket(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	var req CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	res, err := db.Exec(`INSERT INTO tickets (user_id, subject, status, created_at, updated_at) VALUES (?,?,'open',?,?)`, claims.UserID, req.Subject, now, now)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建工单失败"})
		return
	}
	ticketID, _ := res.LastInsertId()
	if req.Content != "" {
		db.Exec(`INSERT INTO ticket_messages (ticket_id, user_id, content, is_admin, created_at) VALUES (?,?,?,0,?)`, ticketID, claims.UserID, req.Content, now)
	}
	c.JSON(200, Response{Code: 0, Message: "工单已创建", Data: map[string]interface{}{"id": ticketID}})
}

func getTicketDetail(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	id := c.Param("id")
	var t TicketDetail
	err := db.QueryRow(`SELECT id, subject, status, created_at, updated_at FROM tickets WHERE id=? AND user_id=?`, id, claims.UserID).Scan(
		&t.ID, &t.Subject, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		c.JSON(404, Response{Code: 404, Message: "工单不存在"})
		return
	}
	rows, _ := db.Query(`SELECT tm.id, tm.content, tm.is_admin, tm.created_at, COALESCE(u.name, u.email) FROM ticket_messages tm LEFT JOIN users u ON tm.user_id=u.id WHERE tm.ticket_id=? ORDER BY tm.id ASC`, id)
	defer rows.Close()
	for rows.Next() {
		var m struct {
			ID        int    `json:"id"`
			Content   string `json:"content"`
			IsAdmin   bool   `json:"is_admin"`
			CreatedAt string `json:"created_at"`
			Sender    string `json:"sender"`
		}
		rows.Scan(&m.ID, &m.Content, &m.IsAdmin, &m.CreatedAt, &m.Sender)
		t.Messages = append(t.Messages, m)
	}
	c.JSON(200, Response{Code: 0, Data: t})
}

func sendTicketMessage(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	id := c.Param("id")
	var req TicketMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	// 验证工单属于该用户
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE id=? AND user_id=?`, id, claims.UserID).Scan(&count)
	if count == 0 {
		c.JSON(404, Response{Code: 404, Message: "工单不存在"})
		return
	}
	now := nowStr()
	db.Exec(`INSERT INTO ticket_messages (ticket_id, user_id, content, is_admin, created_at) VALUES (?,?,?,0,?)`, id, claims.UserID, req.Content, now)
	db.Exec(`UPDATE tickets SET status='open', updated_at=? WHERE id=?`, now, id)
	c.JSON(200, Response{Code: 0, Message: "消息已发送"})
}

func closeTicket(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	id := c.Param("id")
	now := nowStr()
	res, _ := db.Exec(`UPDATE tickets SET status='closed', updated_at=? WHERE id=? AND user_id=?`, now, id, claims.UserID)
	if n, _ := res.RowsAffected(); n == 0 {
		c.JSON(404, Response{Code: 404, Message: "工单不存在"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: "工单已关闭"})
}

// ========== 公共接口 ==========

func getSystemConfig(c *gin.Context) {
	rows, _ := db.Query(`SELECT key, value FROM system_config`)
	defer rows.Close()
	config := make(map[string]string)
	for rows.Next() {
		var k, v string
		rows.Scan(&k, &v)
		config[k] = v
	}
	c.JSON(200, Response{Code: 0, Data: config})
}

func getPublicAnnouncements(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, title, COALESCE(content,''), sort, created_at FROM announcements WHERE status='published' ORDER BY sort ASC, id DESC`)
	defer rows.Close()
	var list []Announcement
	for rows.Next() {
		var a Announcement
		rows.Scan(&a.ID, &a.Title, &a.Content, &a.Sort, &a.CreatedAt)
		a.Status = "active"
		list = append(list, a)
	}
	if list == nil {
		list = []Announcement{}
	}
	c.JSON(200, Response{Code: 0, Data: list})
}

func getPublicDocuments(c *gin.Context) {
	category := c.Query("category")
	var rows *sql.Rows
	if category != "" {
		rows, _ = db.Query(`SELECT id, title, COALESCE(content,''), COALESCE(category,''), sort, created_at FROM documents WHERE status='published' AND category=? ORDER BY sort ASC`, category)
	} else {
		rows, _ = db.Query(`SELECT id, title, COALESCE(content,''), COALESCE(category,''), sort, created_at FROM documents WHERE status='published' ORDER BY sort ASC`)
	}
	defer rows.Close()
	var list []Document
	for rows.Next() {
		var d Document
		rows.Scan(&d.ID, &d.Title, &d.Content, &d.Category, &d.Sort, &d.CreatedAt)
		d.Status = "active"
		list = append(list, d)
	}
	if list == nil {
		list = []Document{}
	}
	c.JSON(200, Response{Code: 0, Data: list})
}

func getDocumentDetail(c *gin.Context) {
	id := c.Param("id")
	var d Document
	err := db.QueryRow(`SELECT id, title, COALESCE(content,''), COALESCE(category,''), sort, created_at FROM documents WHERE id=? AND status='published'`, id).Scan(
		&d.ID, &d.Title, &d.Content, &d.Category, &d.Sort, &d.CreatedAt)
	if err != nil {
		c.JSON(404, Response{Code: 404, Message: "文档不存在"})
		return
	}
	c.JSON(200, Response{Code: 0, Data: d})
}

func getTos(c *gin.Context) {
	var content string
	db.QueryRow(`SELECT value FROM system_config WHERE key='tos_content'`).Scan(&content)
	c.JSON(200, Response{Code: 0, Data: map[string]string{"content": content}})
}

func getPrivacy(c *gin.Context) {
	var content string
	db.QueryRow(`SELECT value FROM system_config WHERE key='privacy_content'`).Scan(&content)
	c.JSON(200, Response{Code: 0, Data: map[string]string{"content": content}})
}

// ========== 支付回调 ==========

func paymentCallback(c *gin.Context) {
	// 支持 GET 和 POST 两种回调格式
	var orderNo, tradeNo, tradeStatus, sign, signType string
	var callbackParams map[string]string

	if c.Request.Method == "GET" {
		// GET 回调（易支付/支付宝同步回调）
		orderNo = c.Query("out_trade_no")
		tradeNo = c.Query("trade_no")
		tradeStatus = c.Query("trade_status")
		sign = c.Query("sign")
		signType = c.Query("sign_type")
		// 收集所有参数用于验签
		callbackParams = make(map[string]string)
		for k, v := range c.Request.URL.Query() {
			if len(v) > 0 {
				callbackParams[k] = v[0]
			}
		}
	} else {
		// POST 回调（JSON 或 form-urlencoded）
		contentType := c.GetHeader("Content-Type")
		callbackParams = make(map[string]string)
		if strings.Contains(contentType, "application/json") {
			var body map[string]interface{}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.String(400, "fail")
				return
			}
			for k, v := range body {
				callbackParams[k] = fmt.Sprintf("%v", v)
			}
			orderNo = callbackParams["out_trade_no"]
			tradeNo = callbackParams["trade_no"]
			tradeStatus = callbackParams["trade_status"]
			sign = callbackParams["sign"]
			signType = callbackParams["sign_type"]
		} else {
			// form-urlencoded
			c.Request.ParseForm()
			for k, v := range c.Request.PostForm {
				if len(v) > 0 {
					callbackParams[k] = v[0]
				}
			}
			orderNo = c.PostForm("out_trade_no")
			tradeNo = c.PostForm("trade_no")
			tradeStatus = c.PostForm("trade_status")
			sign = c.PostForm("sign")
			signType = c.PostForm("sign_type")
		}
	}

	// 兼容旧格式（JSON body 中的 order_no / status）
	if orderNo == "" {
		orderNo = callbackParams["order_no"]
	}
	if tradeStatus == "" {
		tradeStatus = callbackParams["status"]
	}
	_ = signType

	if orderNo == "" {
		c.String(400, "fail")
		return
	}

	// 查询订单
	var orderID, userID, planID, duration int
	var amount float64
	var paymentMethod string
	err := db.QueryRow(`SELECT id, user_id, COALESCE(plan_id,0), amount, COALESCE(duration,1), COALESCE(payment_method,'') FROM orders WHERE order_no=? AND status='pending'`,
		orderNo).Scan(&orderID, &userID, &planID, &amount, &duration, &paymentMethod)
	if err != nil {
		// 订单不存在或已处理，返回成功避免重复回调
		c.String(200, "success")
		return
	}

	// 签名验证（必须验证，防止伪造回调）
	if paymentMethod != "" && paymentMethod != "balance" {
		var payConfig string
		configErr := db.QueryRow(`SELECT COALESCE(config,'{}') FROM payment_configs WHERE type=? AND status='active'`, paymentMethod).Scan(&payConfig)
		if configErr == nil {
			var config map[string]interface{}
			if json.Unmarshal([]byte(payConfig), &config) == nil {
				key, _ := config["key"].(string)
				if key != "" {
					// 有key配置时必须验签，sign为空也拒绝
					if sign == "" || !verifyPaySign(callbackParams, key) {
						c.String(400, "sign error")
						return
					}
				}
			}
		} else {
			// 找不到支付配置，拒绝回调
			c.String(400, "invalid payment method")
			return
		}
	}

	// 判断支付状态
	if tradeStatus != "TRADE_SUCCESS" && tradeStatus != "paid" && tradeStatus != "1" {
		c.String(200, "success")
		return
	}

	now := nowStr()
	// 预读只读数据（事务外）
	var deviceLimit int
	if planID > 0 {
		db.QueryRow(`SELECT device_limit FROM plans WHERE id=?`, planID).Scan(&deviceLimit)
	}
	var invitedBy sql.NullInt64
	var commRate float64
	db.QueryRow(`SELECT invited_by, commission_rate FROM users WHERE id=?`, userID).Scan(&invitedBy, &commRate)

	tx, err := db.Begin()
	if err != nil {
		c.String(500, "fail")
		return
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 更新订单状态
	if _, err = tx.Exec(`UPDATE orders SET status='paid', paid_at=?, updated_at=? WHERE id=?`, now, now, orderID); err != nil {
		c.String(500, "fail")
		return
	}
	// 保存第三方交易号
	if tradeNo != "" {
		tx.Exec(`UPDATE orders SET trade_no=?, updated_at=? WHERE id=?`, tradeNo, now, orderID)
	}

	if planID > 0 {
		// 根据 duration 计算过期时间
		if duration <= 0 {
			duration = 1
		}
		expiredAt := time.Now().AddDate(0, duration, 0).Format("2006-01-02 15:04:05")
		if _, err = tx.Exec(`INSERT INTO user_plans (user_id, plan_id, device_limit, expired_at, status, created_at, updated_at) VALUES (?,?,?,?,'active',?,?)`,
			userID, planID, deviceLimit, expiredAt, now, now); err != nil {
			c.String(500, "fail")
			return
		}
	} else {
		// 充值订单：加余额
		tx.Exec(`UPDATE users SET balance=balance+?, updated_at=? WHERE id=?`, amount, now, userID)
		tx.Exec(`INSERT INTO balance_logs (user_id, amount, type, description, created_at) VALUES (?,?,'recharge','充值',?)`, userID, amount, now)
	}

	// 处理邀请佣金
	if invitedBy.Valid && commRate > 0 {
		commission := amount * commRate
		tx.Exec(`UPDATE users SET commission_balance=commission_balance+? WHERE id=?`, commission, invitedBy.Int64)
		tx.Exec(`INSERT INTO balance_logs (user_id, amount, type, description, created_at) VALUES (?,?,'commission','推广佣金',?)`, invitedBy.Int64, commission, now)
	}
	err = tx.Commit()

	// 异步发送支付成功和订阅信息邮件
	if err == nil && planID > 0 {
		go func(uid, pid int, oNo string, amt float64, payTime string) {
			var email, name, planName, subToken, expAt string
			db.QueryRow(`SELECT email, COALESCE(name, email) FROM users WHERE id=?`, uid).Scan(&email, &name)
			db.QueryRow(`SELECT name FROM plans WHERE id=?`, pid).Scan(&planName)
			sn := getConfigValue("site_name")
			if sn == "" {
				sn = "肯の机"
			}
			siteURL := getConfigValue("site_url")
			if siteURL == "" {
				siteURL = "https://kendeji.io"
			}
			if isEmailNotifyEnabled("email_notify_order_paid") {
				subj, body := buildOrderPaidEmail(sn, name, oNo, planName, amt, payTime)
				queueEmail(email, subj, body, "order_paid")
			}
			if isEmailNotifyEnabled("email_notify_subscription_info") {
				db.QueryRow(`SELECT subscribe_token FROM users WHERE id=?`, uid).Scan(&subToken)
				db.QueryRow(`SELECT expired_at FROM user_plans WHERE user_id=? AND status='active' ORDER BY id DESC LIMIT 1`, uid).Scan(&expAt)
				var dl int
				db.QueryRow(`SELECT device_limit FROM user_plans WHERE user_id=? AND status='active' ORDER BY id DESC LIMIT 1`, uid).Scan(&dl)
				subURL := siteURL + "/sub/" + subToken
				subj, body := buildSubscriptionInfoEmail(sn, name, subURL, expAt, dl)
				queueEmail(email, subj, body, "subscription_info")
			}
		}(userID, planID, orderNo, amount, now)
	}
	c.String(200, "success")
}

// handleSubscription 已移至 handlers_subscription.go

