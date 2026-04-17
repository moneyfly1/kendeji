package main

import (
	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// JWT认证中间件
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			fail(c, 401, "未提供认证信息")
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenStr == authHeader {
			fail(c, 401, "认证格式错误")
			c.Abort()
			return
		}

		claims, err := parseJWT(tokenStr)
		if err != nil {
			fail(c, 401, "认证已过期或无效")
			c.Abort()
			return
		}

		// 检查用户状态
		var status string
		err = db.QueryRow("SELECT status FROM users WHERE id = ?", claims.UserID).Scan(&status)
		if err != nil || status != "active" {
			fail(c, 401, "账号已被禁用")
			c.Abort()
			return
		}

		c.Set("claims", claims)
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("is_admin", claims.IsAdmin)
		c.Next()
	}
}

// 管理员权限中间件
func adminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, exists := c.Get("is_admin")
		if !exists || !isAdmin.(bool) {
			fail(c, 403, "无管理员权限")
			c.Abort()
			return
		}
		c.Next()
	}
}

// 请求日志中间件
func loggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		log.Printf("[%s] %s %s %d %v", method, path, c.ClientIP(), status, latency)
	}
}

// 获取当前用户ID
func getUserID(c *gin.Context) int {
	id, _ := c.Get("user_id")
	return id.(int)
}
