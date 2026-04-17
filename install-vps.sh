#!/bin/bash
# ============================================
# 肯の机 VPS 一键安装脚本
# ============================================
# 支持：Ubuntu 18.04+ / Debian 10+ / CentOS 7+
# ============================================

set +e
export LANG=en_US.UTF-8

GO_VERSION="1.21.5"
NODE_VERSION="18"
BACKEND_PORT="8080"
LOG_FILE="/tmp/kendeji_install_$(date +%Y%m%d_%H%M%S).log"
PROJECT_DIR_DEFAULT="/opt/kendeji"
SERVICE_NAME="kendeji"
IS_CHINA_IP=0

exec > >(tee -a "$LOG_FILE") 2>&1

log() { echo -e "\033[0;32m[INFO] $1\033[0m"; }
warn() { echo -e "\033[1;33m[WARN] $1\033[0m"; }
error() { echo -e "\033[0;31m[ERROR] $1\033[0m"; }
step() { echo -e "\033[0;34m[STEP] $1\033[0m"; }

run_with_progress() {
    local label="$1" est_sec="${2:-60}" tmpout tmpexit pid start elapsed pct filled empty bar i
    shift 2; [ $# -eq 0 ] && return 1
    tmpout=$(mktemp) tmpexit=$(mktemp); echo 1 > "$tmpexit"
    ( "$@" > "$tmpout" 2>&1; echo $? > "$tmpexit" ) &
    pid=$!; start=$(date +%s)
    while kill -0 "$pid" 2>/dev/null; do
        elapsed=$(($(date +%s) - start))
        [ "$est_sec" -gt 0 ] && pct=$((elapsed * 90 / est_sec)) || pct=$((elapsed / 2))
        [ "$pct" -gt 90 ] && pct=90
        filled=$((pct / 3)); [ "$filled" -gt 30 ] && filled=30; empty=$((30 - filled))
        bar=""; for ((i=0;i<filled;i++)); do bar="${bar}#"; done; for ((i=0;i<empty;i++)); do bar="${bar} "; done
        printf "\r\033[0;34m[STEP] %s [%s] %d%%\033[0m" "$label" "$bar" "$pct"; sleep 1
    done
    wait "$pid" 2>/dev/null
    bar=""; for ((i=0;i<30;i++)); do bar="${bar}#"; done
    printf "\r\033[0;34m[STEP] %s [%s] 100%%\033[0m\n" "$label" "$bar"
    local exitcode; exitcode=$(cat "$tmpexit"); rm -f "$tmpexit"
    [ "$exitcode" -ne 0 ] && { [ -s "$tmpout" ] && tail -n 20 "$tmpout"; rm -f "$tmpout"; return "$exitcode"; }
    rm -f "$tmpout"; return 0
}

handle_error() { error "出错: 第 $1 行 | $2"; }
trap 'handle_error $LINENO "$BASH_COMMAND"' ERR

check_root() { [[ "$EUID" -ne 0 ]] && { error "请使用 root 运行: sudo bash $0"; exit 1; }; }

download_file() {
    local output=$1; shift
    for url in "$@"; do
        log "下载: $url"
        wget -q --timeout=30 --tries=3 "$url" -O "$output" && [ -s "$output" ] && return 0
    done; return 1
}

# --- 环境检测 ---
detect_system() {
    if [ -f /etc/os-release ]; then
        . /etc/os-release; OS=$ID; OS_VERSION=$VERSION_ID
        log "系统: $OS $OS_VERSION"
    else error "无法检测系统"; exit 1; fi
    ARCH=$(uname -m)
    case $ARCH in
        x86_64) GO_ARCH="amd64"; NODE_ARCH="x64" ;;
        aarch64|arm64) GO_ARCH="arm64"; NODE_ARCH="arm64" ;;
        armv7l) GO_ARCH="armv6l"; NODE_ARCH="armv7l" ;;
        *) error "不支持的架构: $ARCH"; exit 1 ;;
    esac
    local country
    country=$(curl -s --max-time 3 https://ipinfo.io/country || echo "")
    if [[ "$country" =~ "CN" ]]; then IS_CHINA_IP=1; log "中国大陆 IP，启用加速镜像"; fi
}

