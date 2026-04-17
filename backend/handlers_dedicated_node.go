package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ===== 专线节点 CRUD =====

// adminGetCustomNodes 获取专线节点列表（支持筛选分页）
func adminGetCustomNodes(c *gin.Context) {
	keyword := c.Query("keyword")
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	where := "WHERE 1=1"
	args := []interface{}{}
	if keyword != "" {
		where += " AND (cn.name LIKE ? OR cn.display_name LIKE ? OR cn.raw_link LIKE ?)"
		k := "%" + keyword + "%"
		args = append(args, k, k, k)
	}
	if status != "" {
		where += " AND cn.status = ?"
		args = append(args, status)
	}

	// 总数
	var total int
	countSQL := "SELECT COUNT(*) FROM custom_nodes cn " + where
	if err := db.QueryRow(countSQL, args...).Scan(&total); err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "查询失败: " + err.Error()})
		return
	}

	// 列表（含已分配用户数）
	offset := (page - 1) * pageSize
	query := fmt.Sprintf(`SELECT cn.id, cn.name, cn.display_name, cn.protocol, cn.config, cn.raw_link,
		cn.status, cn.is_active, cn.latency, cn.expire_time, cn.follow_user_expire,
		cn.created_at, cn.updated_at,
		COALESCE((SELECT COUNT(*) FROM user_custom_nodes ucn WHERE ucn.custom_node_id = cn.id), 0) as assigned_users
		FROM custom_nodes cn %s ORDER BY cn.id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, pageSize, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "查询失败: " + err.Error()})
		return
	}
	defer rows.Close()

	nodes := []CustomNode{}
	for rows.Next() {
		var n CustomNode
		var expireTime, createdAt, updatedAt *string
		if err := rows.Scan(&n.ID, &n.Name, &n.DisplayName, &n.Protocol, &n.Config, &n.RawLink,
			&n.Status, &n.IsActive, &n.Latency, &expireTime, &n.FollowUserExpire,
			&createdAt, &updatedAt, &n.AssignedUsers); err != nil {
			continue
		}
		if expireTime != nil {
			n.ExpireTime = *expireTime
		}
		if createdAt != nil {
			n.CreatedAt = *createdAt
		}
		if updatedAt != nil {
			n.UpdatedAt = *updatedAt
		}
		nodes = append(nodes, n)
	}

	c.JSON(http.StatusOK, Response{Code: 0, Data: gin.H{
		"list":      nodes,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}})
}

// adminCreateCustomNode 创建专线节点
func adminCreateCustomNode(c *gin.Context) {
	var req AdminCustomNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "参数错误: " + err.Error()})
		return
	}
	if req.Status == "" {
		req.Status = "active"
	}
	if req.Protocol == "" {
		req.Protocol = "vmess"
	}

	result, err := db.Exec(`INSERT INTO custom_nodes (name, display_name, protocol, config, raw_link, status, expire_time, follow_user_expire)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Name, req.DisplayName, req.Protocol, req.Config, req.RawLink, req.Status, req.ExpireTime, req.FollowUserExpire)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "创建失败: " + err.Error()})
		return
	}
	id, _ := result.LastInsertId()
	c.JSON(http.StatusOK, Response{Code: 0, Message: "创建成功", Data: gin.H{"id": id}})
}

