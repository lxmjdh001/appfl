# Go7 - 高性能营销系统

基于 Go 1.24 + Gin + React + Ant Design Pro 开发的高性能营销管理系统。

## 🚀 技术栈

### 后端
- **语言**: Go 1.24
- **框架**: Gin 1.10
- **ORM**: GORM 1.25
- **数据库**: MySQL 8.0
- **缓存**: Redis 7.0
- **认证**: JWT

### 前端
- **框架**: React 18 + TypeScript
- **UI**: Ant Design 5.x + Ant Design Pro
- **构建**: Umi 4
- **状态管理**: Zustand
- **HTTP**: Axios

## 📁 项目结构

```
go7/
├── cmd/
│   └── server/
│       └── main.go                 # 程序入口
├── internal/
│   ├── api/                        # API 层
│   ├── service/                    # 业务逻辑层
│   ├── repository/                 # 数据访问层
│   ├── model/                      # 数据模型
│   ├── middleware/                 # 中间件
│   └── pkg/                        # 工具包
│       ├── database/               # 数据库
│       └── cache/                  # 缓存
├── web/                            # 前端项目
│   ├── src/
│   │   ├── pages/                  # 页面
│   │   ├── services/               # API 调用
│   │   └── components/             # 组件
│   └── package.json
├── config/
│   └── config.yaml                 # 配置文件
├── go.mod
└── README.md
```

## 🔧 环境要求

- Go 1.24+
- Node.js 18+
- MySQL 8.0+
- Redis 7.0+

## 📦 快速开始

### 1. 安装 Go 1.24

**macOS**:
```bash
brew install go@1.24
```

**Linux**:
```bash
wget https://go.dev/dl/go1.24.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.24.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### 2. 克隆项目

```bash
cd /Users/chaoteng/Desktop/7c/go7
```

### 3. 配置环境变量

复制环境变量示例文件:
```bash
cp .env.example .env
```

编辑 `.env` 文件，配置数据库和 Redis 连接信息。

### 4. 启动后端

```bash
# 下载依赖
go mod tidy

# 运行服务
go run cmd/server/main.go
```

后端服务将在 `http://localhost:9000` 启动。

### 5. 启动前端

```bash
cd web

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端服务将在 `http://localhost:8000` 启动。

## 🎯 核心功能

### 1. 会员系统
- ✅ JWT 认证
- ✅ VIP 等级管理
- ✅ UV 配额限制
- ✅ 富通支付对接

### 2. 斗篷系统
- ✅ 三种状态（停用/启用/审核）
- ✅ IP 黑名单
- ✅ 国家访问控制
- ✅ 中文浏览器拦截

### 3. 落地页系统
- ✅ 落地页管理
- ✅ 访问统计
- ✅ UV 限制
- ✅ 表单收集

### 4. 海外分流
- ✅ Telegram 分流
- ✅ WhatsApp 分流
- ✅ Kakao 分流
- ✅ Line 分流
- ✅ IP/UA 去重

### 5. 回传系统
- ✅ TikTok 回传
- ✅ Facebook 回传
- ✅ Google 回传
- ✅ 事件去重

### 6. 域名管理
- ✅ 自定义域名
- ✅ SSL 自动申请
- ✅ 宝塔 API 集成

### 7. 活码系统
- ✅ 二维码轮询
- ✅ IP 锁定
- ✅ 访问统计

### 8. 建站系统
- ✅ 可视化编辑
- ✅ 组件配置
- ✅ 访问追踪

## 🔒 性能优化

### 并发保护（5层）
1. **限流器**: 5000 QPS，突发 10000
2. **超时控制**: Context WithTimeout
3. **连接池**: MySQL 50，Redis 100
4. **熔断器**: Circuit Breaker
5. **降级策略**: Fallback

### 缓存策略
- **斗篷配置**: Redis 2小时
- **会员信息**: Redis 2小时
- **GeoIP 查询**: Redis 24小时
- **UV 配额**: Redis 5分钟

### 性能指标
| 场景 | Django | Go (优化后) | 提升 |
|------|--------|------------|------|
| 斗篷检测 | 100ms | 5-10ms | **10-20x** |
| IP 去重 | 50ms | 0.5ms | **100x** |
| 落地页访问 | 150ms | 15-20ms | **7-10x** |
| 并发 QPS | 500 | 5000+ | **10x+** |

## 📝 API 文档

### 健康检查
```bash
GET http://localhost:9000/health
```

### 认证
```bash
POST /api/v1/auth/login
POST /api/v1/auth/register
POST /api/v1/auth/logout
```

### 斗篷
```bash
GET    /api/v1/cloak/list
POST   /api/v1/cloak/create
GET    /api/v1/cloak/:id
PUT    /api/v1/cloak/:id
DELETE /api/v1/cloak/:id
```

### 落地页
```bash
GET    /api/v1/landing/list
POST   /api/v1/landing/create
GET    /api/v1/landing/:id
PUT    /api/v1/landing/:id
DELETE /api/v1/landing/:id
```

更多 API 文档请查看代码注释。

## 🛠️ 开发命令

### 后端
```bash
# 运行服务
go run cmd/server/main.go

# 构建
go build -o bin/server cmd/server/main.go

# 测试
go test ./...

# 格式化
go fmt ./...
```

### 前端
```bash
# 开发
npm run dev

# 构建
npm run build

# 代码检查
npm run lint

# 格式化
npm run prettier
```

## 📄 配置说明

编辑 `config/config.yaml`:

```yaml
server:
  port: 9000
  mode: debug  # debug 或 release

database:
  host: localhost
  port: 3306
  user: root
  password: ""
  database: go7

redis:
  host: localhost
  port: 6379
  password: ""

jwt:
  secret: ""  # 至少 32 位
  expire_hour: 24
```

## 🚢 部署

### Docker 部署
```bash
# 构建镜像
docker build -t go7:latest .

# 运行容器
docker run -d -p 9000:9000 go7:latest
```

### 生产环境
1. 设置环境变量
2. 修改 `config.yaml` 中的 mode 为 `release`
3. 使用 Nginx 反向代理
4. 配置 SSL 证书

## 📊 系统架构图

```
┌─────────────────────────┐
│   Nginx (负载均衡)       │
└────────┬────────────────┘
         │
    ┌────▼────┐  ┌─────────┐
    │ Go API  │  │ Go API  │  (多实例)
    │ :9000   │  │ :9001   │
    └────┬────┘  └────┬────┘
         │            │
    ┌────▼────────────▼────┐
    │   Redis (缓存)        │
    └────────┬──────────────┘
             │
    ┌────────▼──────────────┐
    │   MySQL (数据库)      │
    └───────────────────────┘
```

## 📞 技术支持

如有问题，请查看 `Go项目重构计划.md` 了解详细的技术设计。

## 📜 许可证

MIT License