install_base_deps() {
    step "安装系统依赖..."
    local pkgs="curl wget git tar sqlite3 ca-certificates nginx"
    if [[ "$OS" =~ (ubuntu|debian) ]]; then
        apt-get update -qq
        DEBIAN_FRONTEND=noninteractive apt-get install -y $pkgs build-essential libsqlite3-dev certbot python3-certbot-nginx
    elif [[ "$OS" =~ (centos|rhel|rocky) ]]; then
        yum install -y epel-release 2>/dev/null
        yum install -y $pkgs gcc gcc-c++ make sqlite-devel certbot python3-certbot-nginx
    fi
    if command -v firewall-cmd &>/dev/null; then
        firewall-cmd --permanent --add-service=http --add-service=https 2>/dev/null; firewall-cmd --reload 2>/dev/null
    elif command -v ufw &>/dev/null; then ufw allow 80/tcp; ufw allow 443/tcp; fi
    systemctl enable --now nginx
}

setup_proxy() {
    if [ "$IS_CHINA_IP" -eq 1 ]; then
        export GOPROXY=https://goproxy.cn,direct; export GOSUMDB=sum.golang.google.cn
        npm config set registry https://registry.npmmirror.com 2>/dev/null
    else export GOPROXY=https://proxy.golang.org,direct; fi
}

install_go() {
    if command -v go &>/dev/null; then
        local ver; ver=$(go version | awk '{print $3}' | sed 's/go//')
        [[ $(echo "$ver" | cut -d. -f2) -ge 21 ]] && { setup_proxy; return; }
    fi
    step "安装 Go $GO_VERSION..."
    local url="https://go.dev/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"
    [ "$IS_CHINA_IP" -eq 1 ] && url="https://mirrors.aliyun.com/golang/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz"
    cd /tmp
    if download_file "go.tar.gz" "$url"; then
        rm -rf /usr/local/go && tar -C /usr/local -xzf go.tar.gz && rm go.tar.gz
        export PATH=$PATH:/usr/local/go/bin
        grep -q "/usr/local/go/bin" /etc/profile || echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile
        setup_proxy; log "Go: $(go version)"
    else error "Go 下载失败"; exit 1; fi
}

install_node() {
    command -v node &>/dev/null && [[ $(node -v | cut -d. -f1 | tr -d 'v') -ge 16 ]] && { setup_proxy; return; }
    step "安装 Node.js $NODE_VERSION..."
    setup_proxy
    local url="https://nodejs.org/dist/v${NODE_VERSION}.20.4/node-v${NODE_VERSION}.20.4-linux-${NODE_ARCH}.tar.xz"
    [ "$IS_CHINA_IP" -eq 1 ] && url="https://npmmirror.com/mirrors/node/v${NODE_VERSION}.20.4/node-v${NODE_VERSION}.20.4-linux-${NODE_ARCH}.tar.xz"
    cd /tmp
    if download_file "node.tar.xz" "$url"; then
        mkdir -p /usr/local/nodejs; tar -xJf node.tar.xz --strip-components=1 -C /usr/local/nodejs; rm node.tar.xz
        export PATH=$PATH:/usr/local/nodejs/bin
        grep -q "/usr/local/nodejs/bin" /etc/profile || echo 'export PATH=$PATH:/usr/local/nodejs/bin' >> /etc/profile
        log "Node: $(node -v)"
    else
        warn "二进制下载失败，尝试 NodeSource..."
        curl -fsSL https://deb.nodesource.com/setup_${NODE_VERSION}.x | bash - 2>/dev/null
        apt-get install -y nodejs 2>/dev/null || yum install -y nodejs 2>/dev/null
    fi
}

check_swap() {
    local mem_gb=$(($(grep MemTotal /proc/meminfo | awk '{print $2}') / 1024 / 1024))
    if [ "$mem_gb" -lt 3 ] && ! grep -q "swap" /proc/swaps 2>/dev/null; then
        step "内存较小 (${mem_gb}GB)，创建 2GB Swap..."
        dd if=/dev/zero of=/swapfile bs=1M count=2048 status=none
        chmod 600 /swapfile && mkswap /swapfile && swapon /swapfile
        grep -q "/swapfile" /etc/fstab || echo "/swapfile none swap sw 0 0" >> /etc/fstab
    fi
}

