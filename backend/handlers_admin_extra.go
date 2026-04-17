package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
)

// ========== 优惠券管理 ==========

func adminGetCoupons(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, code, COALESCE(name,''), type, value, limit_use, used_count, COALESCE(limit_plan_ids,''), COALESCE(started_at,''), COALESCE(expired_at,''), status, created_at FROM coupons ORDER BY id DESC`)
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, limitUse, usedCount int
		var code, name, typ, limitPlanIDs, startedAt, expiredAt, status, createdAt string
		var value float64
		rows.Scan(&id, &code, &name, &typ, &value, &limitUse, &usedCount, &limitPlanIDs, &startedAt, &expiredAt, &status, &createdAt)
		list = append(list, map[string]interface{}{
			"id": id, "code": code, "name": name, "type": typ, "value": value,
			"limit_use": limitUse, "used_count": usedCount, "limit_plan_ids": limitPlanIDs,
			"started_at": startedAt, "expired_at": expiredAt, "status": status, "created_at": createdAt,
		})
	}
	if list == nil {
		list = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: list})
}

func adminCreateCoupon(c *gin.Context) {
	var req AdminCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	if req.Code == "" {
		req.Code = fmt.Sprintf("KDJ%06d", rand.Intn(999999))
	}
	if req.Type == "" {
		req.Type = "percent"
	}
	if req.Status == "" {
		req.Status = "active"
	}
	if req.LimitUse == 0 {
		req.LimitUse = -1
	}
	_, err := db.Exec(`INSERT INTO coupons (code, name, type, value, limit_use, limit_plan_ids, started_at, expired_at, status) VALUES (?,?,?,?,?,?,?,?,?)`,
		req.Code, req.Name, req.Type, req.Value, req.LimitUse, req.LimitPlanIDs, req.StartedAt, req.ExpiredAt, req.Status)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建失败: " + err.Error()})
		return
	}
	c.JSON(200, Response{Code: 0, Message: "优惠券已创建"})
}

func adminUpdateCoupon(c *gin.Context) {
	id := c.Param("id")
	var req AdminCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	db.Exec(`UPDATE coupons SET code=?, name=?, type=?, value=?, limit_use=?, limit_plan_ids=?, started_at=?, expired_at=?, status=? WHERE id=?`,
		req.Code, req.Name, req.Type, req.Value, req.LimitUse, req.LimitPlanIDs, req.StartedAt, req.ExpiredAt, req.Status, id)
	c.JSON(200, Response{Code: 0, Message: "优惠券已更新"})
}

func adminDeleteCoupon(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM coupon_usages WHERE coupon_id=?`, id)
	db.Exec(`DELETE FROM coupons WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "优惠券已删除"})
}

// ========== 支付配置管理 ==========

func adminGetPaymentConfigs(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, name, type, COALESCE(config,'{}'), COALESCE(icon,''), sort, status, created_at FROM payment_configs ORDER BY sort ASC`)
	defer rows.Close()
	var list []map[string]interface{}
	for rows.Next() {
		var id, sort int
		var name, typ, config, icon, status, createdAt string
		rows.Scan(&id, &name, &typ, &config, &icon, &sort, &status, &createdAt)
		list = append(list, map[string]interface{}{
			"id": id, "name": name, "type": typ, "config": config,
			"icon": icon, "sort": sort, "status": status, "created_at": createdAt,
		})
	}
	if list == nil {
		list = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: list})
}

func adminCreatePaymentConfig(c *gin.Context) {
	var req AdminPaymentConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	if req.Status == "" {
		req.Status = "active"
	}
	now := nowStr()
	db.Exec(`INSERT INTO payment_configs (name, type, config, icon, sort, status, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?)`,
		req.Name, req.Type, req.Config, req.Icon, req.Sort, req.Status, now, now)
	c.JSON(200, Response{Code: 0, Message: "支付方式已创建"})
}

func adminUpdatePaymentConfig(c *gin.Context) {
	id := c.Param("id")
	var req AdminPaymentConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	db.Exec(`UPDATE payment_configs SET name=?, type=?, config=?, icon=?, sort=?, status=?, updated_at=? WHERE id=?`,
		req.Name, req.Type, req.Config, req.Icon, req.Sort, req.Status, nowStr(), id)
	c.JSON(200, Response{Code: 0, Message: "支付方式已更新"})
}

