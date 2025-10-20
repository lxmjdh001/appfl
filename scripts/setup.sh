#!/bin/bash

# Go7 环境配置脚本

set -e

echo "🔧 Go7 环境配置向导"
echo "======================"

# 创建 .env 文件
if [ -f .env ]; then
    echo "⚠️  .env 文件已存在"
    read -p "是否覆盖? (y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "跳过 .env 文件创建"
        exit 0
    fi
fi

echo ""
echo "请输入配置信息："
echo ""

# MySQL 配置
read -p "MySQL 主机地址 (默认: localhost): " DB_HOST
DB_HOST=${DB_HOST:-localhost}

read -p "MySQL 端口 (默认: 3306): " DB_PORT
DB_PORT=${DB_PORT:-3306}

read -p "MySQL 用户名 (默认: root): " DB_USER
DB_USER=${DB_USER:-root}

read -sp "MySQL 密码: " DB_PASSWORD
echo ""

read -p "MySQL 数据库名 (默认: go7): " DB_NAME
DB_NAME=${DB_NAME:-go7}

# Redis 配置
echo ""
read -p "Redis 主机地址 (默认: localhost): " REDIS_HOST
REDIS_HOST=${REDIS_HOST:-localhost}

read -p "Redis 端口 (默认: 6379): " REDIS_PORT
REDIS_PORT=${REDIS_PORT:-6379}

read -sp "Redis 密码 (可选，直接回车跳过): " REDIS_PASSWORD
echo ""

# JWT 密钥
echo ""
echo "正在生成 JWT 密钥..."
JWT_SECRET=$(openssl rand -base64 32)

# 创建 .env 文件
cat > .env << EOF
# 数据库配置
DB_PASSWORD=$DB_PASSWORD

# Redis 配置
REDIS_PASSWORD=$REDIS_PASSWORD

# JWT 密钥
JWT_SECRET=$JWT_SECRET

# 服务器模式
GIN_MODE=debug
EOF

# 更新 config.yaml
cat > config/config.yaml << EOF
server:
  port: 9000
  mode: debug

database:
  host: $DB_HOST
  port: $DB_PORT
  user: $DB_USER
  password: ""
  database: $DB_NAME
  charset: utf8mb4
  max_open_conns: 50
  max_idle_conns: 25

redis:
  host: $REDIS_HOST
  port: $REDIS_PORT
  password: ""
  db: 0
  pool_size: 100

jwt:
  secret: ""
  expire_hour: 24
EOF

echo ""
echo "✅ 配置完成！"
echo ""
echo "配置文件已创建："
echo "  - .env"
echo "  - config/config.yaml"
echo ""
echo "下一步："
echo "  1. 确保 MySQL 和 Redis 服务已启动"
echo "  2. 运行 'bash scripts/start.sh' 启动项目"
echo ""