// adminUpdateCustomNode 更新专线节点
func adminUpdateCustomNode(c *gin.Context) {
	id := c.Param("id")
	var req AdminCustomNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "参数错误: " + err.Error()})
		return
	}

	_, err := db.Exec(`UPDATE custom_nodes SET name=?, display_name=?, protocol=?, config=?, raw_link=?,
		status=?, expire_time=?, follow_user_expire=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		req.Name, req.DisplayName, req.Protocol, req.Config, req.RawLink,
		req.Status, req.ExpireTime, req.FollowUserExpire, id)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "更新失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, Response{Code: 0, Message: "更新成功"})
}

// adminDeleteCustomNode 删除专线节点
func adminDeleteCustomNode(c *gin.Context) {
	id := c.Param("id")
	// 先删关联
	db.Exec("DELETE FROM user_custom_nodes WHERE custom_node_id = ?", id)
	_, err := db.Exec("DELETE FROM custom_nodes WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "删除失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, Response{Code: 0, Message: "删除成功"})
}

// adminBatchDeleteCustomNodes 批量删除专线节点
func adminBatchDeleteCustomNodes(c *gin.Context) {
	var req AdminBatchIDsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "参数错误"})
		return
	}
	if len(req.IDs) == 0 {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "请选择节点"})
		return
	}

	placeholders := make([]string, len(req.IDs))
	args := make([]interface{}, len(req.IDs))
	for i, id := range req.IDs {
		placeholders[i] = "?"
		args[i] = id
	}
	ph := strings.Join(placeholders, ",")

	db.Exec("DELETE FROM user_custom_nodes WHERE custom_node_id IN ("+ph+")", args...)
	_, err := db.Exec("DELETE FROM custom_nodes WHERE id IN ("+ph+")", args...)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "批量删除失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, Response{Code: 0, Message: fmt.Sprintf("成功删除 %d 个节点", len(req.IDs))})
}

// adminImportCustomNodes 批量导入专线节点（从链接）
func adminImportCustomNodes(c *gin.Context) {
	var req AdminCustomNodeImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "参数错误"})
		return
	}

	lines := strings.Split(strings.TrimSpace(req.Links), "\n")
	imported := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// 解析协议和名称
		name, protocol := parseNodeLink(line)
		if name == "" {
			name = fmt.Sprintf("专线节点-%d", time.Now().UnixNano()%10000)
		}

		_, err := db.Exec(`INSERT INTO custom_nodes (name, protocol, raw_link, status) VALUES (?, ?, ?, 'active')`,
			name, protocol, line)
		if err != nil {
			continue
		}
		imported++
	}

	c.JSON(http.StatusOK, Response{Code: 0, Message: fmt.Sprintf("成功导入 %d 个专线节点", imported)})
}

// parseNodeLink 从节点链接解析名称和协议
func parseNodeLink(link string) (name, protocol string) {
	link = strings.TrimSpace(link)
	if strings.HasPrefix(link, "vmess://") {
		protocol = "vmess"
	} else if strings.HasPrefix(link, "vless://") {
		protocol = "vless"
	} else if strings.HasPrefix(link, "trojan://") {
		protocol = "trojan"
	} else if strings.HasPrefix(link, "ss://") {
		protocol = "shadowsocks"
	} else if strings.HasPrefix(link, "ssr://") {
		protocol = "shadowsocksr"
	} else if strings.HasPrefix(link, "hysteria2://") || strings.HasPrefix(link, "hy2://") {
		protocol = "hysteria2"
	} else {
		protocol = "unknown"
	}

	// 尝试从 # 后面提取名称
	if idx := strings.LastIndex(link, "#"); idx != -1 {
		name = strings.TrimSpace(link[idx+1:])
		// URL decode
		if decoded, err := urlDecode(name); err == nil {
			name = decoded
		}
	}
	return
}

// urlDecode 简单URL解码
func urlDecode(s string) (string, error) {
	result := strings.Builder{}
	i := 0
	for i < len(s) {
		if s[i] == '%' && i+2 < len(s) {
			val, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
			if err == nil {
				result.WriteByte(byte(val))
				i += 3
				continue
			}
		}
		if s[i] == '+' {
			result.WriteByte(' ')
		} else {
			result.WriteByte(s[i])
		}
		i++
	}
	return result.String(), nil
}

// ===== 用户分配 =====

// adminGetCustomNodeUsers 获取专线节点已分配的用户列表
func adminGetCustomNodeUsers(c *gin.Context) {
	nodeID := c.Param("id")

	rows, err := db.Query(`SELECT ucn.id, ucn.user_id, ucn.custom_node_id, ucn.subscription_type,
		ucn.expires_at, ucn.created_at, u.email as user_email, u.name as user_name
		FROM user_custom_nodes ucn
		LEFT JOIN users u ON u.id = ucn.user_id
		WHERE ucn.custom_node_id = ?
		ORDER BY ucn.created_at DESC`, nodeID)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "查询失败: " + err.Error()})
		return
	}
	defer rows.Close()

	users := []UserCustomNode{}
	for rows.Next() {
		var u UserCustomNode
		var expiresAt, createdAt, email, name *string
		if err := rows.Scan(&u.ID, &u.UserID, &u.CustomNodeID, &u.SubscriptionType,
			&expiresAt, &createdAt, &email, &name); err != nil {
			continue
		}
		if expiresAt != nil {
			u.ExpiresAt = *expiresAt
		}
		if createdAt != nil {
			u.CreatedAt = *createdAt
		}
		if email != nil {
			u.UserEmail = *email
		}
		if name != nil {
			u.UserName = *name
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, Response{Code: 0, Data: users})
}

// adminAssignCustomNodeUsers 给专线节点分配用户
func adminAssignCustomNodeUsers(c *gin.Context) {
	nodeID := c.Param("id")
	var req AdminCustomNodeAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "参数错误"})
		return
	}

	added := 0
	for _, uid := range req.UserIDs {
		_, err := db.Exec(`INSERT OR IGNORE INTO user_custom_nodes (user_id, custom_node_id) VALUES (?, ?)`,
			uid, nodeID)
		if err == nil {
			added++
		}
	}

	c.JSON(http.StatusOK, Response{Code: 0, Message: fmt.Sprintf("成功分配 %d 个用户", added)})
}

// adminRemoveCustomNodeUser 移除专线节点的某个用户
func adminRemoveCustomNodeUser(c *gin.Context) {
	nodeID := c.Param("id")
	userID := c.Param("uid")

	_, err := db.Exec("DELETE FROM user_custom_nodes WHERE custom_node_id = ? AND user_id = ?", nodeID, userID)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "移除失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, Response{Code: 0, Message: "移除成功"})
}

// adminRemoveCustomNodeAllUsers 清空专线节点的所有用户
func adminRemoveCustomNodeAllUsers(c *gin.Context) {
	nodeID := c.Param("id")
	result, err := db.Exec("DELETE FROM user_custom_nodes WHERE custom_node_id = ?", nodeID)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "清空失败: " + err.Error()})
		return
	}
	affected, _ := result.RowsAffected()
	c.JSON(http.StatusOK, Response{Code: 0, Message: fmt.Sprintf("已移除 %d 个用户", affected)})
}

// adminBatchAssignCustomNodes 批量分配（多节点 x 多用户）
func adminBatchAssignCustomNodes(c *gin.Context) {
	var req AdminCustomNodeBatchAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "参数错误"})
		return
	}

	added := 0
	for _, nid := range req.NodeIDs {
		for _, uid := range req.UserIDs {
			_, err := db.Exec(`INSERT OR IGNORE INTO user_custom_nodes (user_id, custom_node_id) VALUES (?, ?)`, uid, nid)
			if err == nil {
				added++
			}
		}
	}

	c.JSON(http.StatusOK, Response{Code: 0, Message: fmt.Sprintf("成功创建 %d 条分配记录", added)})
}

// adminBatchCancelCustomNodes 批量取消分配
func adminBatchCancelCustomNodes(c *gin.Context) {
	var req AdminCustomNodeBatchAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "参数错误"})
		return
	}

	placeholdersN := make([]string, len(req.NodeIDs))
	placeholdersU := make([]string, len(req.UserIDs))
	args := []interface{}{}
	for i, nid := range req.NodeIDs {
		placeholdersN[i] = "?"
		args = append(args, nid)
	}
	for i, uid := range req.UserIDs {
		placeholdersU[i] = "?"
		args = append(args, uid)
	}

	query := fmt.Sprintf("DELETE FROM user_custom_nodes WHERE custom_node_id IN (%s) AND user_id IN (%s)",
		strings.Join(placeholdersN, ","), strings.Join(placeholdersU, ","))
	result, err := db.Exec(query, args...)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "取消失败: " + err.Error()})
		return
	}
	affected, _ := result.RowsAffected()
	c.JSON(http.StatusOK, Response{Code: 0, Message: fmt.Sprintf("已取消 %d 条分配", affected)})
}

// ===== 辅助：获取所有用户列表（用于分配对话框） =====

// adminGetAllUsersSimple 获取简化用户列表（id, email, name）
func adminGetAllUsersSimple(c *gin.Context) {
	keyword := c.Query("keyword")

	query := "SELECT id, email, name FROM users WHERE is_admin = 0"
	args := []interface{}{}
	if keyword != "" {
		query += " AND (email LIKE ? OR name LIKE ?)"
		k := "%" + keyword + "%"
		args = append(args, k, k)
	}
	query += " ORDER BY id ASC LIMIT 500"

	rows, err := db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusOK, Response{Code: 1, Message: "查询失败"})
		return
	}
	defer rows.Close()

	type SimpleUser struct {
		ID    int    `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	users := []SimpleUser{}
	for rows.Next() {
		var u SimpleUser
		if err := rows.Scan(&u.ID, &u.Email, &u.Name); err != nil {
			continue
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, Response{Code: 0, Data: users})
}
