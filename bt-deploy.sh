#!/bin/bash
# ============================================
# 肯の机 宝塔面板一键部署脚本
# ============================================
# 支持：Ubuntu/Debian/CentOS/Rocky Linux + 宝塔面板
# ============================================

set +e

RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'; BLUE='\033[0;34m'; NC='\033[0m'
PROJECT_DIR=""
DOMAIN=""
GO_VERSION="1.21.5"
NODE_VERSION="18"
SERVICE_NAME="kendeji"
LOG_FILE="/tmp/kendeji_bt_$(date +%Y%m%d_%H%M%S).log"

log() { echo -e "${GREEN}[$(date +'%H:%M:%S')] $1${NC}" | tee -a "$LOG_FILE"; }
warn() { echo -e "${YELLOW}[WARN] $1${NC}" | tee -a "$LOG_FILE"; }
error() { echo -e "${RED}[ERROR] $1${NC}" | tee -a "$LOG_FILE"; }
step() { echo -e "${BLUE}[STEP] $1${NC}" | tee -a "$LOG_FILE"; }

check_root() { [[ "$EUID" -ne 0 ]] && { error "请使用 root 运行: sudo bash $0"; exit 1; }; }

detect_os() {
    [ -f /etc/os-release ] && { . /etc/os-release; OS=$ID; log "系统: $OS $VERSION_ID"; } || { error "无法检测系统"; exit 1; }
}

check_bt_panel() {
    [ -d "/www/server" ] && { log "检测到宝塔面板"; return 0; } || { warn "未检测到宝塔面板"; return 1; }
}

persist_path() {
    local dir="$1"; [[ -z "$dir" ]] && return
    export PATH="$PATH:$dir"
    for f in ~/.bashrc /etc/profile; do grep -q "$dir" "$f" 2>/dev/null || echo "export PATH=\$PATH:$dir" >> "$f"; done
}

# --- Go 环境 ---
find_go_path() {
    command -v go &>/dev/null && { dirname "$(which go)"; return 0; }
    local bt_go; bt_go=$(find /usr/local/btgojdk -name "go" -type f 2>/dev/null | grep bin/go | head -1)
    [[ -n "$bt_go" ]] && { dirname "$bt_go"; return 0; }
    [[ -f "/usr/local/go/bin/go" ]] && { echo "/usr/local/go/bin"; return 0; }
    return 1
}

install_go() {
    local go_dir; go_dir=$(find_go_path)
    if [[ -n "$go_dir" ]] && [[ -f "$go_dir/go" ]]; then
        persist_path "$go_dir"; log "Go 已安装: $(go version)"; return 0
    fi
    step "安装 Go $GO_VERSION..."
    local arch; arch=$(uname -m)
    case $arch in x86_64) arch="amd64";; aarch64|arm64) arch="arm64";; *) error "不支持: $arch"; exit 1;; esac
    cd /tmp
    wget -q "https://go.dev/dl/go${GO_VERSION}.linux-${arch}.tar.gz" -O go.tar.gz || { error "下载失败"; exit 1; }
    rm -rf /usr/local/go; tar -C /usr/local -xzf go.tar.gz; rm go.tar.gz
    persist_path "/usr/local/go/bin"
    export GOPROXY=https://goproxy.cn,direct
    log "Go 安装成功"
}

# --- Node.js 环境 ---
find_node_path() {
    command -v node &>/dev/null && { dirname "$(which node)"; return 0; }
    local bt_node; bt_node=$(find /www/server/nodejs -name "node" -type f 2>/dev/null | grep -E "v(18|19|20|21|22)" | grep bin/node | head -1)
    [[ -n "$bt_node" ]] && { dirname "$bt_node"; return 0; }
    [[ -f "/usr/local/nodejs/bin/node" ]] && { echo "/usr/local/nodejs/bin"; return 0; }
    return 1
}

