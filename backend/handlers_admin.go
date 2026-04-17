package main

import (
	"database/sql"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ========== 仪表盘 ==========

func adminDashboard(c *gin.Context) {
	var stats DashboardStats
	db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&stats.TotalUsers)
	db.QueryRow(`SELECT COUNT(*) FROM users WHERE created_at>=date('now')`).Scan(&stats.TodayNewUsers)
	db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM orders WHERE status='paid'`).Scan(&stats.TotalRevenue)
	db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM orders WHERE status='paid' AND paid_at>=date('now')`).Scan(&stats.TodayRevenue)
	db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM orders WHERE status='paid' AND paid_at>=date('now','start of month')`).Scan(&stats.MonthRevenue)
	db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&stats.TotalOrders)
	db.QueryRow(`SELECT COUNT(*) FROM orders WHERE status='pending'`).Scan(&stats.PendingOrders)
	db.QueryRow(`SELECT COUNT(*) FROM user_plans WHERE status='active'`).Scan(&stats.ActiveSubscriptions)
	db.QueryRow(`SELECT COUNT(*) FROM servers`).Scan(&stats.TotalServers)
	db.QueryRow(`SELECT COUNT(*) FROM servers WHERE status='online'`).Scan(&stats.OnlineServers)
	db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE status='open'`).Scan(&stats.OpenTickets)
	c.JSON(200, Response{Code: 0, Data: stats})
}

// ========== 用户管理 ==========

func adminGetUsers(c *gin.Context) {
	page, pageSize, offset := getPagination(c)
	search := c.Query("search")
	var total int
	var rows *sql.Rows
	if search != "" {
		like := "%" + search + "%"
		db.QueryRow(`SELECT COUNT(*) FROM users WHERE email LIKE ? OR name LIKE ?`, like, like).Scan(&total)
		rows, _ = db.Query(`SELECT id, email, COALESCE(name,''), balance, commission_balance, is_admin, status, created_at FROM users WHERE email LIKE ? OR name LIKE ? ORDER BY id DESC LIMIT ? OFFSET ?`, like, like, pageSize, offset)
	} else {
		db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&total)
		rows, _ = db.Query(`SELECT id, email, COALESCE(name,''), balance, commission_balance, is_admin, status, created_at FROM users ORDER BY id DESC LIMIT ? OFFSET ?`, pageSize, offset)
	}
	defer rows.Close()
	var users []map[string]interface{}
	for rows.Next() {
		var id int
		var email, name, status, createdAt string
		var balance, commBalance float64
		var isAdmin bool
		rows.Scan(&id, &email, &name, &balance, &commBalance, &isAdmin, &status, &createdAt)
		users = append(users, map[string]interface{}{
			"id": id, "email": email, "name": name, "balance": balance,
			"commission_balance": commBalance, "is_admin": isAdmin,
			"status": status, "created_at": createdAt,
		})
	}
	if users == nil {
		users = []map[string]interface{}{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: users, Total: total, Page: page, PageSize: pageSize})
}

func adminGetUser(c *gin.Context) {
	id := c.Param("id")
	var u User
	err := db.QueryRow(`SELECT id, email, COALESCE(name,''), COALESCE(avatar,''), balance, commission_rate, commission_balance, COALESCE(telegram_id,''), COALESCE(invite_code,''), is_admin, status, created_at FROM users WHERE id=?`, id).Scan(
		&u.ID, &u.Email, &u.Name, &u.Avatar, &u.Balance, &u.CommissionRate, &u.CommissionBalance, &u.TelegramID, &u.InviteCode, &u.IsAdmin, &u.Status, &u.CreatedAt)
	if err != nil {
		c.JSON(404, Response{Code: 404, Message: "用户不存在"})
		return
	}
	c.JSON(200, Response{Code: 0, Data: u})
}

func adminUpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req AdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	if req.Password != "" {
		hash, _ := hashPassword(req.Password)
		db.Exec(`UPDATE users SET email=?, name=?, password=?, balance=?, commission_rate=?, is_admin=?, status=?, updated_at=? WHERE id=?`,
			req.Email, req.Name, hash, req.Balance, req.CommissionRate, req.IsAdmin, req.Status, now, id)
	} else {
		db.Exec(`UPDATE users SET email=?, name=?, balance=?, commission_rate=?, is_admin=?, status=?, updated_at=? WHERE id=?`,
			req.Email, req.Name, req.Balance, req.CommissionRate, req.IsAdmin, req.Status, now, id)
	}
	c.JSON(200, Response{Code: 0, Message: "用户已更新"})
}

