package service

import (
	"errors"
	"fmt"
	"go7/internal/model"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		db: db,
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(username, password, email, nickname string) (*model.User, error) {
	// 检查用户名是否已存在
	var existingUser model.User
	if err := s.db.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	user := model.User{
		Username: username,
		Password: string(hashedPassword),
		Email:    email,
		Nickname: nickname,
		Status:   true,
		Role:     "user",
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	return &user, nil
}

// Login 用户登录
func (s *UserService) Login(username, password string) (*model.LoginResponse, error) {
	var user model.User
	if err := s.db.Where("username = ? AND status = ?", username, true).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 生成JWT Token
	token, err := s.generateToken(user.ID, user.Role)
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	return &model.LoginResponse{
		Status:           "ok",
		Type:             "account",
		CurrentAuthority: user.Role,
		Token:            token,
	}, nil
}

// GetUserByID 根据ID获取用户信息
func (s *UserService) GetUserByID(userID uint) (*model.UserInfo, error) {
	var user model.User
	if err := s.db.Where("id = ? AND status = ?", userID, true).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	return &model.UserInfo{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Role:     user.Role,
	}, nil
}

// generateToken 生成JWT Token
func (s *UserService) generateToken(userID uint, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // 24小时过期
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte("your-secret-key")) // 在生产环境中应该使用环境变量
}

// VerifyToken 验证JWT Token
func (s *UserService) VerifyToken(tokenString string) (uint, string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("your-secret-key"), nil
	})

	if err != nil {
		return 0, "", err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID := uint(claims["user_id"].(float64))
		role := claims["role"].(string)
		return userID, role, nil
	}

	return 0, "", errors.New("无效的Token")
}

// GetUserByEmail 根据邮箱获取用户
func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := s.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByGoogleID 根据GoogleID获取用户
func (s *UserService) GetUserByGoogleID(googleID string) (*model.User, error) {
	var user model.User
	err := s.db.Where("google_id = ?", googleID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateUserFromGoogle 从Google信息创建用户
func (s *UserService) CreateUserFromGoogle(googleID, email, name, avatar string) (*model.User, error) {
	user := &model.User{
		Username:      email,
		Email:         email,
		Nickname:      name,
		Avatar:        avatar,
		GoogleID:      googleID,
		OAuthProvider: "google",
		EmailVerified: true, // Google登录的邮箱已验证
		Password:      "",   // Google登录用户无密码
		Role:          "user",
		Status:        true,
	}
	
	err := s.db.Create(user).Error
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

// GenerateToken 生成JWT Token（导出方法供handler使用）
func (s *UserService) GenerateToken(userID uint, role string) (string, error) {
	return s.generateToken(userID, role)
}

// GetDB 获取数据库实例
func (s *UserService) GetDB() *gorm.DB {
	return s.db
}
