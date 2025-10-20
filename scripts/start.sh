#!/bin/bash

# Go7 项目启动脚本

set -e

echo "🚀 Go7 项目启动脚本"
echo "======================"

# 检查 Go 版本
if ! command -v go &> /dev/null; then
    echo "❌ 错误: Go 未安装"
    echo "请先安装 Go 1.24+"
    echo "macOS: brew install go@1.24"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}')
echo "✅ Go 版本: $GO_VERSION"

# 检查 Node.js 版本
if ! command -v node &> /dev/null; then
    echo "❌ 错误: Node.js 未安装"
    echo "请先安装 Node.js 18+"
    echo "macOS: brew install node"
    exit 1
fi

NODE_VERSION=$(node -v)
echo "✅ Node.js 版本: $NODE_VERSION"

# 检查环境变量文件
if [ ! -f .env ]; then
    echo "⚠️  警告: .env 文件不存在"
    echo "正在从 .env.example 创建 .env 文件..."
    cp .env.example .env
    echo "✅ 已创建 .env 文件，请编辑配置后重新运行"
    exit 0
fi

# 安装后端依赖
echo ""
echo "📦 安装后端依赖..."
go mod tidy

# 安装前端依赖
echo ""
echo "📦 安装前端依赖..."
cd web
if [ ! -d "node_modules" ]; then
    npm install
else
    echo "✅ 前端依赖已安装"
fi
cd ..

# 启动服务
echo ""
echo "🚀 启动服务..."
echo "  后端: http://localhost:9000"
echo "  前端: http://localhost:8000"
echo ""
echo "按 Ctrl+C 停止服务"
echo ""

# 使用并发方式启动
trap "kill 0" EXIT

# 启动后端
go run cmd/server/main.go &

# 启动前端
cd web && npm run dev &

# 等待
wait

