# 🔐 谷歌账号登录对接指南

## 📋 前置准备

### 1. 谷歌开发者账号准备
- 需要：一个普通Gmail邮箱（免费）
- 不需要：企业资质、付费认证

### 2. 创建Google Cloud项目

#### 步骤1：创建OAuth凭据
1. 访问 [Google Cloud Console](https://console.cloud.google.com/)
2. 创建新项目（例如：AppFL）
3. 导航到 **API和服务 > 凭据**
4. 点击 **创建凭据 > OAuth 2.0 客户端ID**

#### 步骤2：配置OAuth同意屏幕
1. 选择 **外部** 用户类型（无需认证）
2. 填写应用信息：
   - 应用名称：AppFL
   - 用户支持电子邮件：你的Gmail
   - 授权域名：yourdomain.com（可选）
   - 开发者联系信息：你的Gmail
3. 添加范围：
   - `email`
   - `profile`
   - `openid`

#### 步骤3：创建Web应用凭据
1. 应用类型：**Web应用**
2. 名称：AppFL Web Client
3. 已授权的JavaScript来源：
   ```
   http://localhost:8000
   http://localhost:8002
   https://yourdomain.com
   ```
4. 已授权的重定向URI：
   ```
   http://localhost:8000/api/auth/google/callback
   http://localhost:9000/api/v1/auth/google/callback
   https://yourdomain.com/api/auth/google/callback
   ```

5. 保存后获得：
   - **客户端ID**：类似 `xxxxx.apps.googleusercontent.com`
   - **客户端密钥**：类似 `GOCSPX-xxxxx`

---

## 🚀 技术实现

### 方案A：前端直接对接（推荐 ✅）

#### 优点：
- ✅ 实现简单，用户体验好
- ✅ 弹窗登录，无页面跳转
- ✅ 前后端分离清晰

#### 前端实现步骤

##### 1. 安装依赖
```bash
cd web
npm install @react-oauth/google
```

##### 2. 配置环境变量
创建 `web/.env.local`：
```bash
# Google OAuth配置
GOOGLE_CLIENT_ID=你的客户端ID.apps.googleusercontent.com
```

##### 3. 修改登录页面
编辑 `web/src/pages/user/login/index.tsx`：

```typescript
import { GoogleOAuthProvider, GoogleLogin } from '@react-oauth/google';

// 在LoginForm中添加Google登录按钮
<GoogleOAuthProvider clientId={process.env.GOOGLE_CLIENT_ID || ''}>
  <GoogleLogin
    onSuccess={async (credentialResponse) => {
      try {
        // 发送Google token到后端验证
        const response = await fetch('http://localhost:9000/api/v1/auth/google/login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            credential: credentialResponse.credential,
          }),
        });
        
        const data = await response.json();
        if (data.code === 200 && data.data.token) {
          localStorage.setItem('token', data.data.token);
          message.success('Google登录成功！');
          await fetchUserInfo();
          window.location.href = '/';
        }
      } catch (error) {
        message.error('Google登录失败');
      }
    }}
    onError={() => {
      message.error('Google登录失败');
    }}
    text="signin_with"
    shape="rectangular"
    theme="outline"
    size="large"
    width="330"
  />
</GoogleOAuthProvider>
```

#### 后端实现步骤

##### 1. 安装依赖
```bash
go get google.golang.org/api/oauth2/v2
go get google.golang.org/api/option
```

##### 2. 配置环境变量
编辑 `config/config.yaml`：
```yaml
google:
  client_id: "你的客户端ID.apps.googleusercontent.com"
  client_secret: "GOCSPX-xxxxx"
```

##### 3. 后端验证Google Token
创建 `internal/handler/google_auth.go`：

```go
package handler

import (
	"context"
	"net/http"
	"google.golang.org/api/oauth2/v2"
	"google.golang.org/api/option"
	"github.com/gin-gonic/gin"
)

// GoogleLoginRequest Google登录请求
type GoogleLoginRequest struct {
	Credential string `json:"credential" binding:"required"`
}

// GoogleLogin Google登录处理
func (h *UserHandler) GoogleLogin(c *gin.Context) {
	var req GoogleLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 验证Google Token
	ctx := context.Background()
	oauth2Service, err := oauth2.NewService(ctx, option.WithHTTPClient(http.DefaultClient))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "验证服务初始化失败"})
		return
	}

	tokenInfo, err := oauth2Service.Tokeninfo().IdToken(req.Credential).Do()
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Google Token验证失败"})
		return
	}

	// 检查用户是否存在，不存在则创建
	email := tokenInfo.Email
	user, err := h.userService.GetUserByEmail(email)
	if err != nil {
		// 创建新用户
		user, err = h.userService.CreateUserFromGoogle(
			email,
			tokenInfo.Name,
			tokenInfo.Picture,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
			return
		}
	}

	// 生成JWT Token
	token, err := h.userService.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成Token失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登录成功",
		"data": gin.H{
			"token": token,
			"user": gin.H{
				"id":       user.ID,
				"username": user.Username,
				"email":    user.Email,
				"nickname": user.Nickname,
				"avatar":   user.Avatar,
			},
		},
	})
}
```

##### 4. 添加路由
编辑 `internal/api/routes.go`，在auth组中添加：

```go
auth := v1.Group("/auth")
{
	auth.POST("/login", userHandler.Login)
	auth.POST("/register", userHandler.Register)
	auth.POST("/logout", userHandler.Logout)
	auth.POST("/google/login", userHandler.GoogleLogin) // 新增
}
```

##### 5. 扩展User Service
编辑 `internal/service/user.go`，添加方法：

```go
// GetUserByEmail 根据邮箱获取用户
func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := s.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

// CreateUserFromGoogle 从Google信息创建用户
func (s *UserService) CreateUserFromGoogle(email, name, avatar string) (*model.User, error) {
	user := &model.User{
		Username: email,
		Email:    email,
		Nickname: name,
		Avatar:   avatar,
		Password: "", // Google登录用户无密码
		Role:     "user",
	}
	
	err := s.db.Create(user).Error
	if err != nil {
		return nil, err
	}
	
	return user, nil
}
```

---

### 方案B：后端OAuth流程（更安全 🔒）

如果你需要更高的安全性，可以使用后端OAuth流程：

#### 流程图
```
用户点击登录
    ↓
前端跳转到后端 /api/v1/auth/google/authorize
    ↓
后端重定向到Google授权页面
    ↓
用户授权后Google回调后端 /api/v1/auth/google/callback
    ↓
后端获取用户信息并创建会话
    ↓
后端重定向到前端首页（携带token）
```

#### 后端代码（简化版）

```go
package handler

import (
	"context"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"github.com/gin-gonic/gin"
)

var googleOAuthConfig = &oauth2.Config{
	ClientID:     "你的客户端ID",
	ClientSecret: "你的客户端密钥",
	RedirectURL:  "http://localhost:9000/api/v1/auth/google/callback",
	Scopes: []string{
		"https://www.googleapis.com/auth/userinfo.email",
		"https://www.googleapis.com/auth/userinfo.profile",
	},
	Endpoint: google.Endpoint,
}

// GoogleAuthorize 跳转到Google授权页面
func (h *UserHandler) GoogleAuthorize(c *gin.Context) {
	url := googleOAuthConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	c.Redirect(302, url)
}

// GoogleCallback Google回调处理
func (h *UserHandler) GoogleCallback(c *gin.Context) {
	code := c.Query("code")
	token, err := googleOAuthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.JSON(500, gin.H{"error": "获取token失败"})
		return
	}
	
	// 使用token获取用户信息
	client := googleOAuthConfig.Client(context.Background(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	// ... 处理用户信息并创建会话
	
	c.Redirect(302, "http://localhost:8000/?token="+jwtToken)
}
```

---

## 🎨 UI集成建议

### 登录页面布局示例

```typescript
<LoginForm ...>
  {/* 原有的账号密码登录 */}
  <ProFormText name="username" ... />
  <ProFormText.Password name="password" ... />
  
  {/* 分割线 */}
  <Divider>或</Divider>
  
  {/* Google登录按钮 */}
  <div style={{ display: 'flex', justifyContent: 'center', marginTop: 24 }}>
    <GoogleLogin
      onSuccess={handleGoogleLogin}
      onError={() => message.error('Google登录失败')}
      text="signin_with"
      shape="rectangular"
      theme="outline"
      size="large"
    />
  </div>
</LoginForm>
```

---

## 🔒 安全注意事项

### 1. Token验证
- ✅ 后端必须验证Google返回的token
- ✅ 检查token的issuer（iss）是否为Google
- ✅ 检查audience（aud）是否为你的客户端ID
- ✅ 检查token是否过期

### 2. HTTPS要求
- 生产环境必须使用HTTPS
- 开发环境可以使用localhost（Google允许）

### 3. 客户端密钥保护
- ❌ 不要把客户端密钥提交到Git
- ✅ 使用环境变量或配置文件
- ✅ 配置文件加入 `.gitignore`

---

## 📊 数据库变更

### User表需要新增字段

```sql
ALTER TABLE users 
ADD COLUMN google_id VARCHAR(255) UNIQUE COMMENT 'Google用户ID',
ADD COLUMN oauth_provider VARCHAR(50) COMMENT '登录方式：local/google',
ADD COLUMN email_verified BOOLEAN DEFAULT FALSE COMMENT '邮箱是否验证',
ADD INDEX idx_google_id (google_id);
```

### 对应的Go Model修改

```go
type User struct {
	ID            uint      `json:"id" gorm:"primarykey"`
	Username      string    `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Password      string    `json:"-" gorm:"size:255"` // Google登录用户可为空
	Email         string    `json:"email" gorm:"uniqueIndex;size:100"`
	Nickname      string    `json:"nickname" gorm:"size:50"`
	Avatar        string    `json:"avatar" gorm:"size:500"`
	GoogleID      string    `json:"googleId" gorm:"uniqueIndex;size:255;column:google_id"`
	OAuthProvider string    `json:"oauthProvider" gorm:"size:50;default:'local'"`
	EmailVerified bool      `json:"emailVerified" gorm:"default:false"`
	Role          string    `json:"role" gorm:"size:20;default:'user'"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}
```

---

## 🧪 测试步骤

### 开发环境测试
1. 启动后端：`go run cmd/server/main.go`
2. 启动前端：`cd web && npm start`
3. 访问：`http://localhost:8000/user/login`
4. 点击Google登录按钮
5. 选择Google账号授权
6. 自动登录并跳转到首页

---

## 📝 FAQ

### Q1: 需要企业认证吗？
**A:** 不需要。普通Gmail账号即可，但未认证的应用会显示"未验证"警告。

### Q2: 测试阶段如何处理？
**A:** 在Google Cloud Console的OAuth同意屏幕中添加"测试用户"，这些用户可以正常登录。

### Q3: 生产环境部署需要注意什么？
**A:** 
- 必须使用HTTPS
- 配置正确的重定向URI
- 提交应用验证（可选，建议）

### Q4: 如何限制只允许特定域名的邮箱登录？
**A:** 在后端验证时检查邮箱后缀：
```go
if !strings.HasSuffix(email, "@yourdomain.com") {
	c.JSON(403, gin.H{"error": "只允许公司邮箱登录"})
	return
}
```

---

## 🎯 推荐方案总结

**推荐使用方案A（前端直接对接）**，原因：
1. ✅ 实现简单，1小时即可完成
2. ✅ 用户体验好，弹窗登录
3. ✅ 维护成本低
4. ✅ 适合前后端分离架构

**实施优先级**：
1. 前端安装 `@react-oauth/google`
2. Google Cloud创建OAuth凭据（10分钟）
3. 前端集成Google登录按钮（30分钟）
4. 后端实现token验证接口（30分钟）
5. 测试并上线

---

需要我帮你实现完整的代码吗？我可以直接修改你的项目文件。

