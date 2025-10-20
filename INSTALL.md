# Go7 安装指南

## 📋 前置要求

在开始之前，请确保安装以下软件：

### 1. Go 1.24+

**macOS**:
```bash
brew install go@1.24
```

**验证安装**:
```bash
go version
# 应该显示: go version go1.24.x darwin/amd64
```

### 2. Node.js 18+

**macOS**:
```bash
brew install node
```

**验证安装**:
```bash
node -v
# 应该显示: v18.x.x 或更高版本
```

### 3. MySQL 8.0+

**macOS**:
```bash
brew install mysql
brew services start mysql
```

**创建数据库**:
```sql
CREATE DATABASE go7 CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 4. Redis 7.0+

**macOS**:
```bash
brew install redis
brew services start redis
```

**验证安装**:
```bash
redis-cli ping
# 应该返回: PONG
```

## 🚀 快速安装

### 方式一：使用配置脚本（推荐）

```bash
# 进入项目目录
cd /Users/chaoteng/Desktop/7c/go7

# 运行配置向导
bash scripts/setup.sh
```

配置向导会引导你完成：
- ✅ 数据库连接配置
- ✅ Redis 连接配置
- ✅ JWT 密钥生成
- ✅ 环境变量配置

### 方式二：手动配置

1. **复制环境变量模板**:
```bash
cp .env.example .env
```

2. **编辑 .env 文件**:
```bash
# 使用你喜欢的编辑器
vim .env
# 或
nano .env
```

填写以下信息：
```bash
DB_PASSWORD=your_mysql_password
REDIS_PASSWORD=your_redis_password
JWT_SECRET=your_super_secret_jwt_key_at_least_32_chars
GIN_MODE=debug
```

3. **编辑 config/config.yaml**:
```yaml
server:
  port: 9000
  mode: debug

database:
  host: localhost
  port: 3306
  user: root
  password: ""  # 会从 .env 读取
  database: go7
  charset: utf8mb4
  max_open_conns: 50
  max_idle_conns: 25

redis:
  host: localhost
  port: 6379
  password: ""  # 会从 .env 读取
  db: 0
  pool_size: 100

jwt:
  secret: ""  # 会从 .env 读取
  expire_hour: 24
```

## 📦 安装依赖

### 后端依赖

```bash
# 进入项目根目录
cd /Users/chaoteng/Desktop/7c/go7

# 下载 Go 依赖
go mod tidy
```

### 前端依赖

```bash
# 进入前端目录
cd web

# 安装 npm 依赖
npm install
```

## 🎯 启动项目

### 方式一：使用启动脚本（推荐）

```bash
# 在项目根目录运行
bash scripts/start.sh
```

这会同时启动：
- 🔧 **后端服务**: http://localhost:9000
- 🎨 **前端服务**: http://localhost:8000

### 方式二：使用 Makefile

```bash
# 同时启动后端和前端
make dev

# 或分别启动
make backend   # 仅启动后端
make frontend  # 仅启动前端
```

### 方式三：手动启动

**启动后端**:
```bash
# 终端 1
cd /Users/chaoteng/Desktop/7c/go7
go run cmd/server/main.go
```

**启动前端**:
```bash
# 终端 2
cd /Users/chaoteng/Desktop/7c/go7/web
npm run dev
```

## ✅ 验证安装

### 1. 检查后端

访问健康检查接口:
```bash
curl http://localhost:9000/health
```

应该返回:
```json
{
  "status": "ok",
  "message": "Go7 API Server is running"
}
```

### 2. 检查前端

在浏览器中打开:
```
http://localhost:8000
```

你应该看到登录页面。

### 3. 检查 API 代理

前端应该能够正常调用后端 API（通过 `/api` 代理）。

## 🛠️ 常用命令

```bash
# 查看所有可用命令
make help

# 安装依赖
make install

# 启动开发环境
make dev

# 构建生产版本
make build

# 运行测试
make test

# 清理构建文件
make clean
```

## 🔧 故障排除

### 问题 1: Go 依赖下载失败

**解决方案**:
```bash
# 设置 Go 代理（中国大陆用户）
export GOPROXY=https://goproxy.cn,direct
go mod tidy
```

### 问题 2: 前端依赖安装慢

**解决方案**:
```bash
# 使用国内镜像
npm config set registry https://registry.npmmirror.com
npm install
```

### 问题 3: MySQL 连接失败

**检查清单**:
- ✅ MySQL 服务是否启动: `brew services list`
- ✅ 数据库是否存在: `SHOW DATABASES;`
- ✅ 用户名密码是否正确
- ✅ `.env` 文件配置是否正确

### 问题 4: Redis 连接失败

**检查清单**:
- ✅ Redis 服务是否启动: `brew services list`
- ✅ 连接测试: `redis-cli ping`
- ✅ `.env` 文件配置是否正确

### 问题 5: 端口被占用

**解决方案**:
```bash
# 查看占用 9000 端口的进程
lsof -i :9000

# 查看占用 8000 端口的进程
lsof -i :8000

# 杀死进程
kill -9 <PID>
```

或修改配置文件使用其他端口。

## 📁 项目结构说明

```
go7/
├── cmd/server/main.go          # 🚀 程序入口
├── config/config.yaml          # ⚙️ 配置文件
├── internal/                   # 🔐 内部包
│   ├── api/                    # 📡 API 路由
│   ├── middleware/             # 🛡️ 中间件（CORS、认证、限流等）
│   └── pkg/                    # 🔧 工具包（数据库、缓存）
├── web/                        # 🎨 前端项目
│   ├── src/pages/              # 📄 页面组件
│   ├── src/services/           # 🌐 API 调用
│   └── .umirc.ts               # ⚙️ Umi 配置
├── scripts/                    # 📜 脚本
│   ├── start.sh                # 启动脚本
│   └── setup.sh                # 配置脚本
├── Makefile                    # 🔨 Make 命令
├── .env                        # 🔒 环境变量（不提交）
└── README.md                   # 📖 项目说明
```

## 🎓 下一步

1. **熟悉项目结构** - 查看各个目录的作用
2. **阅读 API 文档** - 了解可用的接口
3. **查看重构计划** - 阅读 `Go项目重构计划.md`
4. **开始开发** - 根据计划实现各个模块

## 📞 获取帮助

如遇问题，请：
1. 查看本文档的故障排除部分
2. 查看项目 README.md
3. 查看 Go项目重构计划.md

---

**祝你使用愉快！** 🎉

