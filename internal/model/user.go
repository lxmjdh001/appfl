package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Username      string `json:"username" gorm:"type:varchar(50);not null;unique;comment:用户名"`
	Password      string `json:"-" gorm:"type:varchar(255);comment:密码"`
	Email         string `json:"email" gorm:"type:varchar(100);unique;comment:邮箱"`
	Nickname      string `json:"nickname" gorm:"type:varchar(50);comment:昵称"`
	Avatar        string `json:"avatar" gorm:"type:varchar(255);comment:头像"`
	GoogleID      string `json:"googleId" gorm:"type:varchar(255);unique;column:google_id;comment:Google用户ID"`
	OAuthProvider string `json:"oauthProvider" gorm:"type:varchar(50);default:'local';column:oauth_provider;comment:登录方式:local/google"`
	EmailVerified bool   `json:"emailVerified" gorm:"type:boolean;default:false;column:email_verified;comment:邮箱是否验证"`
	Status        bool   `json:"status" gorm:"type:boolean;default:true;comment:状态"`
	Role          string `json:"role" gorm:"type:varchar(20);default:'user';comment:角色"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// LoginRequest 登录请求结构
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Type     string `json:"type"`
}

// LoginResponse 登录响应结构
type LoginResponse struct {
	Status           string `json:"status"`
	Type             string `json:"type"`
	CurrentAuthority string `json:"currentAuthority"`
	Token            string `json:"token"`
}

// UserInfo 用户信息结构
type UserInfo struct {
	UserID   uint   `json:"userid"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Role     string `json:"role"`
}

// GoogleLoginRequest Google登录请求
type GoogleLoginRequest struct {
	Credential string `json:"credential" binding:"required"`
}
