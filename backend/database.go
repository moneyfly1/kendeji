package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "../kendeji.db?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	if err = db.Ping(); err != nil {
		return err
	}
	log.Println("数据库连接成功")

	// 运行迁移
	if err = migrate(); err != nil {
		return err
	}

	// 确保管理员账号存在
	if err = ensureAdmin(); err != nil {
		return err
	}

	return nil
}

func migrate() error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email VARCHAR(255) NOT NULL UNIQUE,
			password VARCHAR(255) NOT NULL,
			name VARCHAR(100) DEFAULT '',
			avatar VARCHAR(500) DEFAULT '',
			balance DECIMAL(10,2) DEFAULT 0.00,
			commission_rate DECIMAL(5,4) DEFAULT 0.0000,
			commission_balance DECIMAL(10,2) DEFAULT 0.00,
			telegram_id VARCHAR(100) DEFAULT '',
			invite_code VARCHAR(50) UNIQUE,
			invited_by INTEGER,
			is_admin BOOLEAN DEFAULT 0,
			status VARCHAR(20) DEFAULT 'active',
			subscribe_token VARCHAR(64) DEFAULT '',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS plans (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(100) NOT NULL,
			description TEXT DEFAULT '',
			price DECIMAL(10,2) NOT NULL,
			cycle VARCHAR(20) DEFAULT 'monthly',
			device_limit INTEGER DEFAULT -1,
			features TEXT DEFAULT '[]',
			sort INTEGER DEFAULT 0,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS user_plans (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			plan_id INTEGER NOT NULL,
			device_limit INTEGER DEFAULT -1,
			current_devices INTEGER DEFAULT 0,
			subscription_url VARCHAR(500) DEFAULT '',
			started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			expired_at TIMESTAMP NOT NULL,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS servers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(100) NOT NULL,
			host VARCHAR(255) NOT NULL,
			port INTEGER NOT NULL,
			method VARCHAR(50) NOT NULL,
			protocol VARCHAR(50) DEFAULT 'vless',
			obfs VARCHAR(50) DEFAULT '',
			obfs_param VARCHAR(255) DEFAULT '',
			rate DECIMAL(5,2) DEFAULT 1.00,
			"group" VARCHAR(50) DEFAULT '',
			country VARCHAR(10) DEFAULT '',
			city VARCHAR(50) DEFAULT '',
			status VARCHAR(20) DEFAULT 'online',
			sort INTEGER DEFAULT 0,
			tags VARCHAR(255) DEFAULT '',
			line_type VARCHAR(20) DEFAULT 'normal',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_no VARCHAR(50) NOT NULL UNIQUE,
			user_id INTEGER NOT NULL,
			plan_id INTEGER,
			amount DECIMAL(10,2) NOT NULL,
			duration INTEGER DEFAULT 1,
			payment_method VARCHAR(50) DEFAULT '',
			trade_no VARCHAR(100) DEFAULT '',
			status VARCHAR(20) DEFAULT 'pending',
			paid_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS system_config (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			key VARCHAR(100) NOT NULL UNIQUE,
			value TEXT DEFAULT '',
			description VARCHAR(255) DEFAULT '',
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS announcements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title VARCHAR(255) NOT NULL,
			content TEXT DEFAULT '',
			sort INTEGER DEFAULT 0,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS documents (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title VARCHAR(255) NOT NULL,
			content TEXT DEFAULT '',
			category VARCHAR(50) DEFAULT 'general',
			sort INTEGER DEFAULT 0,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS tickets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			subject VARCHAR(255) NOT NULL,
			status VARCHAR(20) DEFAULT 'open',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS ticket_messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ticket_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			content TEXT NOT NULL,
			is_admin BOOLEAN DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS balance_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			type VARCHAR(20) NOT NULL,
			description VARCHAR(255) DEFAULT '',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS coupons (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(100) DEFAULT '',
			type VARCHAR(20) DEFAULT 'percent',
			value DECIMAL(10,2) NOT NULL,
			limit_use INTEGER DEFAULT -1,
			used_count INTEGER DEFAULT 0,
			limit_plan_ids TEXT DEFAULT '',
			started_at TIMESTAMP,
			expired_at TIMESTAMP,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS coupon_usages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			coupon_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			order_id INTEGER,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS payment_configs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(100) NOT NULL,
			type VARCHAR(50) NOT NULL,
			config TEXT DEFAULT '{}',
			icon VARCHAR(50) DEFAULT '',
			sort INTEGER DEFAULT 0,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS email_codes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email VARCHAR(255) NOT NULL,
			code VARCHAR(10) NOT NULL,
			type VARCHAR(20) DEFAULT 'verify',
			used INTEGER DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			expired_at TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS devices (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			user_plan_id INTEGER NOT NULL,
			device_name VARCHAR(100) DEFAULT '',
			device_type VARCHAR(50) DEFAULT '',
			client_name VARCHAR(100) DEFAULT '',
			client_version VARCHAR(50) DEFAULT '',
			user_agent TEXT DEFAULT '',
			fingerprint VARCHAR(64) DEFAULT '',
			ip_address VARCHAR(45) DEFAULT '',
			last_active_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS knowledge_categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name VARCHAR(100) NOT NULL,
			description TEXT DEFAULT '',
			sort INTEGER DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS knowledge_articles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			category_id INTEGER NOT NULL,
			title VARCHAR(255) NOT NULL,
			content TEXT NOT NULL,
			summary TEXT DEFAULT '',
			status VARCHAR(20) DEFAULT 'published',
			sort INTEGER DEFAULT 0,
			view_count INTEGER DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS invite_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			inviter_id INTEGER NOT NULL,
			invitee_id INTEGER NOT NULL,
			commission_amount REAL DEFAULT 0,
			status VARCHAR(20) DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, t := range tables {
		if _, err := db.Exec(t); err != nil {
			return err
		}
	}

	// 尝试添加 subscribe_token 列（已有表可能缺少）
	db.Exec("ALTER TABLE users ADD COLUMN subscribe_token VARCHAR(64) DEFAULT ''")

	// 尝试添加 servers 新字段
	db.Exec("ALTER TABLE servers ADD COLUMN tags VARCHAR(255) DEFAULT ''")
	db.Exec("ALTER TABLE servers ADD COLUMN line_type VARCHAR(20) DEFAULT 'normal'")
	db.Exec("ALTER TABLE servers ADD COLUMN config TEXT DEFAULT ''")
	db.Exec("ALTER TABLE servers ADD COLUMN is_manual BOOLEAN DEFAULT 0")
	db.Exec("ALTER TABLE servers ADD COLUMN is_active BOOLEAN DEFAULT 1")
	db.Exec("ALTER TABLE servers ADD COLUMN source_index INTEGER DEFAULT 0")
	db.Exec("ALTER TABLE servers ADD COLUMN latency INTEGER DEFAULT 0")
	db.Exec("ALTER TABLE servers ADD COLUMN last_test TIMESTAMP")

	// 尝试添加 orders 新字段
	db.Exec("ALTER TABLE orders ADD COLUMN duration INTEGER DEFAULT 1")
	db.Exec("ALTER TABLE orders ADD COLUMN trade_no VARCHAR(100) DEFAULT ''")

	// 邮件队列表
	db.Exec(`CREATE TABLE IF NOT EXISTS email_queue (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		to_email VARCHAR(255) NOT NULL,
		subject VARCHAR(500) NOT NULL,
		content TEXT NOT NULL,
		content_type VARCHAR(20) DEFAULT 'html',
		email_type VARCHAR(50) DEFAULT 'general',
		status VARCHAR(20) DEFAULT 'pending',
		retry_count INTEGER DEFAULT 0,
		max_retries INTEGER DEFAULT 3,
		sent_at TIMESTAMP,
		error_message TEXT DEFAULT '',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)

	// 邮件模板表
	db.Exec(`CREATE TABLE IF NOT EXISTS email_templates (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name VARCHAR(100) NOT NULL UNIQUE,
		subject VARCHAR(500) NOT NULL,
		content TEXT NOT NULL,
		variables TEXT DEFAULT '[]',
		is_active BOOLEAN DEFAULT 1,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)

	// 专线节点表
	db.Exec(`CREATE TABLE IF NOT EXISTS custom_nodes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name VARCHAR(100) NOT NULL,
		display_name VARCHAR(100) DEFAULT '',
		protocol VARCHAR(50) DEFAULT 'vmess',
		config TEXT DEFAULT '{}',
		raw_link TEXT DEFAULT '',
		status VARCHAR(20) DEFAULT 'active',
		is_active BOOLEAN DEFAULT 1,
		latency INTEGER DEFAULT 0,
		expire_time TIMESTAMP,
		follow_user_expire BOOLEAN DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	// 专线节点-用户关联表
	db.Exec(`CREATE TABLE IF NOT EXISTS user_custom_nodes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		custom_node_id INTEGER NOT NULL,
		subscription_type VARCHAR(20) DEFAULT 'both',
		expires_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(user_id, custom_node_id)
	)`)

	// 创建索引
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)",
		"CREATE INDEX IF NOT EXISTS idx_users_invite_code ON users(invite_code)",
		"CREATE INDEX IF NOT EXISTS idx_user_plans_user_id ON user_plans(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_orders_order_no ON orders(order_no)",
		"CREATE INDEX IF NOT EXISTS idx_tickets_user_id ON tickets(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_ticket_messages_ticket_id ON ticket_messages(ticket_id)",
		"CREATE INDEX IF NOT EXISTS idx_balance_logs_user_id ON balance_logs(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_devices_user_id ON devices(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_devices_user_plan_id ON devices(user_plan_id)",
		"CREATE INDEX IF NOT EXISTS idx_system_config_key ON system_config(key)",
		"CREATE INDEX IF NOT EXISTS idx_email_codes_email ON email_codes(email)",
		"CREATE INDEX IF NOT EXISTS idx_email_codes_email_code ON email_codes(email, code, type)",
		"CREATE INDEX IF NOT EXISTS idx_custom_nodes_status ON custom_nodes(status)",
		"CREATE INDEX IF NOT EXISTS idx_user_custom_nodes_user ON user_custom_nodes(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_user_custom_nodes_node ON user_custom_nodes(custom_node_id)",
		"CREATE INDEX IF NOT EXISTS idx_servers_line_type ON servers(line_type)",
		"CREATE INDEX IF NOT EXISTS idx_servers_status ON servers(status)",
		"CREATE INDEX IF NOT EXISTS idx_email_queue_status ON email_queue(status)",
		"CREATE INDEX IF NOT EXISTS idx_email_queue_email_type ON email_queue(email_type)",
		"CREATE INDEX IF NOT EXISTS idx_email_templates_name ON email_templates(name)",
	}
	for _, idx := range indexes {
		db.Exec(idx)
	}

	log.Println("数据库迁移完成")
	return nil
}

func ensureAdmin() error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", "admin@kendeji.io").Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		hash, err := hashPassword("admin123")
		if err != nil {
			return err
		}
		inviteCode := generateInviteCode()
		token := generateRandomString(32)
		_, err = db.Exec(`INSERT INTO users (email, password, name, is_admin, invite_code, subscribe_token, status)
			VALUES (?, ?, ?, 1, ?, ?, 'active')`,
			"admin@kendeji.io", hash, "管理员", inviteCode, token)
		if err != nil {
			return err
		}
		log.Println("管理员账号已创建: admin@kendeji.io / admin123")
	}

	// 确保默认套餐存在
	var planCount int
	if planCount == 0 {
		type planDef struct {
			name, desc, features string
			price                float64
			devices, sort        int
		}
		defaultPlans := []planDef{
			{"吮指原味鸡", "入门体验", `["全球节点接入","基础线路","邮件支持"]`, 35, 1, 1},
			{"香辣鸡腿堡", "标准套餐", `["全球节点接入","优化线路","在线支持","流媒体解锁"]`, 70, 3, 2},
			{"三根奶酪棒", "进阶体验", `["全球节点接入","专线线路优化","优先技术支持","流媒体解锁","ChatGPT 解锁"]`, 105, 5, 3},
			{"全家桶", "家庭共享", `["全球节点接入","专线线路优化","VIP 技术支持","全平台解锁","独享IP可选"]`, 150, 8, 4},
			{"畅选桶", "极致畅享", `["全球节点接入","顶级线路优化","VIP 专属支持","全平台解锁","独享IP","定制化服务"]`, 300, -1, 5},
		}
		for _, p := range defaultPlans {
			db.Exec(`INSERT INTO plans (name, description, price, device_limit, features, sort, status) VALUES (?,?,?,?,?,?,'active')`,
				p.name, p.desc, p.price, p.devices, p.features, p.sort)
		}
		log.Println("默认套餐已创建")
	}

	// 确保默认系统配置存在
	defaultConfigs := map[string][2]string{
		"site_name":        {"肯の机", "网站名称"},
		"site_url":         {"https://kendeji.io", "网站地址"},
		"site_description": {"肯の机，不将就", "网站描述"},
		"currency":         {"CNY", "货币"},
		"currency_symbol":  {"￥", "货币符号"},
		"tos_content":      {"# 服务条款\n\n请遵守相关法律法规。", "服务条款"},
		"privacy_content":  {"# 隐私政策\n\n我们重视您的隐私。", "隐私政策"},
		"site_contact":     {"Telegram: @kendeji_support", "售后联系方式"},
		// 邮件通知开关
		"email_notify_order_paid":          {"1", "订单支付通知"},
		"email_notify_welcome":             {"1", "欢迎邮件"},
		"email_notify_expiry_reminder":     {"1", "到期提醒"},
		"email_notify_subscription_reset":  {"1", "订阅重置通知"},
		"email_notify_password_changed":    {"1", "密码修改通知"},
		"email_notify_subscription_info":   {"1", "订阅信息邮件"},
		// 节点采集配置
		"collect_urls":            {"", "采集订阅地址(换行分隔)"},
		"collect_filter_keywords": {"", "过滤关键词(换行分隔)"},
		"collect_enable_schedule": {"0", "启用定时采集"},
		"collect_interval":        {"3600", "采集间隔(秒)"},
		"collect_last_update":     {"", "上次采集时间"},
	}
	for k, v := range defaultConfigs {
		db.Exec(`INSERT OR IGNORE INTO system_config (key, value, description) VALUES (?, ?, ?)`, k, v[0], v[1])
	}

	return nil
}
