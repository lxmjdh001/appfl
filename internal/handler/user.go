package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"go7/internal/model"
	"go7/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(db),
	}
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录接口
// @Tags 认证管理
// @Accept json
// @Produce json
// @Param login body model.LoginRequest true "登录信息"
// @Success 200 {object} Response{data=model.LoginResponse} "登录成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "用户名或密码错误"
// @Failure 500 {object} Response "内部服务器错误"
// @Router /api/v1/auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	loginResp, err := h.userService.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登录成功",
		"data":    loginResp,
	})
}

// Register 用户注册
// @Summary 用户注册
// @Description 用户注册接口
// @Tags 认证管理
// @Accept json
// @Produce json
// @Param register body model.RegisterRequest true "注册信息"
// @Success 200 {object} Response{data=model.User} "注册成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 409 {object} Response "用户名已存在"
// @Failure 500 {object} Response "内部服务器错误"
// @Router /api/v1/auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Email    string `json:"email"`
		Nickname string `json:"nickname"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userService.CreateUser(req.Username, req.Password, req.Email, req.Nickname)
	if err != nil {
		if err.Error() == "用户名已存在" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "注册成功",
		"data":    user,
	})
}

// GetCurrentUser 获取当前用户信息
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	// 从请求头获取token
	token := c.GetHeader("Authorization")
	if token != "" {
		// 移除 "Bearer " 前缀
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}
	}

	// 如果没有token，返回空用户信息（让前端显示转圈）
	if token == "" {
		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "获取成功",
			"data":    nil,
		})
		return
	}

	// 验证token并获取用户信息
	userID, _, err := h.userService.VerifyToken(token)
	if err != nil {
		// token无效，返回空用户信息
		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "获取成功",
			"data":    nil,
		})
		return
	}

	// 根据userID获取真实用户信息
	userInfo, err := h.userService.GetUserByID(userID)
	if err != nil {
		// 获取用户信息失败，返回空用户信息
		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "获取成功",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    userInfo,
	})
}

// Logout 用户登出
// @Summary 用户登出
// @Description 用户登出接口
// @Tags 认证管理
// @Produce json
// @Success 200 {object} Response "登出成功"
// @Router /api/v1/auth/logout [post]
func (h *UserHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登出成功",
	})
}

// GoogleLogin Google登录
// @Summary Google登录
// @Description Google OAuth登录接口
// @Tags 认证管理
// @Accept json
// @Produce json
// @Param login body model.GoogleLoginRequest true "Google凭证"
// @Success 200 {object} Response "登录成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 401 {object} Response "Google Token验证失败"
// @Failure 500 {object} Response "内部服务器错误"
// @Router /api/v1/auth/google/login [post]
func (h *UserHandler) GoogleLogin(c *gin.Context) {
	var req model.GoogleLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 验证Google Token
	googleUserInfo, err := h.verifyGoogleToken(req.Credential)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "Google Token验证失败",
			"error":   err.Error(),
		})
		return
	}

	// 提取Google用户信息
	googleID := googleUserInfo["sub"].(string)
	email := googleUserInfo["email"].(string)
	name := googleUserInfo["name"].(string)
	picture := ""
	if pic, ok := googleUserInfo["picture"].(string); ok {
		picture = pic
	}

	// 先尝试通过GoogleID查找用户
	user, err := h.userService.GetUserByGoogleID(googleID)
	if err != nil {
		// 用户不存在，尝试通过邮箱查找
		user, err = h.userService.GetUserByEmail(email)
		if err != nil {
			// 邮箱也不存在，创建新用户
			user, err = h.userService.CreateUserFromGoogle(googleID, email, name, picture)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    500,
					"message": "创建用户失败",
					"error":   err.Error(),
				})
				return
			}
		} else {
			// 邮箱存在但GoogleID为空，绑定GoogleID
			user.GoogleID = googleID
			user.OAuthProvider = "google"
			user.EmailVerified = true
			if user.Avatar == "" {
				user.Avatar = picture
			}
			h.userService.GetDB().Save(user)
		}
	}

	// 检查用户状态
	if !user.Status {
		c.JSON(http.StatusForbidden, gin.H{
			"code":    403,
			"message": "账号已被禁用",
		})
		return
	}

	// 生成JWT Token
	token, err := h.userService.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "生成Token失败",
			"error":   err.Error(),
		})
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
				"role":     user.Role,
			},
		},
	})
}

// verifyGoogleToken 验证Google Token
func (h *UserHandler) verifyGoogleToken(credential string) (map[string]interface{}, error) {
	// 调用Google的tokeninfo API验证token
	url := "https://oauth2.googleapis.com/tokeninfo?id_token=" + credential
	
	ctx := context.Background()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var tokenInfo map[string]interface{}
	if err := json.Unmarshal(body, &tokenInfo); err != nil {
		return nil, err
	}

	return tokenInfo, nil
}
