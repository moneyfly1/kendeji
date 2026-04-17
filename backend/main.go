package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库
	if err := initDB(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	// 启动定时任务调度器
	startScheduler()

	// 设置 Gin 模式
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// CORS 配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
	}))

	// ========== 公开路由 ==========
	v1 := r.Group("/v1")
	{
		// 认证
		auth := v1.Group("/auth")
		{
			auth.POST("/login", handleLogin)
			auth.POST("/register", handleRegister)
			auth.POST("/send-code", handleSendCode)
			auth.POST("/forgot-password", handleForgotPassword)
		}

		// 公共接口
		common := v1.Group("/common")
		{
			common.GET("/config", getSystemConfig)
			common.GET("/plans", getPlans)
			common.GET("/announcements", getPublicAnnouncements)
			common.GET("/documents", getPublicDocuments)
			common.GET("/document/:id", getDocumentDetail)
			common.GET("/tos", getTos)
			common.GET("/privacy", getPrivacy)
			common.GET("/payment-methods", getActivePaymentMethods)

			// 知识库
			common.GET("/knowledge/categories", getKnowledgeCategories)
			common.GET("/knowledge/articles", getKnowledgeArticles)
			common.GET("/knowledge/article/:id", getKnowledgeArticle)
		}
	}

	// ========== 需要认证的用户路由 ==========
	user := v1.Group("/user")
	user.Use(authMiddleware())
	{
		// 用户信息
		user.GET("/info", getUserInfo)
		user.PUT("/info", updateUserInfo)
		user.POST("/change-password", changePassword)
		user.POST("/logout", handleLogout)

		// 订阅
		user.GET("/subscribe", getSubscribe)
		user.GET("/subscribe/url", getSubscribeURL)
		user.POST("/subscribe/reset-token", resetSubscribeToken)

		// 服务器
		user.GET("/server", getServers)



		// 购买
		user.POST("/buy", buyPlan)
		user.GET("/orders", getOrders)
		user.GET("/order/:id", getOrderDetail)

		// 钱包
		user.GET("/wallet", getWalletInfo)
		user.POST("/wallet/recharge", rechargeWallet)
		user.POST("/wallet/withdraw", withdrawCommission)
		user.GET("/wallet/logs", getBalanceLogs)

		// 推介
		user.GET("/affiliate", getAffiliateInfo)
		user.GET("/affiliate/records", getAffiliateRecords)

		// 工单
		user.GET("/tickets", getTickets)
		user.POST("/ticket", createTicket)
		user.GET("/ticket/:id", getTicketDetail)
		user.POST("/ticket/:id/message", sendTicketMessage)
		user.POST("/ticket/:id/close", closeTicket)

		// 通知设置
		user.POST("/notify-settings", updateNotifySettings)
	}

	// ========== 管理员路由 ==========
	admin := v1.Group("/admin")
	admin.Use(authMiddleware(), adminMiddleware())
	{
		// 仪表盘
		admin.GET("/dashboard", adminDashboard)

		// 用户管理
		admin.GET("/users", adminGetUsers)
		admin.GET("/user/:id", adminGetUser)
		admin.PUT("/user/:id", adminUpdateUser)
		admin.DELETE("/user/:id", adminDeleteUser)

		// 套餐管理
		admin.GET("/plans", adminGetPlans)
		admin.POST("/plan", adminCreatePlan)
		admin.PUT("/plan/:id", adminUpdatePlan)
		admin.DELETE("/plan/:id", adminDeletePlan)

		// 服务器管理
		admin.GET("/servers", adminGetServers)
		admin.POST("/server", adminCreateServer)
		admin.PUT("/server/:id", adminUpdateServer)
		admin.DELETE("/server/:id", adminDeleteServer)

		// 订单管理
		admin.GET("/orders", adminGetOrders)
		admin.PUT("/order/:id", adminUpdateOrder)

		// 公告管理
		admin.GET("/announcements", adminGetAnnouncements)
		admin.POST("/announcement", adminCreateAnnouncement)
		admin.PUT("/announcement/:id", adminUpdateAnnouncement)
		admin.DELETE("/announcement/:id", adminDeleteAnnouncement)

		// 文档管理
		admin.GET("/documents", adminGetDocuments)
		admin.POST("/document", adminCreateDocument)
		admin.PUT("/document/:id", adminUpdateDocument)
		admin.DELETE("/document/:id", adminDeleteDocument)

		// 工单管理
		admin.GET("/tickets", adminGetTickets)
		admin.GET("/ticket/:id", adminGetTicketDetail)
		admin.POST("/ticket/:id/reply", adminReplyTicket)
		admin.POST("/ticket/:id/close", adminCloseTicket)

		// 系统配置
		admin.GET("/config", adminGetConfig)
		admin.PUT("/config", adminUpdateConfig)

		// 优惠券管理
		admin.GET("/coupons", adminGetCoupons)
		admin.POST("/coupon", adminCreateCoupon)
		admin.PUT("/coupon/:id", adminUpdateCoupon)
		admin.DELETE("/coupon/:id", adminDeleteCoupon)

		// 支付配置管理
		admin.GET("/payment-configs", adminGetPaymentConfigs)
		admin.POST("/payment-config", adminCreatePaymentConfig)
		admin.PUT("/payment-config/:id", adminUpdatePaymentConfig)
		admin.DELETE("/payment-config/:id", adminDeletePaymentConfig)

		// 订阅管理
		admin.GET("/subscriptions", adminGetSubscriptions)
		admin.POST("/subscription", adminCreateSubscription)
		admin.PUT("/subscription/:id", adminUpdateSubscription)
		admin.DELETE("/subscription/:id", adminDeleteSubscription)
		admin.POST("/subscription/:id/extend", adminExtendSubscription)
		admin.POST("/subscription/:id/reset", adminResetUserSubscription)
		admin.POST("/subscription/:id/send-email", adminSendSubscriptionEmail)
		admin.POST("/subscription/:id/clear-devices", adminClearUserDevices)
		admin.POST("/subscription/:id/device-limit", adminSetDeviceLimit)

		// 用户操作
		admin.POST("/user/:id/disable", adminDisableUser)
		admin.POST("/user/:id/enable", adminEnableUser)
		admin.POST("/user/:id/impersonate", adminImpersonateUser)

		// 节点采集
		admin.POST("/nodes/collect", adminCollectNodes)
		admin.POST("/nodes/import", adminImportNodes)
		admin.POST("/nodes/auto-collect", adminAutoCollect)
		admin.GET("/nodes/collect-config", adminGetCollectConfig)
		admin.PUT("/nodes/collect-config", adminUpdateCollectConfig)

		// 批量操作
		admin.POST("/users/batch", adminBatchUsers)
		admin.POST("/orders/batch", adminBatchOrders)
		admin.POST("/servers/batch", adminBatchServers)

		// 邮件测试
		admin.POST("/test-email", adminTestEmail)

		// 邮件队列
		admin.GET("/email-queue", adminGetEmailQueueList)
		admin.POST("/email-queue/:id/retry", adminRetryEmail)
		admin.GET("/email-queue/stats", adminGetEmailQueueStats)

		// 知识库管理
		admin.GET("/knowledge/categories", adminGetKnowledgeCategories)
		admin.POST("/knowledge/category", adminCreateKnowledgeCategory)
		admin.PUT("/knowledge/category/:id", adminUpdateKnowledgeCategory)
		admin.DELETE("/knowledge/category/:id", adminDeleteKnowledgeCategory)
		admin.GET("/knowledge/articles", adminGetKnowledgeArticles)
		admin.POST("/knowledge/article", adminCreateKnowledgeArticle)
		admin.PUT("/knowledge/article/:id", adminUpdateKnowledgeArticle)
		admin.DELETE("/knowledge/article/:id", adminDeleteKnowledgeArticle)

		// 专线节点管理
		admin.GET("/custom-nodes", adminGetCustomNodes)
		admin.POST("/custom-node", adminCreateCustomNode)
		admin.PUT("/custom-node/:id", adminUpdateCustomNode)
		admin.DELETE("/custom-node/:id", adminDeleteCustomNode)
		admin.POST("/custom-nodes/batch-delete", adminBatchDeleteCustomNodes)
		admin.POST("/custom-nodes/import", adminImportCustomNodes)
		admin.POST("/custom-nodes/batch-assign", adminBatchAssignCustomNodes)
		admin.POST("/custom-nodes/batch-cancel", adminBatchCancelCustomNodes)

		// 专线节点用户分配
		admin.GET("/custom-node/:id/users", adminGetCustomNodeUsers)
		admin.POST("/custom-node/:id/users", adminAssignCustomNodeUsers)
		admin.DELETE("/custom-node/:id/user/:uid", adminRemoveCustomNodeUser)
		admin.DELETE("/custom-node/:id/users", adminRemoveCustomNodeAllUsers)

		// 用户简化列表（用于分配对话框）
		admin.GET("/users-simple", adminGetAllUsersSimple)
	}

	// 支付回调（无需认证，支持GET和POST）
	v1.POST("/payment/callback", paymentCallback)
	v1.GET("/payment/callback", paymentCallback)

	// 订阅链接（通过 token 认证）
	r.GET("/sub/:token", handleSubscription)

	// 静态文件服务（前端）
	r.Static("/static", "../frontend/dist/static")
	r.Static("/assets", "../frontend/dist/assets")
	r.StaticFile("/favicon.ico", "../frontend/dist/favicon.ico")
	r.NoRoute(func(c *gin.Context) {
		c.File("../frontend/dist/index.html")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("肯の机 服务启动在 :%s", port)
	r.Run(":" + port)
}
