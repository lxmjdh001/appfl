# 🔐 Google登录功能使用指南

## ✅ 已完成的配置

### 1. Google OAuth凭据
- ✅ 客户端ID: 已配置（通过环境变量）
- ✅ 客户端密钥: 已配置（通过环境变量）
- ✅ 配置方式: 环境变量 `GOOGLE_CLIENT_ID` 和 `GOOGLE_CLIENT_SECRET`

### 2. 数据库变更
执行以下SQL语句更新数据库：

```sql
-- 修改users表支持Google登录
ALTER TABLE users 
MODIFY COLUMN password VARCHAR(255) COMMENT '密码(Google登录用户可为空)',
ADD COLUMN google_id VARCHAR(255) UNIQUE COMMENT 'Google用户ID',
ADD COLUMN oauth_provider VARCHAR(50) DEFAULT 'local' COMMENT '登录方式:local/google',
ADD COLUMN email_verified BOOLEAN DEFAULT FALSE COMMENT '邮箱是否验证',
ADD INDEX idx_google_id (google_id),
MODIFY COLUMN email VARCHAR(100) UNIQUE COMMENT '邮箱';
```

### 3. 后端实现
- ✅ User模型支持Google字段
- ✅ UserService新增Google登录方法
- ✅ UserHandler实现GoogleLogin接口
- ✅ 路由添加 `/api/v1/auth/google/login`

### 4. 前端实现
- ✅ 安装 `@react-oauth/google` 依赖
- ✅ 登录页面集成Google登录按钮
- ✅ 实现Google登录处理逻辑

---

## 🚀 启动步骤

### 1. 设置环境变量
```bash
# macOS/Linux
export GOOGLE_CLIENT_ID="你的客户端ID.apps.googleusercontent.com"
export GOOGLE_CLIENT_SECRET="你的客户端密钥"

# Windows PowerShell
$env:GOOGLE_CLIENT_ID="你的客户端ID.apps.googleusercontent.com"
$env:GOOGLE_CLIENT_SECRET="你的客户端密钥"

# 或者创建 .env 文件（推荐）
echo 'GOOGLE_CLIENT_ID=你的客户端ID' >> .env
echo 'GOOGLE_CLIENT_SECRET=你的客户端密钥' >> .env
```

**重要**: 将你的实际Google OAuth凭据替换到上面的命令中。

### 2. 数据库迁移
```bash
# 连接到MySQL
mysql -u root -p

# 使用数据库
USE go7;

# 执行上面的SQL语句
```

### 3. 启动后端
```bash
cd /Users/chaoteng/Desktop/7c/go7

# 确保环境变量已设置
export GOOGLE_CLIENT_ID="你的客户端ID"
export GOOGLE_CLIENT_SECRET="你的客户端密钥"

# 启动服务
go run cmd/server/main.go
```

后端将在 `http://localhost:9000` 启动。

### 4. 启动前端
前端已经在运行，访问：
- 本地: `http://localhost:8002`
- 网络: `http://192.168.1.12:8002`

---

## 🎯 使用流程

### 用户登录流程
1. 访问登录页面: `http://localhost:8002/user/login`
2. 看到两种登录方式：
   - **账号密码登录**（原有方式）
   - **Google登录**（新增方式）

3. 点击 "Sign in with Google" 按钮
4. 弹出Google授权窗口
5. 选择Google账号并授权
6. 自动完成登录并跳转到首页

### 首次Google登录
- 系统会自动创建账号
- 用户名和邮箱都是Google邮箱
- 昵称使用Google显示名称
- 头像使用Google头像
- 邮箱自动标记为已验证
- 默认角色为 `user`

### 已有账号关联Google
如果邮箱已存在但没有绑定Google：
- 系统会自动关联Google账号
- 下次可以用Google直接登录

---

## 🔧 Google Cloud Console配置

