package model

import (
	"strings"
	"time"
	"gorm.io/gorm"
)

// WhatsAppService WhatsApp 客服服务
type WhatsAppService struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ShortCode   string    `json:"shortCode" gorm:"uniqueIndex;size:50;not null" binding:"required"`
	ServiceName string    `json:"serviceName" gorm:"size:100;not null" binding:"required"`
	Description string    `json:"description" gorm:"size:500"`
	RedirectType string   `json:"redirectType" gorm:"size:10;default:'phone';comment:跳转类型:link链接跳转/phone手机号跳转"`
	Domains     string    `json:"domains" gorm:"type:text;comment:客服链接或手机号列表，逗号分隔"`
	LinkStatuses string   `json:"linkStatuses" gorm:"type:text;comment:客服链接的启用状态，JSON格式"`
	LinkRemarks  string   `json:"linkRemarks" gorm:"type:text;comment:客服链接的备注，JSON格式"`
	LinkCustomerIds string `json:"linkCustomerIds" gorm:"type:text;comment:客服链接的客服ID，JSON格式"`
	LinkGreetings string  `json:"linkGreetings" gorm:"type:text;comment:客服链接的问候语，JSON格式"`
	AccessRule  string    `json:"accessRule" gorm:"size:10;default:'order';comment:访问规则:order顺序/random随机"`
	LockIP      bool      `json:"lockIP" gorm:"default:false;comment:IP锁定功能"`
	GlobalGreeting string `json:"globalGreeting" gorm:"type:text;comment:全局问候语"`
	GreetingMode string   `json:"greetingMode" gorm:"size:10;default:'single';comment:问候语模式:single单条/batch批量"`
	GreetingPool string   `json:"greetingPool" gorm:"type:text;comment:批量问候语池，换行分隔"`
	CurrentGreetingIndex int `json:"currentGreetingIndex" gorm:"default:0;comment:当前问候语索引"`
	Status      bool      `json:"status" gorm:"default:true"` // 服务状态：启用/禁用
	Sort        int       `json:"sort" gorm:"default:0"`      // 排序权重
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联的统计数据
	Stats []WhatsAppStats `json:"stats,omitempty" gorm:"foreignKey:ServiceID"`
}

// WhatsAppStats WhatsApp 统计数据
type WhatsAppStats struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	ServiceID uint   `json:"serviceId" gorm:"not null"`
	ShortCode string `json:"shortCode" gorm:"size:50;not null"`
	TargetURL string `json:"targetUrl" gorm:"size:500"` // 目标链接，空字符串表示服务级别统计
	Date      string `json:"date" gorm:"size:10;not null"` // 格式：2025-01-01
	UV        int64  `json:"uv" gorm:"default:0"` // 独立访客数
	PV        int64  `json:"pv" gorm:"default:0"` // 页面访问数
	IP        string `json:"ip" gorm:"size:45"`   // 访问IP（代表IP）
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	// 关联的服务
	Service WhatsAppService `json:"service,omitempty" gorm:"foreignKey:ServiceID"`
}

// GetDomainList 获取服务配置的所有域名或手机号列表
func (w *WhatsAppService) GetDomainList() []string {
	if w.Domains == "" {
		return []string{}
	}
	
	var domains []string
	// 支持换行和逗号分割
	for _, domain := range strings.Split(w.Domains, ",") {
		domain = strings.TrimSpace(domain)
		if domain != "" {
			domains = append(domains, domain)
		}
	}
	return domains
}

// GetRedirectTypeText 获取跳转类型的文本描述
func (w *WhatsAppService) GetRedirectTypeText() string {
	switch w.RedirectType {
	case "link":
		return "链接跳转"
	case "phone":
		return "手机号"
	default:
		return "手机号"
	}
}

// GetGreetingPoolList 获取批量问候语列表
func (w *WhatsAppService) GetGreetingPoolList() []string {
	if w.GreetingPool == "" {
		return []string{}
	}
	
	var greetings []string
	for _, greeting := range strings.Split(w.GreetingPool, "\n") {
		greeting = strings.TrimSpace(greeting)
		if greeting != "" {
			greetings = append(greetings, greeting)
		}
	}
	return greetings
}

// GetCurrentGreeting 获取当前问候语（支持批量轮询）
func (w *WhatsAppService) GetCurrentGreeting() string {
	if w.GreetingMode == "batch" && w.GreetingPool != "" {
		greetings := w.GetGreetingPoolList()
		if len(greetings) > 0 {
			index := w.CurrentGreetingIndex % len(greetings)
			return greetings[index]
		}
	}
	return w.GlobalGreeting
}

// WhatsAppServiceCreateRequest 创建WhatsApp服务请求
type WhatsAppServiceCreateRequest struct {
	ServiceName    string `json:"serviceName" binding:"required"`
	Description    string `json:"description"`
	RedirectType   string `json:"redirectType"`
	Domains        string `json:"domains" binding:"required"`
	AccessRule     string `json:"accessRule"`
	LockIP         bool   `json:"lockIP"`
	GlobalGreeting string `json:"globalGreeting"`
	GreetingMode   string `json:"greetingMode"`
	GreetingPool   string `json:"greetingPool"`
	Status         bool   `json:"status"`
	Sort           int    `json:"sort"`
}

// WhatsAppServiceUpdateRequest 更新WhatsApp服务请求
type WhatsAppServiceUpdateRequest struct {
	ServiceName    string            `json:"serviceName"`
	Description    string            `json:"description"`
	RedirectType   string            `json:"redirectType"`
	Domains        string            `json:"domains"`
	AccessRule     string            `json:"accessRule"`
	LockIP         bool              `json:"lockIP"`
	GlobalGreeting string            `json:"globalGreeting"`
	GreetingMode   string            `json:"greetingMode"`
	GreetingPool   string            `json:"greetingPool"`
	Status         bool              `json:"status"`
	Sort           int               `json:"sort"`
	LinkStatuses   map[string]bool   `json:"linkStatuses"`   // 客服链接的启用状态
	LinkRemarks    map[string]string `json:"linkRemarks"`    // 客服链接的备注
	LinkGreetings  map[string]string `json:"linkGreetings"`  // 客服链接的问候语
}

// WhatsAppServiceResponse WhatsApp服务响应
type WhatsAppServiceResponse struct {
	ID             uint      `json:"id"`
	ServiceName    string    `json:"serviceName"`
	Description    string    `json:"description"`
	ShortCode      string    `json:"shortCode"`
	RedirectType   string    `json:"redirectType"`
	Domains        string    `json:"domains"`
	LinkStatuses   string    `json:"linkStatuses"`
	LinkRemarks    string    `json:"linkRemarks"`
	LinkGreetings  string    `json:"linkGreetings"`
	AccessRule     string    `json:"accessRule"`
	LockIP         bool      `json:"lockIP"`
	GlobalGreeting string    `json:"globalGreeting"`
	GreetingMode   string    `json:"greetingMode"`
	GreetingPool   string    `json:"greetingPool"`
	CurrentGreetingIndex int `json:"currentGreetingIndex"`
	Status         bool      `json:"status"`
	Sort           int       `json:"sort"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// TableName 指定表名
func (WhatsAppService) TableName() string {
	return "whatsapp_services"
}

// TableName 指定表名
func (WhatsAppStats) TableName() string {
	return "whatsapp_stats"
}