func adminDeletePaymentConfig(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM payment_configs WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "支付方式已删除"})
}

// ========== 用户管理增强 - 批量操作 ==========

type AdminBatchUserRequest struct {
	IDs    []int  `json:"ids" binding:"required"`
	Action string `json:"action" binding:"required"`
}

func adminBatchUsers(c *gin.Context) {
	var req AdminBatchUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	switch req.Action {
	case "disable":
		for _, id := range req.IDs {
			db.Exec(`UPDATE users SET status='disabled', updated_at=? WHERE id=? AND is_admin=0`, nowStr(), id)
		}
	case "enable":
		for _, id := range req.IDs {
			db.Exec(`UPDATE users SET status='active', updated_at=? WHERE id=?`, nowStr(), id)
		}
	case "delete":
		for _, id := range req.IDs {
			db.Exec(`DELETE FROM devices WHERE user_id=?`, id)
			db.Exec(`DELETE FROM user_plans WHERE user_id=?`, id)
			db.Exec(`DELETE FROM orders WHERE user_id=?`, id)
			db.Exec(`DELETE FROM balance_logs WHERE user_id=?`, id)
			db.Exec(`DELETE FROM ticket_messages WHERE user_id=?`, id)
			db.Exec(`DELETE FROM tickets WHERE user_id=?`, id)
			db.Exec(`DELETE FROM users WHERE id=? AND is_admin=0`, id)
		}
	default:
		c.JSON(400, Response{Code: 400, Message: "不支持的操作"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: fmt.Sprintf("批量%s完成，共%d个用户", req.Action, len(req.IDs))})
}

// ========== 订单管理增强 ==========

type AdminBatchOrderRequest struct {
	IDs    []int  `json:"ids" binding:"required"`
	Action string `json:"action" binding:"required"`
}

func adminBatchOrders(c *gin.Context) {
	var req AdminBatchOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	switch req.Action {
	case "cancel":
		for _, id := range req.IDs {
			db.Exec(`UPDATE orders SET status='cancelled', updated_at=? WHERE id=? AND status='pending'`, now, id)
		}
	case "paid":
		for _, id := range req.IDs {
			// 查询订单信息
			var userID, planID int
			var amount float64
			err := db.QueryRow(`SELECT user_id, plan_id, amount FROM orders WHERE id=? AND status='pending'`, id).Scan(&userID, &planID, &amount)
			if err != nil {
				continue
			}
			db.Exec(`UPDATE orders SET status='paid', paid_at=?, updated_at=? WHERE id=?`, now, now, id)
			if planID > 0 {
				// 读取套餐信息并创建 user_plan
				var deviceLimit int
				var cycle string
				db.QueryRow(`SELECT device_limit, cycle FROM plans WHERE id=?`, planID).Scan(&deviceLimit, &cycle)
				var expiredAt string
				switch cycle {
				case "quarterly":
					expiredAt = time.Now().AddDate(0, 3, 0).Format("2006-01-02 15:04:05")
				case "semi_annual":
					expiredAt = time.Now().AddDate(0, 6, 0).Format("2006-01-02 15:04:05")
				case "yearly":
					expiredAt = time.Now().AddDate(1, 0, 0).Format("2006-01-02 15:04:05")
				default:
					expiredAt = time.Now().AddDate(0, 1, 0).Format("2006-01-02 15:04:05")
				}
				db.Exec(`INSERT INTO user_plans (user_id, plan_id, device_limit, expired_at, status, created_at, updated_at) VALUES (?,?,?,?,'active',?,?)`,
					userID, planID, deviceLimit, expiredAt, now, now)
			} else {
				// 充值订单：增加余额
				db.Exec(`UPDATE users SET balance=balance+?, updated_at=? WHERE id=?`, amount, now, userID)
				db.Exec(`INSERT INTO balance_logs (user_id, amount, type, description, created_at) VALUES (?,?,'recharge','管理员确认充值',?)`, userID, amount, now)
			}
		}
	default:
		c.JSON(400, Response{Code: 400, Message: "不支持的操作"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: fmt.Sprintf("批量%s完成，共%d个订单", req.Action, len(req.IDs))})
}

// ========== 节点管理增强 - 批量操作 ==========

type AdminBatchServerRequest struct {
	IDs    []int  `json:"ids" binding:"required"`
	Action string `json:"action" binding:"required"`
}

func adminBatchServers(c *gin.Context) {
	var req AdminBatchServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	switch req.Action {
	case "online":
		for _, id := range req.IDs {
			db.Exec(`UPDATE servers SET status='online' WHERE id=?`, id)
		}
	case "offline":
		for _, id := range req.IDs {
			db.Exec(`UPDATE servers SET status='offline' WHERE id=?`, id)
		}
	case "delete":
		for _, id := range req.IDs {
			db.Exec(`DELETE FROM servers WHERE id=?`, id)
		}
	default:
		c.JSON(400, Response{Code: 400, Message: "不支持的操作"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: fmt.Sprintf("批量%s完成，共%d个节点", req.Action, len(req.IDs))})
}

// ========== 邮件队列管理 ==========

func adminGetEmailQueueList(c *gin.Context) {
	status := c.DefaultQuery("status", "")
	page := 1
	pageSize := 20
	if p := c.Query("page"); p != "" {
		fmt.Sscanf(p, "%d", &page)
	}
	if ps := c.Query("page_size"); ps != "" {
		fmt.Sscanf(ps, "%d", &pageSize)
	}
	offset := (page - 1) * pageSize

	var total int
	countQuery := `SELECT COUNT(*) FROM email_queue`
	dataQuery := `SELECT id, to_email, subject, email_type, status, retry_count, max_retries, COALESCE(sent_at,''), COALESCE(error_message,''), created_at FROM email_queue`
	if status != "" {
		countQuery += ` WHERE status=?`
		dataQuery += ` WHERE status=?`
		db.QueryRow(countQuery, status).Scan(&total)
		dataQuery += ` ORDER BY id DESC LIMIT ? OFFSET ?`
		rows, err := db.Query(dataQuery, status, pageSize, offset)
		if err != nil {
			fail(c, 500, "查询失败")
			return
		}
		defer rows.Close()
		list := scanEmailQueue(rows)
		success(c, map[string]interface{}{"list": list, "total": total, "stats": getEmailQueueStats()}, "")
	} else {
		db.QueryRow(countQuery).Scan(&total)
		dataQuery += ` ORDER BY id DESC LIMIT ? OFFSET ?`
		rows, err := db.Query(dataQuery, pageSize, offset)
		if err != nil {
			fail(c, 500, "查询失败")
			return
		}
		defer rows.Close()
		list := scanEmailQueue(rows)
		success(c, map[string]interface{}{"list": list, "total": total, "stats": getEmailQueueStats()}, "")
	}
}

func scanEmailQueue(rows interface{ Next() bool; Scan(...interface{}) error }) []map[string]interface{} {
	var list []map[string]interface{}
	for rows.Next() {
		var id, retryCount, maxRetries int
		var toEmail, subject, emailType, status, sentAt, errMsg, createdAt string
		rows.Scan(&id, &toEmail, &subject, &emailType, &status, &retryCount, &maxRetries, &sentAt, &errMsg, &createdAt)
		list = append(list, map[string]interface{}{
			"id": id, "to_email": toEmail, "subject": subject, "email_type": emailType,
			"status": status, "retry_count": retryCount, "max_retries": maxRetries,
			"sent_at": sentAt, "error_message": errMsg, "created_at": createdAt,
		})
	}
	if list == nil {
		list = []map[string]interface{}{}
	}
	return list
}

func adminRetryEmail(c *gin.Context) {
	id := c.Param("id")
	now := nowStr()
	result, err := db.Exec(`UPDATE email_queue SET status='pending', retry_count=0, error_message='', updated_at=? WHERE id=? AND status='failed'`, now, id)
	if err != nil {
		fail(c, 500, "操作失败")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 400, "邮件不存在或状态不是失败")
		return
	}
	success(c, nil, "已重新加入发送队列")
}

func adminGetEmailQueueStats(c *gin.Context) {
	success(c, getEmailQueueStats(), "")
}