install_node() {
    local node_dir; node_dir=$(find_node_path)
    if [[ -n "$node_dir" ]] && [[ -f "$node_dir/node" ]]; then
        persist_path "$node_dir"
        local ver; ver=$(node -v | cut -d. -f1 | tr -d 'v')
        [[ "$ver" -ge 16 ]] && { log "Node.js 已安装: $(node -v)"; return 0; }
    fi
    step "安装 Node.js $NODE_VERSION..."
    local arch; arch=$(uname -m); local na
    case $arch in x86_64) na="x64";; aarch64|arm64) na="arm64";; *) na="x64";; esac
    cd /tmp
    wget -q "https://nodejs.org/dist/v${NODE_VERSION}.20.4/node-v${NODE_VERSION}.20.4-linux-${na}.tar.xz" -O node.tar.xz || { error "下载失败"; exit 1; }
    mkdir -p /usr/local/nodejs; tar -xJf node.tar.xz --strip-components=1 -C /usr/local/nodejs; rm node.tar.xz
    persist_path "/usr/local/nodejs/bin"
    npm config set registry https://registry.npmmirror.com 2>/dev/null
    log "Node.js 安装成功"
}

# --- 项目部署 ---
get_domain() {
    [[ -z "$DOMAIN" ]] && read -p "请输入域名: " DOMAIN
    [[ -z "$DOMAIN" ]] && { error "域名不能为空"; exit 1; }
    PROJECT_DIR="/www/wwwroot/${DOMAIN}"
    log "域名: $DOMAIN | 目录: $PROJECT_DIR"
}

deploy_project() {
    step "部署项目..."
    if [ -d "$PROJECT_DIR" ] && [ -f "$PROJECT_DIR/backend/main.go" ]; then
        log "项目已存在，跳过克隆"
    else
        mkdir -p "$(dirname "$PROJECT_DIR")"
        git clone --depth 1 "https://github.com/YOUR_USERNAME/kendeji-clone.git" "$PROJECT_DIR" || { error "克隆失败"; exit 1; }
    fi
    cd "$PROJECT_DIR" || exit 1

    # 编译后端
    step "编译后端..."
    export CGO_ENABLED=1 GOPROXY=https://goproxy.cn,direct
    cd backend
    go mod download && go build -ldflags="-s -w" -trimpath -o kendeji-server . || { error "后端编译失败"; exit 1; }
    cd ..
    log "后端编译成功"

    # 编译前端
    step "编译前端..."
    cd frontend
    npm install --legacy-peer-deps && npm run build || { error "前端编译失败"; exit 1; }
    cd ..
    log "前端编译成功"
}

setup_service() {
    step "配置系统服务..."
    cat > /etc/systemd/system/${SERVICE_NAME}.service <<EOF
[Unit]
Description=Kendeji Service
After=network.target
[Service]
Type=simple
User=root
WorkingDirectory=$PROJECT_DIR/backend
ExecStart=$PROJECT_DIR/backend/kendeji-server
Restart=always
Environment="PATH=$PATH"
[Install]
WantedBy=multi-user.target
EOF
    systemctl daemon-reload; systemctl enable --now $SERVICE_NAME
    log "服务已启动"
}

setup_bt_site() {
    step "配置宝塔反向代理..."
    echo ""
    echo "请在宝塔面板中完成以下配置："
    echo "=========================================="
    echo "1. 添加网站: $DOMAIN"
    echo "2. 网站目录设为: $PROJECT_DIR/frontend/dist"
    echo "3. 添加反向代理:"
    echo "   目标URL: http://127.0.0.1:8080"
    echo "   代理路径: /v1"
    echo "4. 再添加一条反向代理:"
    echo "   目标URL: http://127.0.0.1:8080"
    echo "   代理路径: /sub"
    echo "5. 在网站设置中申请 SSL 证书"
    echo "=========================================="
}

