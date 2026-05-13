#!/bin/bash
#
# New-API 本地构建并部署脚本
# 用法: bash update.sh
#
# 前提: 已通过 deploy.sh 完成首次部署，本机已安装 Docker
# 功能: 本地构建含前端静态资源的 Linux/amd64 二进制，传输到远程服务器并重启服务
#

set -euo pipefail

# ============================================================
#  配置 (与 deploy.sh 保持一致)
# ============================================================

REMOTE_HOST="10.30.60.78"
REMOTE_USER="root"
REMOTE_PASS="Istack@123"
DEPLOY_DIR="/opt/new-api"

DB_PASSWORD="NewApi2026!SecurePw"
REDIS_PASSWORD="Redis2026!SecurePw"
API_PORT=3000
TARGET_PLATFORM="${TARGET_PLATFORM:-linux/amd64}"
NODE_IMAGE="${NODE_IMAGE:-docker.1ms.run/library/node:24-alpine}"
GO_IMAGE="${GO_IMAGE:-docker.1ms.run/library/golang:1.25-alpine}"

# 必须保持稳定：卖家 API key 加密依赖 CRYPTO_SECRET，重启后变化会导致历史 key 无法解密。
# 也可执行前通过环境变量覆盖：
#   SESSION_SECRET='...' CRYPTO_SECRET='...' bash update.sh
SESSION_SECRET="${SESSION_SECRET:-NewApi2026SessionSecret-ChangeMe}"
CRYPTO_SECRET="${CRYPTO_SECRET:-NewApi2026CryptoSecret-ChangeMe}"

# 镜像名称（本地构建时使用）
IMAGE_NAME="new-api-local"
IMAGE_TAG="latest"

# ============================================================
#  工具函数
# ============================================================

GREEN='\033[0;32m'
YELLOW='\033[0;33m'
NC='\033[0m'
info() { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn() { echo -e "${YELLOW}[WARN]${NC}  $*"; }

command -v sshpass >/dev/null 2>&1 || {
    echo "需要 sshpass 工具。macOS: brew install sshpass；Linux: apt install sshpass / yum install sshpass" >&2
    exit 1
}
command -v docker >/dev/null 2>&1 || {
    echo "需要本机安装 Docker 并启动 Docker daemon" >&2
    exit 1
}

# 临时文件清理
TMPFILES=()
TMPFILES_DIR=""
EXPORT_CONTAINER=""
cleanup() {
    if [ -n "${EXPORT_CONTAINER}" ]; then
        docker rm -f "${EXPORT_CONTAINER}" >/dev/null 2>&1 || true
    fi
    rm -f ${TMPFILES[@]+"${TMPFILES[@]}"} 2>/dev/null || true
    rm -rf "${TMPFILES_DIR}" 2>/dev/null || true
}
trap cleanup EXIT

SSH_OPTS="-o StrictHostKeyChecking=no -o ConnectTimeout=10"

remote_exec() {
    sshpass -p "${REMOTE_PASS}" ssh ${SSH_OPTS} \
        "${REMOTE_USER}@${REMOTE_HOST}" "$@"
}

remote_put() {
    local src="$1" dst="$2"
    sshpass -p "${REMOTE_PASS}" scp ${SSH_OPTS} \
        "${src}" "${REMOTE_USER}@${REMOTE_HOST}:${dst}"
}

# ============================================================
#  本地构建二进制（Docker buildx 跨平台构建）
# ============================================================

BUILD_DIR=$(mktemp -d /tmp/new-api-build-XXXXXX)
TMPFILES_DIR="${BUILD_DIR}"

info "构建前端 + 交叉编译 Go (目标平台: ${TARGET_PLATFORM}, 有 Docker 层缓存) ..."
info "基础镜像: NODE_IMAGE=${NODE_IMAGE}, GO_IMAGE=${GO_IMAGE}"
docker build --platform "${TARGET_PLATFORM}" \
    --build-arg NODE_IMAGE="${NODE_IMAGE}" \
    --build-arg GO_IMAGE="${GO_IMAGE}" \
    -f Dockerfile.build \
    -t "${IMAGE_NAME}-builder" .

info "导出 Go 二进制 ..."
EXPORT_CONTAINER="tmp-export-new-api-$$"
docker create --name "${EXPORT_CONTAINER}" "${IMAGE_NAME}-builder" >/dev/null
docker cp "${EXPORT_CONTAINER}:/build/new-api" "${BUILD_DIR}/new-api"
docker rm "${EXPORT_CONTAINER}" >/dev/null
EXPORT_CONTAINER=""

info "上传二进制到服务器 ..."
remote_put "${BUILD_DIR}/new-api" "${DEPLOY_DIR}/new-api"
remote_exec chmod +x "${DEPLOY_DIR}/new-api"

# ============================================================
#  执行更新
# ============================================================

# 生成 docker-compose.yml
COMPOSE_FILE=$(mktemp /tmp/new-api-compose-XXXXXX)
mv "${COMPOSE_FILE}" "${COMPOSE_FILE}.yml"
COMPOSE_FILE="${COMPOSE_FILE}.yml"
TMPFILES+=("${COMPOSE_FILE}")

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
      - ./new-api:/new-api:ro
    environment:
      - SQL_DSN=postgresql://root:${DB_PASSWORD}@postgres:5432/new-api
      - REDIS_CONN_STRING=redis://:${REDIS_PASSWORD}@redis:6379
      - TZ=Asia/Shanghai
      - ERROR_LOG_ENABLED=true
      - BATCH_UPDATE_ENABLED=true
      - NODE_NAME=new-api-node-1
      - SESSION_SECRET=${SESSION_SECRET}
      - CRYPTO_SECRET=${CRYPTO_SECRET}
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

info "重启服务 ..."
remote_exec docker compose -f /opt/new-api/docker-compose.yml up -d --force-recreate
remote_exec docker compose -f /opt/new-api/docker-compose.yml ps

# 健康检查
info "等待服务启动 ..."
sleep 10
for i in $(seq 1 10); do
    STATUS=$(remote_exec curl -s "http://localhost:${API_PORT}/api/status" 2>/dev/null || echo '')
    if echo "$STATUS" | grep -q '"success"' 2>/dev/null; then
        info "更新完成，服务已启动!"
        exit 0
    fi
    sleep 3
done
warn "服务可能仍在启动中，请手动检查"