func adminDeleteUser(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM user_plans WHERE user_id=?`, id)
	db.Exec(`DELETE FROM orders WHERE user_id=?`, id)
	db.Exec(`DELETE FROM devices WHERE user_id=?`, id)
	db.Exec(`DELETE FROM balance_logs WHERE user_id=?`, id)
	db.Exec(`DELETE FROM ticket_messages WHERE user_id=?`, id)
	db.Exec(`DELETE FROM tickets WHERE user_id=?`, id)
	db.Exec(`DELETE FROM users WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "用户已删除"})
}

// ========== 套餐管理 ==========

func adminGetPlans(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, name, COALESCE(description,''), price, cycle, device_limit, COALESCE(features,'[]'), sort, status, created_at FROM plans ORDER BY sort ASC`)
	defer rows.Close()
	var plans []map[string]interface{}
	for rows.Next() {
		var id, sort, deviceLimit int
		var name, desc, cycle, featuresJSON, status, createdAt string
		var price float64
		rows.Scan(&id, &name, &desc, &price, &cycle, &deviceLimit, &featuresJSON, &sort, &status, &createdAt)
		plans = append(plans, map[string]interface{}{
			"id": id, "name": name, "description": desc, "price": price,
			"cycle": cycle, "device_limit": deviceLimit, "features": parseJSONArray(featuresJSON),
			"sort": sort, "status": status, "created_at": createdAt,
		})
	}
	if plans == nil {
		plans = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: plans})
}

func adminCreatePlan(c *gin.Context) {
	var req AdminPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	featuresJSON := marshalJSON(req.Features)
	_, err := db.Exec(`INSERT INTO plans (name, description, price, cycle, device_limit, features, sort, status, created_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		req.Name, req.Description, req.Price, req.Cycle, req.DeviceLimit, featuresJSON, req.Sort, req.Status, nowStr())
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建失败"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: "套餐已创建"})
}

func adminUpdatePlan(c *gin.Context) {
	id := c.Param("id")
	var req AdminPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	featuresJSON := marshalJSON(req.Features)
	db.Exec(`UPDATE plans SET name=?, description=?, price=?, cycle=?, device_limit=?, features=?, sort=?, status=? WHERE id=?`,
		req.Name, req.Description, req.Price, req.Cycle, req.DeviceLimit, featuresJSON, req.Sort, req.Status, id)
	c.JSON(200, Response{Code: 0, Message: "套餐已更新"})
}

func adminDeletePlan(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM plans WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "套餐已删除"})
}

// ========== 服务器管理 ==========

func adminGetServers(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, name, host, port, method, protocol, COALESCE(obfs,''), COALESCE(obfs_param,''), COALESCE("group",''), COALESCE(country,''), COALESCE(city,''), status, sort, COALESCE(tags,''), COALESCE(line_type,'normal'), COALESCE(config,''), COALESCE(is_manual,0), COALESCE(source_index,0), COALESCE(is_active,1), created_at FROM servers ORDER BY sort ASC`)
	defer rows.Close()
	var servers []map[string]interface{}
	for rows.Next() {
		var id, port, sort, isManual, sourceIndex, isActive int
		var name, host, method, protocol, obfs, obfsParam, group, country, city, status, tags, lineType, config, createdAt string
		rows.Scan(&id, &name, &host, &port, &method, &protocol, &obfs, &obfsParam, &group, &country, &city, &status, &sort, &tags, &lineType, &config, &isManual, &sourceIndex, &isActive, &createdAt)
		servers = append(servers, map[string]interface{}{
			"id": id, "name": name, "host": host, "port": port, "method": method,
			"protocol": protocol, "obfs": obfs, "obfs_param": obfsParam,
			"group": group, "country": country, "city": city, "status": status,
			"sort": sort, "tags": tags, "line_type": lineType, "config": config,
			"is_manual": isManual, "source_index": sourceIndex, "is_active": isActive,
			"created_at": createdAt,
		})
	}
	if servers == nil {
		servers = []map[string]interface{}{}
	}
	c.JSON(200, Response{Code: 0, Data: servers})
}

func adminCreateServer(c *gin.Context) {
	var req AdminServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	_, err := db.Exec(`INSERT INTO servers (name, host, port, method, protocol, obfs, obfs_param, "group", country, city, status, sort, tags, line_type, config, is_manual, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		req.Name, req.Host, req.Port, req.Method, req.Protocol, req.Obfs, req.ObfsParam, req.Group, req.Country, req.City, req.Status, req.Sort, req.Tags, req.LineType, req.Config, req.IsManual, nowStr())
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建失败"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: "服务器已创建"})
}

