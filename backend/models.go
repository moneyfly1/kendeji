package main



// User 用户模型
type User struct {
	ID                int     `json:"id"`
	Email             string  `json:"email"`
	Password          string  `json:"-"`
	Name              string  `json:"name"`
	Avatar            string  `json:"avatar"`
	Balance           float64 `json:"balance"`
	CommissionRate    float64 `json:"commission_rate"`
	CommissionBalance float64 `json:"commission_balance"`
	TelegramID        string  `json:"telegram_id"`
	InviteCode        string  `json:"invite_code"`
	InvitedBy         *int    `json:"invited_by"`
	IsAdmin           bool    `json:"is_admin"`
	Status            string  `json:"status"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
}

// Plan 套餐模型
type Plan struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Cycle       string   `json:"cycle"`
	DeviceLimit int      `json:"device_limit"`
	Features    []string `json:"features"`
	Sort        int      `json:"sort"`
	Status      string   `json:"status"`
	CreatedAt   string   `json:"created_at"`
}

// UserPlan 用户套餐
type UserPlan struct {
	ID             int    `json:"id"`
	UserID         int    `json:"user_id"`
	PlanID         int    `json:"plan_id"`
	DeviceLimit    int    `json:"device_limit"`
	CurrentDevices int    `json:"current_devices"`
	SubscriptionURL string `json:"subscription_url"`
	StartedAt      string `json:"started_at"`
	ExpiredAt      string `json:"expired_at"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// Server 服务器模型
type Server struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Method      string `json:"method"`
	Protocol    string `json:"protocol"`
	Obfs        string `json:"obfs"`
	ObfsParam   string `json:"obfs_param"`
	Group       string `json:"group"`
	Country     string `json:"country"`
	City        string `json:"city"`
	Status      string `json:"status"`
	Sort        int    `json:"sort"`
	Tags        string `json:"tags"`
	LineType    string `json:"line_type"`
	Config      string `json:"config"`
	IsManual    bool   `json:"is_manual"`
	IsActive    bool   `json:"is_active"`
	SourceIndex int    `json:"source_index"`
	Latency     int    `json:"latency"`
	LastTest    string `json:"last_test"`
	CreatedAt   string `json:"created_at"`
}

// CustomNode 专线节点模型
type CustomNode struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	DisplayName      string `json:"display_name"`
	Protocol         string `json:"protocol"`
	Config           string `json:"config"`
	RawLink          string `json:"raw_link"`
	Status           string `json:"status"`
	IsActive         bool   `json:"is_active"`
	Latency          int    `json:"latency"`
	ExpireTime       string `json:"expire_time"`
	FollowUserExpire bool   `json:"follow_user_expire"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
	// 关联查询用
	AssignedUsers int `json:"assigned_users,omitempty"`
}

// UserCustomNode 用户-专线节点关联
type UserCustomNode struct {
	ID               int    `json:"id"`
	UserID           int    `json:"user_id"`
	CustomNodeID     int    `json:"custom_node_id"`
	SubscriptionType string `json:"subscription_type"`
	ExpiresAt        string `json:"expires_at"`
	CreatedAt        string `json:"created_at"`
	// 关联查询用
	UserEmail    string `json:"user_email,omitempty"`
	UserName     string `json:"user_name,omitempty"`
	NodeName     string `json:"node_name,omitempty"`
}

// Order 订单模型
type Order struct {
	ID            int     `json:"id"`
	OrderNo       string  `json:"order_no"`
	UserID        int     `json:"user_id"`
	PlanID        *int    `json:"plan_id"`
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
	Status        string  `json:"status"`
	PaidAt        string  `json:"paid_at"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

// Announcement 公告
type Announcement struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Sort      int    `json:"sort"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// Document 文档
type Document struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Category  string `json:"category"`
	Sort      int    `json:"sort"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// Ticket 工单
type Ticket struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	Subject   string `json:"subject"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// TicketMessage 工单消息
type TicketMessage struct {
	ID        int    `json:"id"`
	TicketID  int    `json:"ticket_id"`
	UserID    int    `json:"user_id"`
	Content   string `json:"content"`
	IsAdmin   bool   `json:"is_admin"`
	CreatedAt string `json:"created_at"`
}

// BalanceLog 余额日志
type BalanceLog struct {
	ID          int     `json:"id"`
	UserID      int     `json:"user_id"`
	Amount      float64 `json:"amount"`
	Type        string  `json:"type"`
	Description string  `json:"description"`
	CreatedAt   string  `json:"created_at"`
}

// SystemConfig 系统配置
type SystemConfig struct {
	ID          int    `json:"id"`
	Key         string `json:"key"`
	Value       string `json:"value"`
	Description string `json:"description"`
	UpdatedAt   string `json:"updated_at"`
}

// ---- 请求/响应结构体 ----

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type RegisterRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=6"`
	Name       string `json:"name"`
	InviteCode string `json:"invite_code"`
	Code       string `json:"code"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

type BuyPlanRequest struct {
	PlanID        int    `json:"plan_id" binding:"required"`
	PaymentMethod string `json:"payment_method"`
	Duration      int    `json:"duration"`
	CouponCode    string `json:"coupon_code"`
}

type CreateTicketRequest struct {
	Subject string `json:"subject" binding:"required"`
	Content string `json:"content"`
}

type TicketMessageRequest struct {
	Content string `json:"content" binding:"required"`
}

type SendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type NotifySettingsRequest struct {
	TelegramID string `json:"telegram_id"`
}

type BindEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required"`
}