# --- 部署项目 ---
deploy_project() {
    step "部署项目..."
    if [ -d "$PROJECT_DIR" ]; then
        read -p "目录已存在，是否覆盖? (y/N): " cov
        [[ "$cov" =~ [yY] ]] && rm -rf "$PROJECT_DIR" || return 0
    fi
    mkdir -p "$(dirname "$PROJECT_DIR")" && cd "$(dirname "$PROJECT_DIR")" || exit 1
    local repo="https://github.com/YOUR_USERNAME/kendeji-clone.git"
    git clone --depth 1 "$repo" "$(basename "$PROJECT_DIR")" || { error "代码克隆失败"; exit 1; }
    cd "$PROJECT_DIR" || exit 1
    check_swap

    # 编译后端
    export CGO_ENABLED=1
    cd backend
    go mod download || { go env -w GOPROXY=https://goproxy.cn,direct && go mod download; }
    run_with_progress "编译后端..." 120 go build -ldflags="-s -w" -trimpath -o kendeji-server . || { error "后端编译失败"; exit 1; }
    cd ..

    # 编译前端
    cd frontend
    local mem_limit=""
    [ $(getconf _PHYS_PAGES 2>/dev/null || echo 999999) -lt 262144 ] && mem_limit="--max-old-space-size=512"
    export NODE_OPTIONS="$mem_limit"
    npm install --legacy-peer-deps || { npm config set registry https://registry.npmjs.org/ && npm install --legacy-peer-deps; }
    run_with_progress "编译前端..." 180 npm run build || { error "前端编译失败"; exit 1; }
    cd ..
    log "项目部署完成"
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
    systemctl daemon-reload
    systemctl enable --now $SERVICE_NAME
    log "服务已启动"
}

setup_nginx() {
    step "配置 Nginx & SSL..."
    local conf="/etc/nginx/sites-enabled/$SERVICE_NAME"
    [ -d "/etc/nginx/conf.d" ] && conf="/etc/nginx/conf.d/${SERVICE_NAME}.conf"
    mkdir -p "$(dirname "$conf")"
    cat > "$conf" <<EOF
server {
    listen 80; server_name $DOMAIN;
    client_max_body_size 10M;
    location /.well-known/acme-challenge/ { root $PROJECT_DIR; allow all; }
    location /v1/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
    }
    location /sub/ {
        proxy_pass http://127.0.0.1:$BACKEND_PORT;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
    }
    location / {
        root $PROJECT_DIR/frontend/dist;
        try_files \$uri \$uri/ /index.html;
    }
}
EOF
    [ -L /etc/nginx/sites-enabled/default ] && rm /etc/nginx/sites-enabled/default
    nginx -t && systemctl reload nginx

    certbot certonly --webroot -w "$PROJECT_DIR" -d "$DOMAIN" --non-interactive --agree-tos -m "$ADMIN_EMAIL" 2>/dev/null || warn "SSL 证书申请失败，可稍后手动申请"
    if [ -f "/etc/letsencrypt/live/$DOMAIN/fullchain.pem" ]; then
        sed -i "/listen 80;/a \    listen 443 ssl;\n    ssl_certificate /etc/letsencrypt/live/$DOMAIN/fullchain.pem;\n    ssl_certificate_key /etc/letsencrypt/live/$DOMAIN/privkey.pem;" "$conf"
        systemctl reload nginx
        log "SSL 配置成功: https://$DOMAIN"
    fi
}

# --- 安装主流程 ---
run_install() {
    clear
    echo "=== 肯の机 一键安装 ==="
    read -p "域名 (如 example.com): " DOMAIN
    [[ -z "$DOMAIN" ]] && { error "域名不能为空"; return; }
    read -p "安装目录 (默认 $PROJECT_DIR_DEFAULT): " PROJECT_DIR
    PROJECT_DIR=${PROJECT_DIR:-$PROJECT_DIR_DEFAULT}
    read -p "管理员邮箱: " ADMIN_EMAIL

    install_base_deps
    install_go
    install_node
    deploy_project
    setup_service
    setup_nginx

    echo ""
    echo "=========================================="
    echo "              安装完成"
    echo "=========================================="
    echo "  前端地址:     https://$DOMAIN"
    echo "  管理后台:     https://$DOMAIN/#/admin/dashboard"
    echo "  默认管理员:   admin@kendeji.io / admin123"
    echo "  请登录后立即修改密码！"
    echo "=========================================="
}

# --- 菜单功能 ---
get_dir() { echo "${PROJECT_DIR:-$PROJECT_DIR_DEFAULT}"; }

menu_build_frontend() {
    local pd=$(get_dir)
    [ ! -d "$pd/frontend" ] && { error "项目不存在"; return; }
    step "构建前端..."
    export PATH="${PATH}:/usr/local/go/bin:/usr/local/nodejs/bin"
    cd "$pd/frontend" || return
    rm -rf dist
    npm run build && { log "前端构建成功"; nginx -t 2>/dev/null && systemctl reload nginx; } || error "构建失败"
}

menu_build_backend() {
    local pd=$(get_dir)
    [ ! -d "$pd/backend" ] && { error "项目不存在"; return; }
    step "构建后端..."
    export PATH="${PATH}:/usr/local/go/bin" CGO_ENABLED=1
    cd "$pd/backend" || return
    go build -ldflags="-s -w" -trimpath -o kendeji-server . && { log "后端构建成功"; systemctl restart $SERVICE_NAME; } || error "构建失败"
}

menu_build_all() {
    menu_build_backend && menu_build_frontend
}

sync_from_github() {
    local pd=$(get_dir)
    [ ! -d "$pd" ] && { error "项目不存在"; return; }
    step "从 GitHub 同步代码..."
    cd "$pd" && git pull --rebase || { error "同步失败"; return; }
    menu_build_all
}

menu_uninstall() {
    local pd=$(get_dir)
    read -p "确定卸载? 将删除 $pd 和服务 (y/N): " confirm
    [[ ! "$confirm" =~ ^[yY]$ ]] && return
    systemctl stop $SERVICE_NAME 2>/dev/null; systemctl disable $SERVICE_NAME 2>/dev/null
    rm -f /etc/systemd/system/${SERVICE_NAME}.service; systemctl daemon-reload
    rm -rf "$pd"
    rm -f /etc/nginx/sites-enabled/$SERVICE_NAME /etc/nginx/conf.d/${SERVICE_NAME}.conf
    nginx -t 2>/dev/null && systemctl reload nginx 2>/dev/null
    log "卸载完成"
}

show_menu() {
    echo ""
    echo "=========================================="
    echo "       肯の机 管理脚本"
    echo "=========================================="
    echo "1. 一键安装"
    echo "2. 重启服务"
    echo "3. 停止服务"
    echo "4. 查看状态"
    echo "5. 查看日志"
    echo "6. 仅构建前端"
    echo "7. 仅构建后端"
    echo "8. 构建前后端并重启"
    echo "9. 从 GitHub 同步并重建"
    echo "10. 重启 Nginx"
    echo "11. 卸载项目"
    echo "0. 退出"
    echo "=========================================="
    read -p "请选择: " choice
}

main() {
    check_root
    detect_system
    while true; do
        show_menu
        case "$choice" in
            1) run_install ;;
            2) systemctl restart $SERVICE_NAME && log "服务已重启" ;;
            3) systemctl stop $SERVICE_NAME && log "服务已停止" ;;
            4) systemctl status $SERVICE_NAME --no-pager ;;
            5) journalctl -u $SERVICE_NAME -n 50 -f ;;
            6) menu_build_frontend ;;
            7) menu_build_backend ;;
            8) menu_build_all ;;
            9) sync_from_github ;;
            10) systemctl restart nginx && log "Nginx 已重启" ;;
            11) menu_uninstall ;;
            0) exit 0 ;;
            *) warn "无效选项" ;;
        esac
        read -p "按回车返回..."
    done
}

main