func adminUpdateServer(c *gin.Context) {
	id := c.Param("id")
	var req AdminServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	db.Exec(`UPDATE servers SET name=?, host=?, port=?, method=?, protocol=?, obfs=?, obfs_param=?, "group"=?, country=?, city=?, status=?, sort=?, tags=?, line_type=?, config=?, is_manual=? WHERE id=?`,
		req.Name, req.Host, req.Port, req.Method, req.Protocol, req.Obfs, req.ObfsParam, req.Group, req.Country, req.City, req.Status, req.Sort, req.Tags, req.LineType, req.Config, req.IsManual, id)
	c.JSON(200, Response{Code: 0, Message: "服务器已更新"})
}

func adminDeleteServer(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM servers WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "服务器已删除"})
}

// ========== 订单管理 ==========

func adminGetOrders(c *gin.Context) {
	page, pageSize, offset := getPagination(c)
	status := c.Query("status")
	var total int
	var rows *sql.Rows
	if status != "" {
		db.QueryRow(`SELECT COUNT(*) FROM orders WHERE status=?`, status).Scan(&total)
		rows, _ = db.Query(`SELECT o.id, o.order_no, o.user_id, COALESCE(u.email,''), COALESCE(o.plan_id,0), COALESCE(p.name,''), o.amount, COALESCE(o.payment_method,''), o.status, COALESCE(o.paid_at,''), o.created_at
			FROM orders o LEFT JOIN users u ON o.user_id=u.id LEFT JOIN plans p ON o.plan_id=p.id
			WHERE o.status=? ORDER BY o.id DESC LIMIT ? OFFSET ?`, status, pageSize, offset)
	} else {
		db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&total)
		rows, _ = db.Query(`SELECT o.id, o.order_no, o.user_id, COALESCE(u.email,''), COALESCE(o.plan_id,0), COALESCE(p.name,''), o.amount, COALESCE(o.payment_method,''), o.status, COALESCE(o.paid_at,''), o.created_at
			FROM orders o LEFT JOIN users u ON o.user_id=u.id LEFT JOIN plans p ON o.plan_id=p.id
			ORDER BY o.id DESC LIMIT ? OFFSET ?`, pageSize, offset)
	}
	defer rows.Close()
	var orders []map[string]interface{}
	for rows.Next() {
		var id, userID, planID int
		var orderNo, email, planName, payMethod, st, paidAt, createdAt string
		var amount float64
		rows.Scan(&id, &orderNo, &userID, &email, &planID, &planName, &amount, &payMethod, &st, &paidAt, &createdAt)
		orders = append(orders, map[string]interface{}{
			"id": id, "order_no": orderNo, "user_id": userID, "user_email": email,
			"plan_id": planID, "plan_name": planName, "amount": amount,
			"payment_method": payMethod, "status": st, "paid_at": paidAt, "created_at": createdAt,
		})
	}
	if orders == nil {
		orders = []map[string]interface{}{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: orders, Total: total, Page: page, PageSize: pageSize})
}

