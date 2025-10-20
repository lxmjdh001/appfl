# 🌍 海外分流系统 (AppFL)

一个基于Go + React的高性能海外分流管理系统，支持WhatsApp、KakaoTalk、Line、Telegram等多平台服务管理。

## ✨ 核心功能

### 🚀 多平台服务管理
- **WhatsApp**: 支持wa.me链接和手机号分流
- **KakaoTalk**: KakaoTalk链接管理
- **Line**: Line链接和ID管理  
- **Telegram**: Telegram链接和用户名管理

### 📊 智能分流系统
- **访问规则**: 顺序访问 / 随机访问
- **IP锁定**: 确保同一IP始终访问同一客服
- **实时统计**: UV/PV统计，支持HyperLogLog高效统计
- **分流数据编辑**: 支持实时编辑链接内容

### 🎨 现代化界面
- **主题切换**: 浅色/深色主题一键切换
- **响应式设计**: 适配各种设备
- **顶部导航**: 现代化布局设计
- **全屏背景**: 可自定义背景图案

## 🛠️ 技术架构

### 后端技术栈
- **Go 1.21+**: 高性能后端语言
- **Gin**: 轻量级Web框架
- **GORM**: ORM数据库操作
- **Redis**: 缓存和统计存储
- **MySQL**: 主数据库

### 前端技术栈
- **React 19**: 现代化前端框架
- **Ant Design Pro**: 企业级UI组件库
- **TypeScript**: 类型安全
- **UmiJS**: 前端工程化框架

## 🚀 快速部署

### 环境要求
- Go 1.21+
- Node.js 18+
- MySQL 8.0+
- Redis 6.0+

### 1. 克隆项目
```bash
git clone git@github.com:lxmjdh001/appfl.git
cd appfl
```

### 2. 后端部署
```bash
# 安装依赖
go mod tidy

# 配置数据库
cp config/config.yaml.example config/config.yaml
# 编辑 config/config.yaml 配置数据库连接

# 启动后端服务
go run cmd/server/main.go
# 或使用脚本启动
./scripts/start.sh
```

### 3. 前端部署
```bash
cd web

# 安装依赖
npm install

# 启动开发服务器
npm start

# 构建生产版本
npm run build
```

### 4. 数据库初始化
```bash
# 自动创建表结构（首次运行时会自动创建）
# 或手动执行SQL脚本
```

## 📋 API接口文档

### 服务管理接口
```bash
# WhatsApp服务
GET    /api/v1/whatsapp/services          # 获取服务列表
POST   /api/v1/whatsapp/services          # 创建服务
PUT    /api/v1/whatsapp/services/:id       # 更新服务
DELETE /api/v1/whatsapp/services/:id       # 删除服务
PUT    /api/v1/whatsapp/link/edit          # 编辑链接内容

# KakaoTalk服务
GET    /api/v1/kakao/services              # 获取服务列表
POST   /api/v1/kakao/services              # 创建服务
PUT    /api/v1/kakao/services/:id          # 更新服务
DELETE /api/v1/kakao/services/:id          # 删除服务
PUT    /api/v1/kakao/link/edit             # 编辑链接内容

# Line服务
GET    /api/v1/line/services               # 获取服务列表
POST   /api/v1/line/services               # 创建服务
PUT    /api/v1/line/services/:id           # 更新服务
DELETE /api/v1/line/services/:id           # 删除服务
PUT    /api/v1/line/link/edit              # 编辑链接内容

# Telegram服务
GET    /api/v1/tg/services                 # 获取服务列表
POST   /api/v1/tg/services                 # 创建服务
PUT    /api/v1/tg/services/:id             # 更新服务
DELETE /api/v1/tg/services/:id              # 删除服务
PUT    /api/v1/tg/link/edit                # 编辑链接内容
```

### 统计接口
```bash
# 访问统计
GET    /api/v1/{platform}/stats            # 获取统计数据
GET    /api/v1/{platform}/traffic-data     # 获取分流数据
GET    /api/v1/{platform}/historical-stats # 获取历史统计
```

### 短链跳转
```bash
# 短链访问
GET    /s/:shortCode                       # KakaoTalk短链
GET    /w/:shortCode                       # WhatsApp短链
GET    /l/:shortCode                       # Line短链
GET    /t/:shortCode                       # Telegram短链
```

## 🔧 配置说明

### 数据库配置 (config/config.yaml)
```yaml
database:
  host: localhost
  port: 3306
  username: root
  password: password
  dbname: appfl

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0

server:
  port: 9000
  mode: release
```

### 前端配置 (web/config/config.ts)
```typescript
// API基础URL
const API_BASE_URL = 'http://localhost:9000/api/v1';

// 代理配置
proxy: {
  '/api': {
    target: 'http://localhost:9000',
    changeOrigin: true,
  },
}
```

## 📊 性能指标

- **并发处理**: 支持1秒10000请求
- **响应时间**: 平均响应时间 < 100ms
- **内存占用**: Redis HyperLogLog仅需12KB统计数百万UV
- **数据库**: 支持高并发读写操作

## 🔐 安全特性

- **中间件认证**: JWT Token认证
- **CORS配置**: 跨域请求控制
- **限流保护**: 防止恶意请求
- **错误恢复**: 自动错误处理和恢复
- **IP锁定**: 防止恶意刷量

## 🎯 使用场景

### 客服分流
- 多平台客服链接统一管理
- 智能分流减少客服压力
- 实时统计客服工作量

### 营销推广
- 多平台推广链接管理
- A/B测试不同链接效果
- 精准统计转化率

### 业务监控
- 实时访问统计
- 异常流量监控
- 业务数据分析

## 🤝 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 📞 联系方式

- 项目链接: [https://github.com/lxmjdh001/appfl](https://github.com/lxmjdh001/appfl)
- 问题反馈: [Issues](https://github.com/lxmjdh001/appfl/issues)

## 🙏 致谢

- [Ant Design Pro](https://pro.ant.design/) - 企业级UI设计语言
- [Gin](https://gin-gonic.com/) - Go Web框架
- [GORM](https://gorm.io/) - Go ORM库
- [Redis](https://redis.io/) - 内存数据库

---

⭐ 如果这个项目对你有帮助，请给它一个星标！