// 管理员请求
type AdminUserRequest struct {
	Email          string  `json:"email"`
	Password       string  `json:"password"`
	Name           string  `json:"name"`
	Balance        float64 `json:"balance"`
	CommissionRate float64 `json:"commission_rate"`
	IsAdmin        bool    `json:"is_admin"`
	Status         string  `json:"status"`
}

type AdminPlanRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Price       float64  `json:"price" binding:"required"`
	Cycle       string   `json:"cycle"`
	DeviceLimit int      `json:"device_limit"`
	Features    []string `json:"features"`
	Sort        int      `json:"sort"`
	Status      string   `json:"status"`
}

type AdminServerRequest struct {
	Name      string `json:"name" binding:"required"`
	Host      string `json:"host" binding:"required"`
	Port      int    `json:"port" binding:"required"`
	Method    string `json:"method"`
	Protocol  string `json:"protocol"`
	Obfs      string `json:"obfs"`
	ObfsParam string `json:"obfs_param"`
	Group     string `json:"group"`
	Country   string `json:"country"`
	City      string `json:"city"`
	Status    string `json:"status"`
	Sort      int    `json:"sort"`
	Tags      string `json:"tags"`
	LineType  string `json:"line_type"`
	Config    string `json:"config"`
	IsManual  int    `json:"is_manual"`
}

type AdminAnnouncementRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
	Sort    int    `json:"sort"`
	Status  string `json:"status"`
}

type AdminDocumentRequest struct {
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Sort     int    `json:"sort"`
	Status   string `json:"status"`
}

type AdminOrderUpdateRequest struct {
	Status string `json:"status" binding:"required"`
}

type AdminConfigUpdateRequest struct {
	Items []ConfigItem `json:"items" binding:"required"`
}

type ConfigItem struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value"`
}

// 统一响应
type Response struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

// 分页响应
type PaginatedResponse struct {
	Code     int         `json:"code"`
	Data     interface{} `json:"data"`
	Message  string      `json:"message"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// JWT Claims
type JWTClaims struct {
	UserID  int    `json:"user_id"`
	Email   string `json:"email"`
	IsAdmin bool   `json:"is_admin"`
}

// 仪表盘统计
type DashboardStats struct {
	TotalUsers          int     `json:"total_users"`
	TodayNewUsers       int     `json:"today_new_users"`
	TotalRevenue        float64 `json:"total_revenue"`
	TodayRevenue        float64 `json:"today_revenue"`
	MonthRevenue        float64 `json:"month_revenue"`
	TotalOrders         int     `json:"total_orders"`
	PendingOrders       int     `json:"pending_orders"`
	ActiveSubscriptions int     `json:"active_subscriptions"`
	TotalServers        int     `json:"total_servers"`
	OnlineServers       int     `json:"online_servers"`
	OpenTickets         int     `json:"open_tickets"`
}

// 订阅信息
type SubscribeInfo struct {
	ID              int    `json:"id"`
	PlanID          int    `json:"plan_id"`
	PlanName        string `json:"plan_name"`
	DeviceLimit     int    `json:"device_limit"`
	CurrentDevices  int    `json:"current_devices"`
	ExpiredAt       string `json:"expired_at"`
	Status          string `json:"status"`
	SubscribeToken  string `json:"subscribe_token"`
}

// Device 设备记录
type Device struct {
	ID            int    `json:"id"`
	UserID        int    `json:"user_id"`
	UserPlanID    int    `json:"user_plan_id"`
	DeviceName    string `json:"device_name"`
	DeviceType    string `json:"device_type"`
	ClientName    string `json:"client_name"`
	ClientVersion string `json:"client_version"`
	IPAddress     string `json:"ip_address"`
	UserAgent     string `json:"user_agent"`
	Fingerprint   string `json:"fingerprint"`
	LastSeenAt    string `json:"last_seen_at"`
	CreatedAt     string `json:"created_at"`
}

// 管理员订阅请求
type AdminSubscriptionRequest struct {
	UserID      int    `json:"user_id" binding:"required"`
	PlanID      int    `json:"plan_id" binding:"required"`
	DeviceLimit int    `json:"device_limit"`
	ExpiredAt   string `json:"expired_at" binding:"required"`
	Status      string `json:"status"`
}

// 推广统计
type AffiliateCount struct {
	TotalInvites     int     `json:"total_invites"`
	TotalCommission  float64 `json:"total_commission"`
	PendingCommission float64 `json:"pending_commission"`
}

// 推广列表项
type AffiliateItem struct {
	ID           int     `json:"id"`
	InviteeID    int     `json:"invitee_id"`
	InviteeEmail string  `json:"invitee_email"`
	Commission   float64 `json:"commission"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"created_at"`
}

// 工单详情（含消息）
type TicketDetail struct {
	ID        int           `json:"id"`
	Subject   string        `json:"subject"`
	Status    string        `json:"status"`
	CreatedAt string        `json:"created_at"`
	UpdatedAt string        `json:"updated_at"`
	Messages  []interface{} `json:"messages"`
}

// Coupon 优惠券
type Coupon struct {
	ID           int     `json:"id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	Value        float64 `json:"value"`
	LimitUse     int     `json:"limit_use"`
	UsedCount    int     `json:"used_count"`
	LimitPlanIDs string  `json:"limit_plan_ids"`
	StartedAt    string  `json:"started_at"`
	ExpiredAt    string  `json:"expired_at"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"created_at"`
}

