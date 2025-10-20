.PHONY: help dev build clean test

help: ## 显示帮助信息
	@echo "可用命令："
	@echo "  make dev        - 启动开发环境（后端 + 前端）"
	@echo "  make backend    - 仅启动后端服务"
	@echo "  make frontend   - 仅启动前端服务"
	@echo "  make build      - 构建生产版本"
	@echo "  make test       - 运行测试"
	@echo "  make clean      - 清理构建文件"

dev: ## 启动开发环境
	@echo "🚀 启动开发环境..."
	@make -j2 backend frontend

backend: ## 启动后端服务
	@echo "🔧 启动后端服务..."
	go run cmd/server/main.go

frontend: ## 启动前端服务
	@echo "🎨 启动前端服务..."
	cd web && npm run dev

build: ## 构建生产版本
	@echo "📦 构建后端..."
	go build -o bin/server cmd/server/main.go
	@echo "📦 构建前端..."
	cd web && npm run build

test: ## 运行测试
	@echo "🧪 运行后端测试..."
	go test ./...
	@echo "🧪 运行前端测试..."
	cd web && npm run test

clean: ## 清理构建文件
	@echo "🧹 清理构建文件..."
	rm -rf bin/
	rm -rf web/dist/
	rm -rf web/.umi/

install: ## 安装依赖
	@echo "📦 安装 Go 依赖..."
	go mod tidy
	@echo "📦 安装前端依赖..."
	cd web && npm install

.DEFAULT_GOAL := help