func adminUpdateOrder(c *gin.Context) {
	id := c.Param("id")
	var req AdminOrderUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	if req.Status == "paid" {
		db.Exec(`UPDATE orders SET status='paid', paid_at=?, updated_at=? WHERE id=?`, now, now, id)
		// 激活套餐
		var userID, planID int
		var amount float64
		db.QueryRow(`SELECT user_id, COALESCE(plan_id,0), amount FROM orders WHERE id=?`, id).Scan(&userID, &planID, &amount)
		if planID > 0 {
			var deviceLimit int
			db.QueryRow(`SELECT device_limit FROM plans WHERE id=?`, planID).Scan(&deviceLimit)
			expiredAt := nowStr()
			db.Exec(`INSERT INTO user_plans (user_id, plan_id, device_limit, expired_at, status, created_at, updated_at) VALUES (?,?,?,datetime(?,'+1 month'),'active',?,?)`,
				userID, planID, deviceLimit, expiredAt, now, now)
		} else {
			db.Exec(`UPDATE users SET balance=balance+?, updated_at=? WHERE id=?`, amount, now, userID)
		}
	} else {
		db.Exec(`UPDATE orders SET status=?, updated_at=? WHERE id=?`, req.Status, now, id)
	}
	c.JSON(200, Response{Code: 0, Message: "订单已更新"})
}

// ========== 公告管理 ==========

func adminGetAnnouncements(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, title, COALESCE(content,''), sort, status, created_at FROM announcements ORDER BY sort ASC, id DESC`)
	defer rows.Close()
	var list []Announcement
	for rows.Next() {
		var a Announcement
		rows.Scan(&a.ID, &a.Title, &a.Content, &a.Sort, &a.Status, &a.CreatedAt)
		list = append(list, a)
	}
	if list == nil {
		list = []Announcement{}
	}
	c.JSON(200, Response{Code: 0, Data: list})
}

func adminCreateAnnouncement(c *gin.Context) {
	var req AdminAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	db.Exec(`INSERT INTO announcements (title, content, sort, status, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		req.Title, req.Content, req.Sort, req.Status, now, now)
	c.JSON(200, Response{Code: 0, Message: "公告已创建"})
}

func adminUpdateAnnouncement(c *gin.Context) {
	id := c.Param("id")
	var req AdminAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	db.Exec(`UPDATE announcements SET title=?, content=?, sort=?, status=?, updated_at=? WHERE id=?`,
		req.Title, req.Content, req.Sort, req.Status, nowStr(), id)
	c.JSON(200, Response{Code: 0, Message: "公告已更新"})
}

func adminDeleteAnnouncement(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM announcements WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "公告已删除"})
}

// ========== 文档管理 ==========

