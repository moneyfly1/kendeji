package main

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
)

// POST /v1/auth/login
func handleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "请输入正确的邮箱和密码")
		return
	}

	var user User
	var passwordHash string
	var invitedBy sql.NullInt64
	var subToken sql.NullString
	err := db.QueryRow(`SELECT id, email, password, name, avatar, balance, commission_rate,
		commission_balance, telegram_id, invite_code, invited_by, is_admin, status, subscribe_token, created_at
		FROM users WHERE email = ?`, req.Email).Scan(
		&user.ID, &user.Email, &passwordHash, &user.Name, &user.Avatar, &user.Balance,
		&user.CommissionRate, &user.CommissionBalance, &user.TelegramID, &user.InviteCode,
		&invitedBy, &user.IsAdmin, &user.Status, &subToken, &user.CreatedAt,
	)
	if err == sql.ErrNoRows {
		fail(c, 401, "用户不存在")
		return
	}
	if err != nil {
		log.Printf("login query error: %v", err)
		fail(c, 500, "服务器错误")
		return
	}

	if user.Status != "active" {
		fail(c, 401, "账号已被禁用")
		return
	}

	if !checkPassword(req.Password, passwordHash) {
		fail(c, 401, "密码错误")
		return
	}

	token, err := generateJWT(user.ID, user.Email, user.IsAdmin)
	if err != nil {
		fail(c, 500, "生成token失败")
		return
	}

	success(c, gin.H{
		"token": token,
		"user":  user,
	}, "登录成功")
}

// POST /v1/auth/register
func handleRegister(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "请输入正确的邮箱和密码（密码至少6位）")
		return
	}

	// 如果系统开启了邮箱验证，则校验验证码
	emailVerify := getConfigValue("email_verify")
	if emailVerify == "1" {
		if req.Code == "" {
			fail(c, 400, "请输入邮箱验证码")
			return
		}
		if err := verifyEmailCode(req.Email, req.Code, "register"); err != nil {
			fail(c, 400, err.Error())
			return
		}
	}

	// 检查邮箱是否已注册
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", req.Email).Scan(&count)
	if count > 0 {
		fail(c, 400, "该邮箱已注册")
		return
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		fail(c, 500, "服务器错误")
		return
	}

	name := req.Name
	if name == "" {
		name = req.Email
	}

	inviteCode := generateInviteCode()
	subToken := generateRandomString(32)

	// 处理邀请码
	var invitedBy *int
	if req.InviteCode != "" {
		var inviterID int
		err := db.QueryRow("SELECT id FROM users WHERE invite_code = ?", req.InviteCode).Scan(&inviterID)
		if err == nil {
			invitedBy = &inviterID
		}
	}

	result, err := db.Exec(`INSERT INTO users (email, password, name, invite_code, invited_by, subscribe_token, status)
		VALUES (?, ?, ?, ?, ?, ?, 'active')`,
		req.Email, hash, name, inviteCode, invitedBy, subToken)
	if err != nil {
		log.Printf("register insert error: %v", err)
		fail(c, 500, "注册失败")
		return
	}

	userID, _ := result.LastInsertId()

	// 创建邀请记录
	if invitedBy != nil {
		db.Exec(`INSERT INTO invite_records (inviter_id, invitee_id, status) VALUES (?, ?, 'active')`,
			*invitedBy, userID)
	}

	token, err := generateJWT(int(userID), req.Email, false)
	if err != nil {
		fail(c, 500, "生成token失败")
		return
	}

	success(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":          userID,
			"email":       req.Email,
			"name":        name,
			"invite_code": inviteCode,
		},
	}, "注册成功")

	// 异步发送欢迎邮件
	go func() {
		if !isEmailNotifyEnabled("email_notify_welcome") {
			return
		}
		sn := getConfigValue("site_name")
		if sn == "" {
			sn = "肯の机"
		}
		subj, body := buildWelcomeEmail(sn, name, "")
		queueEmail(req.Email, subj, body, "welcome")
	}()
}

// POST /v1/auth/forgot-password
func handleForgotPassword(c *gin.Context) {
	var req struct {
		Email       string `json:"email" binding:"required,email"`
		Code        string `json:"code"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}

	var count int
	db.QueryRow(`SELECT COUNT(*) FROM users WHERE email=?`, req.Email).Scan(&count)
	if count == 0 {
		c.JSON(400, Response{Code: 400, Message: "邮箱不存在"})
		return
	}

	// 步骤1：只有 email，发送重置验证码
	if req.Code == "" {
		err := sendEmailCode(req.Email, "reset_password")
		if err != nil {
			fail(c, 400, err.Error())
			return
		}
		success(c, nil, "重置验证码已发送，请查收邮箱")
		return
	}

	// 步骤2：有 code + new_password，验证并重置密码
	if req.NewPassword == "" || len(req.NewPassword) < 6 {
		fail(c, 400, "新密码至少6位")
		return
	}

	if err := verifyEmailCode(req.Email, req.Code, "reset_password"); err != nil {
		fail(c, 400, err.Error())
		return
	}

	newHash, err := hashPassword(req.NewPassword)
	if err != nil {
		fail(c, 500, "服务器错误")
		return
	}

	db.Exec(`UPDATE users SET password=?, updated_at=? WHERE email=?`, newHash, nowStr(), req.Email)
	success(c, nil, "密码重置成功")
}

func handleSendCode(c *gin.Context) {
	var req SendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "请输入正确的邮箱")
		return
	}

	codeType := c.DefaultQuery("type", "register")
	if codeType == "" {
		codeType = "register"
	}

	err := sendEmailCode(req.Email, codeType)
	if err != nil {
		fail(c, 400, err.Error())
		return
	}

	success(c, nil, "验证码已发送")
}