# --- 安装主流程 ---
run_install() {
    clear; echo "=== 肯の机 宝塔面板部署 ==="
    get_domain
    install_go
    install_node
    deploy_project
    setup_service
    setup_bt_site

    echo ""
    echo "=========================================="
    echo "              部署完成"
    echo "=========================================="
    echo "  域名:         $DOMAIN"
    echo "  项目目录:     $PROJECT_DIR"
    echo "  后端端口:     8080"
    echo "  默认管理员:   admin@kendeji.io / admin123"
    echo "  请登录后立即修改密码！"
    echo "=========================================="
}

# --- 菜单功能 ---
get_dir() {
    if [[ -n "$PROJECT_DIR" ]] && [[ -d "$PROJECT_DIR" ]]; then echo "$PROJECT_DIR"; return; fi
    local d; d=$(find /www/wwwroot -maxdepth 2 -name "main.go" -path "*/backend/*" 2>/dev/null | head -1)
    [[ -n "$d" ]] && { dirname "$(dirname "$d")"; return; }
    echo "/www/wwwroot/$DOMAIN"
}

menu_build_frontend() {
    local pd=$(get_dir)
    [ ! -d "$pd/frontend" ] && { error "项目不存在"; return; }
    export PATH="${PATH}:/usr/local/go/bin:/usr/local/nodejs/bin"
    cd "$pd/frontend" && rm -rf dist && npm run build && log "前端构建成功" || error "构建失败"
}

menu_build_backend() {
    local pd=$(get_dir)
    [ ! -d "$pd/backend" ] && { error "项目不存在"; return; }
    export PATH="${PATH}:/usr/local/go/bin" CGO_ENABLED=1 GOPROXY=https://goproxy.cn,direct
    cd "$pd/backend" && go build -ldflags="-s -w" -trimpath -o kendeji-server . && { log "后端构建成功"; systemctl restart $SERVICE_NAME; } || error "构建失败"
}

menu_build_all() { menu_build_backend && menu_build_frontend; }

sync_from_github() {
    local pd=$(get_dir)
    [ ! -d "$pd" ] && { error "项目不存在"; return; }
    cd "$pd" && git pull --rebase && menu_build_all || error "同步失败"
}

force_restart() {
    pkill -f "kendeji-server" 2>/dev/null; sleep 1
    systemctl restart $SERVICE_NAME && log "服务已强制重启"
}

menu_clean() {
    local pd=$(get_dir)
    rm -rf "$pd/frontend/dist" "$pd/backend/kendeji-server"
    log "缓存已清理"
}

show_menu() {
    echo ""
    echo "=========================================="
    echo "    肯の机 宝塔面板管理脚本"
    echo "=========================================="
    echo "1. 一键部署"
    echo "2. 重启服务"
    echo "3. 强制重启"
    echo "4. 停止服务"
    echo "5. 查看状态"
    echo "6. 查看日志"
    echo "7. 仅构建前端"
    echo "8. 仅构建后端"
    echo "9. 构建前后端并重启"
    echo "10. 从 GitHub 同步并重建"
    echo "11. 清理缓存"
    echo "0. 退出"
    echo "=========================================="
    read -p "请选择: " choice
}

main() {
    check_root; detect_os; check_bt_panel
    while true; do
        show_menu
        case "$choice" in
            1) run_install ;;
            2) systemctl restart $SERVICE_NAME && log "已重启" ;;
            3) force_restart ;;
            4) systemctl stop $SERVICE_NAME && log "已停止" ;;
            5) systemctl status $SERVICE_NAME --no-pager ;;
            6) journalctl -u $SERVICE_NAME -n 50 -f ;;
            7) menu_build_frontend ;;
            8) menu_build_backend ;;
            9) menu_build_all ;;
            10) sync_from_github ;;
            11) menu_clean ;;
            0) exit 0 ;;
            *) warn "无效选项" ;;
        esac
        read -p "按回车返回..."
    done
}

main