func adminGetDocuments(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, title, COALESCE(content,''), COALESCE(category,''), sort, status, created_at FROM documents ORDER BY sort ASC`)
	defer rows.Close()
	var list []Document
	for rows.Next() {
		var d Document
		rows.Scan(&d.ID, &d.Title, &d.Content, &d.Category, &d.Sort, &d.Status, &d.CreatedAt)
		list = append(list, d)
	}
	if list == nil {
		list = []Document{}
	}
	c.JSON(200, Response{Code: 0, Data: list})
}

func adminCreateDocument(c *gin.Context) {
	var req AdminDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	db.Exec(`INSERT INTO documents (title, content, category, sort, status, created_at, updated_at) VALUES (?,?,?,?,?,?,?)`,
		req.Title, req.Content, req.Category, req.Sort, req.Status, now, now)
	c.JSON(200, Response{Code: 0, Message: "文档已创建"})
}

func adminUpdateDocument(c *gin.Context) {
	id := c.Param("id")
	var req AdminDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	db.Exec(`UPDATE documents SET title=?, content=?, category=?, sort=?, status=?, updated_at=? WHERE id=?`,
		req.Title, req.Content, req.Category, req.Sort, req.Status, nowStr(), id)
	c.JSON(200, Response{Code: 0, Message: "文档已更新"})
}

func adminDeleteDocument(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM documents WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "文档已删除"})
}

// ========== 工单管理 ==========

func adminGetTickets(c *gin.Context) {
	page, pageSize, offset := getPagination(c)
	status := c.Query("status")
	var total int
	var rows *sql.Rows
	if status != "" {
		db.QueryRow(`SELECT COUNT(*) FROM tickets WHERE status=?`, status).Scan(&total)
		rows, _ = db.Query(`SELECT t.id, t.user_id, COALESCE(u.email,''), t.subject, t.status, t.created_at, t.updated_at
			FROM tickets t LEFT JOIN users u ON t.user_id=u.id WHERE t.status=? ORDER BY t.id DESC LIMIT ? OFFSET ?`, status, pageSize, offset)
	} else {
		db.QueryRow(`SELECT COUNT(*) FROM tickets`).Scan(&total)
		rows, _ = db.Query(`SELECT t.id, t.user_id, COALESCE(u.email,''), t.subject, t.status, t.created_at, t.updated_at
			FROM tickets t LEFT JOIN users u ON t.user_id=u.id ORDER BY t.id DESC LIMIT ? OFFSET ?`, pageSize, offset)
	}
	defer rows.Close()
	var tickets []map[string]interface{}
	for rows.Next() {
		var id, userID int
		var email, subject, st, createdAt, updatedAt string
		rows.Scan(&id, &userID, &email, &subject, &st, &createdAt, &updatedAt)
		tickets = append(tickets, map[string]interface{}{
			"id": id, "user_id": userID, "user_email": email, "subject": subject,
			"status": st, "created_at": createdAt, "updated_at": updatedAt,
		})
	}
	if tickets == nil {
		tickets = []map[string]interface{}{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: tickets, Total: total, Page: page, PageSize: pageSize})
}

func adminGetTicketDetail(c *gin.Context) {
	id := c.Param("id")
	var t TicketDetail
	var userID int
	err := db.QueryRow(`SELECT t.id, t.user_id, t.subject, t.status, t.created_at, t.updated_at FROM tickets t WHERE t.id=?`, id).Scan(
		&t.ID, &userID, &t.Subject, &t.Status, &t.CreatedAt, &t.UpdatedAt)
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

func adminReplyTicket(c *gin.Context) {
	claims := c.MustGet("claims").(*JWTClaims)
	id := c.Param("id")
	var req TicketMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	db.Exec(`INSERT INTO ticket_messages (ticket_id, user_id, content, is_admin, created_at) VALUES (?,?,?,1,?)`, id, claims.UserID, req.Content, now)
	db.Exec(`UPDATE tickets SET status='replied', updated_at=? WHERE id=?`, now, id)
	c.JSON(200, Response{Code: 0, Message: "回复已发送"})
}

func adminCloseTicket(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`UPDATE tickets SET status='closed', updated_at=? WHERE id=?`, nowStr(), id)
	c.JSON(200, Response{Code: 0, Message: "工单已关闭"})
}

// ========== 系统配置 ==========

func adminGetConfig(c *gin.Context) {
	rows, _ := db.Query(`SELECT id, key, COALESCE(value,''), COALESCE(description,''), updated_at FROM system_config ORDER BY id ASC`)
	defer rows.Close()
	var configs []SystemConfig
	for rows.Next() {
		var cfg SystemConfig
		rows.Scan(&cfg.ID, &cfg.Key, &cfg.Value, &cfg.Description, &cfg.UpdatedAt)
		configs = append(configs, cfg)
	}
	if configs == nil {
		configs = []SystemConfig{}
	}
	c.JSON(200, Response{Code: 0, Data: configs})
}

func adminUpdateConfig(c *gin.Context) {
	var req AdminConfigUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	now := nowStr()
	for _, item := range req.Items {
		db.Exec(`INSERT INTO system_config (key, value, updated_at) VALUES (?,?,?) ON CONFLICT(key) DO UPDATE SET value=?, updated_at=?`,
			item.Key, item.Value, now, item.Value, now)
	}
	c.JSON(200, Response{Code: 0, Message: "配置已更新"})
}

// ========== 订阅管理 ==========

func adminGetSubscriptions(c *gin.Context) {
	page, pageSize, offset := getPagination(c)
	search := c.Query("search")
	status := c.Query("status")

	baseQuery := `FROM user_plans up JOIN users u ON up.user_id=u.id LEFT JOIN plans p ON up.plan_id=p.id`
	var where []string
	var args []interface{}
	if search != "" {
		where = append(where, `(u.email LIKE ? OR COALESCE(u.subscribe_token,'') LIKE ?)`)
		like := "%" + search + "%"
		args = append(args, like, like)
	}
	if status != "" {
		where = append(where, `up.status=?`)
		args = append(args, status)
	}
	whereStr := ""
	if len(where) > 0 {
		whereStr = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	db.QueryRow(`SELECT COUNT(*) `+baseQuery+whereStr, args...).Scan(&total)

	selectCols := `SELECT up.id, up.user_id, u.email, COALESCE(u.subscribe_token,''), u.status, COALESCE(p.name,''), up.device_limit, up.current_devices, up.expired_at, up.status, up.created_at`
	queryArgs := append(args, pageSize, offset)
	rows, _ := db.Query(selectCols+` `+baseQuery+whereStr+` ORDER BY up.id DESC LIMIT ? OFFSET ?`, queryArgs...)
	defer rows.Close()

	siteURL := getConfigValue("site_url")
	if siteURL == "" {
		siteURL = "https://kendeji.io"
	}

	var list []map[string]interface{}
	for rows.Next() {
		var id, userID, deviceLimit, currentDevices int
		var email, subToken, userStatus, planName, expiredAt, upStatus, createdAt string
		rows.Scan(&id, &userID, &email, &subToken, &userStatus, &planName, &deviceLimit, &currentDevices, &expiredAt, &upStatus, &createdAt)
		subURL := ""
		if subToken != "" {
			subURL = siteURL + "/sub/" + subToken
		}
		list = append(list, map[string]interface{}{
			"id": id, "user_id": userID, "email": email, "subscribe_token": subToken,
			"user_status": userStatus, "plan_name": planName,
			"device_limit": deviceLimit, "current_devices": currentDevices,
			"subscription_url": subURL, "expired_at": expiredAt, "status": upStatus, "created_at": createdAt,
		})
	}
	if list == nil {
		list = []map[string]interface{}{}
	}
	c.JSON(200, PaginatedResponse{Code: 0, Data: list, Total: total, Page: page, PageSize: pageSize})
}

func adminCreateSubscription(c *gin.Context) {
	var req struct {
		UserID      int    `json:"user_id" binding:"required"`
		PlanID      int    `json:"plan_id" binding:"required"`
		DeviceLimit int    `json:"device_limit"`
		ExpiredAt   string `json:"expired_at"`
		Status      string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	if req.Status == "" {
		req.Status = "active"
	}
	now := nowStr()
	if req.ExpiredAt == "" {
		req.ExpiredAt = now
	}
	if req.DeviceLimit == 0 {
		db.QueryRow(`SELECT device_limit FROM plans WHERE id=?`, req.PlanID).Scan(&req.DeviceLimit)
	}
	_, err := db.Exec(`INSERT INTO user_plans (user_id, plan_id, device_limit, current_devices, expired_at, status, created_at, updated_at) VALUES (?,?,?,0,?,?,?,?)`,
		req.UserID, req.PlanID, req.DeviceLimit, req.ExpiredAt, req.Status, now, now)
	if err != nil {
		c.JSON(500, Response{Code: 500, Message: "创建失败"})
		return
	}
	c.JSON(200, Response{Code: 0, Message: "订阅已创建"})
}

func adminUpdateSubscription(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		DeviceLimit int    `json:"device_limit"`
		ExpiredAt   string `json:"expired_at"`
		Status      string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, Response{Code: 400, Message: "参数错误"})
		return
	}
	db.Exec(`UPDATE user_plans SET device_limit=?, expired_at=?, status=?, updated_at=? WHERE id=?`,
		req.DeviceLimit, req.ExpiredAt, req.Status, nowStr(), id)
	c.JSON(200, Response{Code: 0, Message: "订阅已更新"})
}

func adminDeleteSubscription(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM user_plans WHERE id=?`, id)
	c.JSON(200, Response{Code: 0, Message: "订阅已删除"})
}

