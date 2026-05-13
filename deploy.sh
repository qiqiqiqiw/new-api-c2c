#!/bin/bash
#
# New-API 一键部署脚本
# 用法: bash deploy.sh
#

set -euo pipefail

# ============================================================
#  配置区域 - 按需修改
# ============================================================

REMOTE_HOST="10.30.60.78"
REMOTE_USER="root"
REMOTE_PASS="Istack@123"

DEPLOY_DIR="/opt/new-api"

# 数据库密码 (首次部署后请勿修改，否则需要手动迁移数据)
DB_PASSWORD="NewApi2026!SecurePw"
REDIS_PASSWORD="Redis2026!SecurePw"

# New-API 对外端口
API_PORT=3000

# ============================================================
#  工具函数
# ============================================================

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
NC='\033[0m'

info()  { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*"; exit 1; }

SSH_OPTS="-o StrictHostKeyChecking=no -o ConnectTimeout=10"

remote_exec() {
    sshpass -p "${REMOTE_PASS}" ssh ${SSH_OPTS} \
        "${REMOTE_USER}@${REMOTE_HOST}" "$@"
}

# 上传文件到远程 (scp 直接传到绝对路径，目录已提前创建)
remote_put() {
    local src="$1" dst="$2"
    sshpass -p "${REMOTE_PASS}" scp ${SSH_OPTS} \
        "${src}" "${REMOTE_USER}@${REMOTE_HOST}:${dst}"
}

# ============================================================
#  前置检查
# ============================================================

command -v sshpass >/dev/null 2>&1 || {
    error "需要 sshpass 工具。\n  macOS:  brew install sshpass\n  Linux:  apt install sshpass / yum install sshpass"
}

# ============================================================
#  步骤 1: 测试 SSH 连接
# ============================================================

info "正在测试 SSH 连接到 ${REMOTE_HOST} ..."
if ! sshpass -p "${REMOTE_PASS}" ssh ${SSH_OPTS} \
    "${REMOTE_USER}@${REMOTE_HOST}" "echo ok" >/dev/null 2>&1; then
    error "无法连接到 ${REMOTE_HOST}，请检查 IP、用户名和密码"
fi
info "SSH 连接成功"

# ============================================================
#  步骤 2: 创建目录 & 安装 Docker (base64 编码，单次 SSH)
# ============================================================

info "创建部署目录 ${DEPLOY_DIR} ..."
remote_exec mkdir -p "${DEPLOY_DIR}"

info "检查并安装 Docker 环境 ..."
remote_exec bash -s <<'DOCKER_INSTALL'
set -e

install_docker() {
    echo "[INFO] 安装 Docker ..."
    if command -v yum >/dev/null 2>&1; then
        yum install -y yum-utils
        yum-config-manager --add-repo https://mirrors.aliyun.com/docker-ce/linux/centos/docker-ce.repo 2>/dev/null || true
        yum install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
    elif command -v apt-get >/dev/null 2>&1; then
        apt-get update -y
        apt-get install -y ca-certificates curl gnupg
        install -m 0755 -d /etc/apt/keyrings
        curl -fsSL https://mirrors.aliyun.com/docker-ce/linux/ubuntu/gpg | gpg --dearmor -o /etc/apt/keyrings/docker.gpg 2>/dev/null || \
        curl -fsSL https://download.docker.com/linux/ubuntu/gpg | gpg --dearmor -o /etc/apt/keyrings/docker.gpg
        chmod a+r /etc/apt/keyrings/docker.gpg
        echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://mirrors.aliyun.com/docker-ce/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" \
            > /etc/apt/sources.list.d/docker.list
        apt-get update -y
        apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
    else
        echo "[ERROR] 不支持的操作系统，请手动安装 Docker"
        exit 1
    fi
    systemctl enable docker
    systemctl start docker
    echo "[INFO] Docker 安装完成"
}

if ! command -v docker >/dev/null 2>&1; then
    install_docker
else
    echo "[INFO] Docker 已安装: $(docker --version)"
fi

if ! docker compose version >/dev/null 2>&1; then
    echo "[INFO] 安装 docker-compose-plugin ..."
    if command -v yum >/dev/null 2>&1; then
        yum install -y docker-compose-plugin
    elif command -v apt-get >/dev/null 2>&1; then
        apt-get install -y docker-compose-plugin
    fi
fi

# 放行 API 端口 (firewalld / ufw)
echo "[INFO] 检查防火墙并放行端口 3000 ..."
if command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
    firewall-cmd --zone=public --add-port=3000/tcp --permanent >/dev/null 2>&1
    firewall-cmd --reload >/dev/null 2>&1
    echo "[INFO] firewalld: 端口 3000 已放行"
elif command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "active"; then
    ufw allow 3000/tcp >/dev/null 2>&1
    echo "[INFO] ufw: 端口 3000 已放行"
else
    echo "[INFO] 未检测到活跃防火墙，跳过端口放行"
fi

echo "[INFO] Docker 环境准备完成"
DOCKER_INSTALL

# ============================================================
#  步骤 3: 上传 docker-compose.yml
# ============================================================

# 短暂等待，避免 SSH 连接频率限制
sleep 3

COMPOSE_FILE=$(mktemp /tmp/new-api-compose-XXXXXX)
mv "${COMPOSE_FILE}" "${COMPOSE_FILE}.yml"
COMPOSE_FILE="${COMPOSE_FILE}.yml"
trap "rm -f ${COMPOSE_FILE}" EXIT

cat > "${COMPOSE_FILE}" <<YAML
version: '3.4'

services:
  new-api:
    image: calciumion/new-api:latest
    container_name: new-api
    restart: always
    command: --log-dir /app/logs
    ports:
      - "${API_PORT}:3000"
    volumes:
      - ./data:/data
      - ./logs:/app/logs
    environment:
      - SQL_DSN=postgresql://root:${DB_PASSWORD}@postgres:5432/new-api
      - REDIS_CONN_STRING=redis://:${REDIS_PASSWORD}@redis:6379
      - TZ=Asia/Shanghai
      - ERROR_LOG_ENABLED=true
      - BATCH_UPDATE_ENABLED=true
      - NODE_NAME=new-api-node-1
    depends_on:
      - redis
      - postgres
    networks:
      - new-api-network
    healthcheck:
      test: ["CMD-SHELL", "wget -q -O - http://localhost:3000/api/status | grep -o '\"success\"' || exit 1"]
      interval: 30s
      timeout: 10s
      retries: 3

  redis:
    image: redis:latest
    container_name: redis
    restart: always
    command: ["redis-server", "--requirepass", "${REDIS_PASSWORD}"]
    networks:
      - new-api-network

  postgres:
    image: postgres:15
    container_name: postgres
    restart: always
    environment:
      POSTGRES_USER: root
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: new-api
    volumes:
      - pg_data:/var/lib/postgresql/data
    networks:
      - new-api-network

volumes:
  pg_data:

networks:
  new-api-network:
    driver: bridge
YAML

info "上传 docker-compose.yml ..."
remote_put "${COMPOSE_FILE}" "${DEPLOY_DIR}/docker-compose.yml"
rm -f "${COMPOSE_FILE}"
info "docker-compose.yml 上传完成"

# ============================================================
#  步骤 4: 拉取镜像并启动服务 (heredoc 传脚本，单次 SSH)
# ============================================================

sleep 3
info "拉取镜像并启动服务 (首次拉取可能需要几分钟) ..."
remote_exec bash -s <<'DEPLOY_START'
set -e
cd /opt/new-api
echo "[INFO] 拉取 Docker 镜像 ..."
if ! docker compose pull; then
    echo "[WARN] 直连 Docker Hub 失败，正在配置镜像加速源 ..."
    mkdir -p /etc/docker
    cat > /etc/docker/daemon.json <<'MIRRORS'
{
  "registry-mirrors": [
    "https://docker.1ms.run",
    "https://docker.xuanyuan.me",
    "https://dockerpull.org"
  ]
}
MIRRORS
    systemctl daemon-reload
    systemctl restart docker
    sleep 3
    echo "[INFO] 使用镜像源重试拉取 ..."
    docker compose pull
fi
echo "[INFO] 启动服务 ..."
docker compose up -d
echo "[INFO] 等待容器初始化 (15秒) ..."
sleep 15
echo "[INFO] 容器状态:"
docker compose ps
DEPLOY_START

# SSH 健康检查 (远程 curl，绕过防火墙)
info "等待服务健康检查 (约 1-2 分钟) ..."
for i in $(seq 1 20); do
    STATUS=$(remote_exec curl -s "http://localhost:${API_PORT}/api/status" 2>/dev/null || echo '')
    if echo "$STATUS" | grep -q '"success"' 2>/dev/null; then
        info "服务启动成功!"
        break
    fi
    if [ "$i" -eq 20 ]; then
        warn "健康检查超时，服务可能仍在启动中，请手动检查: ssh ${REMOTE_USER}@${REMOTE_HOST}"
    fi
    sleep 5
done

# ============================================================
#  部署完成
# ============================================================

echo ""
echo "============================================"
echo -e "${GREEN}  部署完成!${NC}"
echo "============================================"
echo ""
echo "  访问地址:  http://${REMOTE_HOST}:${API_PORT}"
echo "  部署目录:  ${DEPLOY_DIR}"
echo ""
echo "  默认管理员账号:  root"
echo "  默认管理员密码:  123456"
echo ""
echo "  数据库密码:  ${DB_PASSWORD}"
echo "  Redis密码:   ${REDIS_PASSWORD}"
echo ""
echo "  常用命令 (SSH 到服务器后执行):"
echo "    查看日志:  cd ${DEPLOY_DIR} && docker compose logs -f new-api"
echo "    重启服务:  cd ${DEPLOY_DIR} && docker compose restart"
echo "    停止服务:  cd ${DEPLOY_DIR} && docker compose down"
echo "    更新版本:  cd ${DEPLOY_DIR} && docker compose pull && docker compose up -d"
echo "============================================"