// PaymentConfig 支付配置
type PaymentConfig struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Config    string `json:"config"`
	Icon      string `json:"icon"`
	Sort      int    `json:"sort"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// KnowledgeCategory 知识库分类
type KnowledgeCategory struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Sort      int    `json:"sort"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// KnowledgeArticle 知识库文章
type KnowledgeArticle struct {
	ID         int    `json:"id"`
	CategoryID int    `json:"category_id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	Sort       int    `json:"sort"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}


// 管理员请求 - 优惠券
type AdminCouponRequest struct {
	Code         string  `json:"code" binding:"required"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	Value        float64 `json:"value" binding:"required"`
	LimitUse     int     `json:"limit_use"`
	LimitPlanIDs string  `json:"limit_plan_ids"`
	StartedAt    string  `json:"started_at"`
	ExpiredAt    string  `json:"expired_at"`
	Status       string  `json:"status"`
}

// 管理员请求 - 支付配置
type AdminPaymentConfigRequest struct {
	Name   string `json:"name" binding:"required"`
	Type   string `json:"type" binding:"required"`
	Config string `json:"config"`
	Icon   string `json:"icon"`
	Sort   int    `json:"sort"`
	Status string `json:"status"`
}

// 订单详情（含套餐名）
type OrderDetail struct {
	ID            int     `json:"id"`
	OrderNo       string  `json:"order_no"`
	UserID        int     `json:"user_id"`
	UserEmail     string  `json:"user_email"`
	PlanID        *int    `json:"plan_id"`
	PlanName      string  `json:"plan_name"`
	Amount        float64 `json:"amount"`
	PaymentMethod string  `json:"payment_method"`
	Status        string  `json:"status"`
	PaidAt        string  `json:"paid_at"`
	CreatedAt     string  `json:"created_at"`
}

// ===== 专线节点请求结构体 =====

// AdminCustomNodeRequest 创建/编辑专线节点
type AdminCustomNodeRequest struct {
	Name             string `json:"name" binding:"required"`
	DisplayName      string `json:"display_name"`
	Protocol         string `json:"protocol"`
	Config           string `json:"config"`
	RawLink          string `json:"raw_link"`
	Status           string `json:"status"`
	ExpireTime       string `json:"expire_time"`
	FollowUserExpire bool   `json:"follow_user_expire"`
}

// AdminCustomNodeImportRequest 批量导入专线节点
type AdminCustomNodeImportRequest struct {
	Links string `json:"links" binding:"required"`
}

// AdminCustomNodeAssignRequest 分配用户
type AdminCustomNodeAssignRequest struct {
	UserIDs []int `json:"user_ids" binding:"required"`
}

// AdminCustomNodeBatchAssignRequest 批量分配（多节点多用户）
type AdminCustomNodeBatchAssignRequest struct {
	NodeIDs []int `json:"node_ids" binding:"required"`
	UserIDs []int `json:"user_ids" binding:"required"`
}

// AdminBatchIDsRequest 通用批量ID请求
type AdminBatchIDsRequest struct {
	IDs []int `json:"ids" binding:"required"`
}

// AdminServerFilterRequest 节点筛选参数（query string）
type AdminServerFilterRequest struct {
	Keyword  string `form:"keyword"`
	Country  string `form:"country"`
	Status   string `form:"status"`
	LineType string `form:"line_type"`
	IsManual string `form:"is_manual"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