// ========== 订阅管理扩展操作 ==========

// POST /v1/admin/subscription/:id/extend — 快捷延期
func adminExtendSubscription(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Days int `json:"days" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	// 如果当前到期时间已过，以现在为基准；否则以到期时间为基准
	var expiredAt string
	db.QueryRow(`SELECT expired_at FROM user_plans WHERE id=?`, id).Scan(&expiredAt)
	base := time.Now()
	if t, err := time.Parse("2006-01-02 15:04:05", expiredAt); err == nil && t.After(base) {
		base = t
	}
	newExpiry := base.AddDate(0, 0, req.Days).Format("2006-01-02 15:04:05")
	db.Exec(`UPDATE user_plans SET expired_at=?, status='active', updated_at=? WHERE id=?`, newExpiry, nowStr(), id)
	success(c, map[string]string{"expired_at": newExpiry}, "延期成功")
}

// POST /v1/admin/subscription/:id/reset — 重置订阅地址
func adminResetUserSubscription(c *gin.Context) {
	id := c.Param("id")
	var userID int
	db.QueryRow(`SELECT user_id FROM user_plans WHERE id=?`, id).Scan(&userID)
	if userID == 0 {
		fail(c, 404, "订阅不存在")
		return
	}
	newToken := generateSubscribeToken()
	db.Exec(`UPDATE users SET subscribe_token=?, updated_at=? WHERE id=?`, newToken, nowStr(), userID)
	// 清除设备
	db.Exec(`DELETE FROM devices WHERE user_plan_id=?`, id)
	db.Exec(`UPDATE user_plans SET current_devices=0, updated_at=? WHERE id=?`, nowStr(), id)
	success(c, nil, "订阅地址已重置")
}

// POST /v1/admin/subscription/:id/send-email — 发送订阅邮件
func adminSendSubscriptionEmail(c *gin.Context) {
	id := c.Param("id")
	var userID int
	var expiredAt string
	var deviceLimit int
	db.QueryRow(`SELECT user_id, expired_at, device_limit FROM user_plans WHERE id=?`, id).Scan(&userID, &expiredAt, &deviceLimit)
	if userID == 0 {
		fail(c, 404, "订阅不存在")
		return
	}
	var email, name, subToken string
	db.QueryRow(`SELECT email, COALESCE(name,email), subscribe_token FROM users WHERE id=?`, userID).Scan(&email, &name, &subToken)
	siteURL := getConfigValue("site_url")
	if siteURL == "" {
		siteURL = "https://kendeji.io"
	}
	siteName := getConfigValue("site_name")
	if siteName == "" {
		siteName = "肯の机"
	}
	subURL := siteURL + "/sub/" + subToken
	subj, body := buildSubscriptionInfoEmail(siteName, name, subURL, expiredAt, deviceLimit)
	queueEmail(email, subj, body, "subscription_info")
	success(c, nil, "订阅邮件已加入发送队列")
}

// POST /v1/admin/user/:id/disable — 禁用用户
func adminDisableUser(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`UPDATE users SET status='disabled', updated_at=? WHERE id=?`, nowStr(), id)
	success(c, nil, "用户已禁用")
}

// POST /v1/admin/user/:id/enable — 启用用户
func adminEnableUser(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`UPDATE users SET status='active', updated_at=? WHERE id=?`, nowStr(), id)
	success(c, nil, "用户已启用")
}

// POST /v1/admin/subscription/:id/clear-devices — 清除在线设备
func adminClearUserDevices(c *gin.Context) {
	id := c.Param("id")
	db.Exec(`DELETE FROM devices WHERE user_plan_id=?`, id)
	db.Exec(`UPDATE user_plans SET current_devices=0, updated_at=? WHERE id=?`, nowStr(), id)
	success(c, nil, "设备已清除")
}

// POST /v1/admin/subscription/:id/device-limit — 快速设置设备数
func adminSetDeviceLimit(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		DeviceLimit int `json:"device_limit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "参数错误")
		return
	}
	db.Exec(`UPDATE user_plans SET device_limit=?, updated_at=? WHERE id=?`, req.DeviceLimit, nowStr(), id)
	success(c, nil, "设备限制已更新")
}

// POST /v1/admin/user/:id/impersonate — 以用户身份登录
func adminImpersonateUser(c *gin.Context) {
	id := c.Param("id")
	var userID int
	var email string
	var isAdmin bool
	err := db.QueryRow(`SELECT id, email, is_admin FROM users WHERE id=?`, id).Scan(&userID, &email, &isAdmin)
	if err != nil {
		fail(c, 404, "用户不存在")
		return
	}
	token, err := generateJWT(userID, email, isAdmin)
	if err != nil {
		fail(c, 500, "生成token失败")
		return
	}
	success(c, map[string]string{"token": token}, "")
}