### 必需配置
在 [Google Cloud Console](https://console.cloud.google.com/) 中：

1. **OAuth同意屏幕**
   - 用户类型: 外部
   - 应用名称: AppFL
   - 授权域名: yourdomain.com（可选）

2. **OAuth 2.0客户端ID**
   - 应用类型: Web应用
   - 已授权的JavaScript来源:
     ```
     http://localhost:8002
     http://localhost:8000
     https://yourdomain.com
     ```
   - 已授权的重定向URI:
     ```
     http://localhost:8002
     http://localhost:9000/api/v1/auth/google/login
     https://yourdomain.com/api/v1/auth/google/login
     ```

3. **测试用户**（开发阶段）
   - 在OAuth同意屏幕添加测试用户
   - 只有测试用户可以登录

---

## 🧪 测试步骤

### 准备工作
1. ✅ 执行数据库迁移SQL
2. ✅ 确保后端服务运行在 9000端口
3. ✅ 确保前端服务运行在 8002端口
4. ✅ 在Google Cloud添加测试用户

### 测试Case

#### Case 1: 新用户Google登录
1. 使用从未注册过的Google账号
2. 点击 "Sign in with Google"
3. 完成Google授权
4. **预期结果**:
   - ✅ 创建新用户
   - ✅ 自动登录成功
   - ✅ 跳转到首页
   - ✅ 右上角显示Google昵称和头像

#### Case 2: 已有用户关联Google
1. 使用账号密码创建用户（邮箱: test@gmail.com）
2. 使用相同邮箱的Google账号登录
3. **预期结果**:
   - ✅ 自动关联Google账号
   - ✅ 登录成功
   - ✅ 下次可以用Google直接登录

#### Case 3: Google登录后再次登录
1. 退出登录
2. 再次点击 "Sign in with Google"
3. **预期结果**:
   - ✅ 直接登录，无需创建新用户
   - ✅ 保留原有用户数据

#### Case 4: 切换账号
1. 使用Google账号A登录
2. 退出登录
3. 使用Google账号B登录
4. **预期结果**:
   - ✅ 创建两个不同的用户
   - ✅ 各自独立的数据

---

## 🔒 安全检查

### 后端验证
```go
// 验证Google Token
// 1. 调用Google API验证token
// 2. 检查token有效性
// 3. 提取用户信息
```

### 数据保护
- ✅ 客户端密钥存储在配置文件（不提交到Git）
- ✅ Token在localStorage中存储
- ✅ API请求携带JWT Token
- ✅ Google返回的用户信息经过验证

---

## 📊 数据库查询

### 查看Google登录用户
```sql
SELECT id, username, email, nickname, google_id, oauth_provider, email_verified
FROM users
WHERE oauth_provider = 'google';
```

### 查看所有用户及登录方式
```sql
SELECT 
  id,
  username,
  email,
  oauth_provider,
  CASE 
    WHEN oauth_provider = 'google' THEN 'Google登录'
    ELSE '账号密码登录'
  END AS login_method,
  created_at
FROM users
ORDER BY created_at DESC;
```

---

## 🐛 常见问题

### Q1: 点击Google登录按钮没反应
**A:** 检查浏览器控制台是否有错误
- 确认客户端ID是否正确
- 确认前端服务运行正常
- 确认网络连接正常

### Q2: Google登录后提示401错误
**A:** 检查后端日志
- 确认后端服务运行正常
- 确认数据库连接正常
- 确认Google Token验证接口可访问

### Q3: 创建用户失败
**A:** 检查数据库
- 确认已执行数据库迁移SQL
- 确认users表有新增的字段
- 查看MySQL错误日志

### Q4: 显示"未验证的应用"警告
**A:** 这是正常的
- 开发阶段Google会显示此警告
- 点击"继续"即可
- 生产环境需要提交应用验证

---

## 🎨 自定义配置

### 修改Google按钮样式
编辑 `web/src/pages/user/login/index.tsx`：
```typescript
<GoogleLogin
  onSuccess={handleGoogleLogin}
  onError={() => message.error('Google登录失败')}
  text="signin_with"      // 可选: signin_with, signup_with, continue_with, signin
  shape="rectangular"      // 可选: rectangular, pill, circle, square
  theme="outline"          // 可选: outline, filled_blue, filled_black
  size="large"             // 可选: large, medium, small
  width="330"
/>
```

### 限制特定域名邮箱登录
编辑 `internal/handler/user.go` 的 `GoogleLogin` 方法：
```go
// 只允许特定域名邮箱
if !strings.HasSuffix(email, "@yourdomain.com") {
    c.JSON(http.StatusForbidden, gin.H{
        "code":    403,
        "message": "只允许公司邮箱登录",
    })
    return
}
```

---

## 📝 后续优化建议

### 1. 添加Google账号解绑功能
允许用户解绑Google账号，使用账号密码登录。

### 2. 多平台登录支持
- Facebook登录
- GitHub登录
- 微信登录

### 3. 账号合并
如果用户既用账号密码注册，又用Google登录，提供合并账号功能。

### 4. 登录日志
记录用户登录方式和时间，用于安全审计。

---

## ✅ 完成检查清单

- [x] Google Cloud OAuth凭据创建
- [x] 后端配置文件更新
- [x] 数据库表结构迁移
- [x] User模型字段添加
- [x] UserService方法实现
- [x] UserHandler接口实现
- [x] API路由注册
- [x] 前端依赖安装
- [x] 登录页面UI集成
- [x] Google登录逻辑实现
- [ ] 数据库SQL执行
- [ ] 功能测试验证
- [ ] 生产环境部署

---

**现在可以开始测试Google登录功能了！** 🎉

