package model

import (
	"strings"
	"time"
	"gorm.io/gorm"
)

// LineService Line服务模型
type LineService struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 基本信息
	Name        string `json:"name" gorm:"size:100;not null;comment:服务名称"`
	Description string `json:"description" gorm:"size:500;comment:服务描述"`
	ShortCode   string `json:"shortCode" gorm:"size:6;uniqueIndex;not null;comment:短链接码"`
	Remark      string `json:"remark" gorm:"size:200;comment:备注"`
	
	// 跳转类型配置
	RedirectType string `json:"redirectType" gorm:"size:10;default:'id';comment:跳转类型:link链接跳转/id拼凑跳转"`
	
	// 域名配置 - 存储多个域名，用逗号分隔，最多5000条
	Domains      string `json:"domains" gorm:"type:text;comment:域名列表，逗号分隔"`
	LinkStatuses string `json:"linkStatuses" gorm:"type:text;comment:链接启用状态(JSON格式)"`
	LinkRemarks  string `json:"linkRemarks" gorm:"type:text;comment:链接备注(JSON格式)"`
	
	// 访问规则
	AccessRule  string `json:"accessRule" gorm:"size:10;default:'order';comment:访问规则:order顺序/random随机"`
	LockIP      bool   `json:"lockIP" gorm:"default:false;comment:锁定IP"`
	
	// 状态
	Status      bool   `json:"status" gorm:"default:true;comment:状态"`
	Sort        int    `json:"sort" gorm:"default:0;comment:排序"`
}

// TableName 指定表名
func (LineService) TableName() string {
	return "line_services"
}

// LineServiceCreateRequest 创建Line服务请求
type LineServiceCreateRequest struct {
	Name         string `json:"name" binding:"required"`
	Description  string `json:"description"`
	RedirectType string `json:"redirectType"`
	Domains      string `json:"domains" binding:"required"`
	AccessRule   string `json:"accessRule"`
	LockIP       bool   `json:"lockIP"`
	Status       bool   `json:"status"`
	Sort         int    `json:"sort"`
	Remark       string `json:"remark"`
}

// LineServiceUpdateRequest 更新Line服务请求
type LineServiceUpdateRequest struct {
	Name         string              `json:"name"`
	Description  string              `json:"description"`
	RedirectType string              `json:"redirectType"`
	Domains      string              `json:"domains"`
	AccessRule   string              `json:"accessRule"`
	LockIP       bool                `json:"lockIP"`
	Status       bool                `json:"status"`
	Sort         int                 `json:"sort"`
	Remark       string              `json:"remark"`
	LinkStatuses map[string]bool     `json:"linkStatuses"` // 客服链接的启用状态，key为domain，value为是否启用
	LinkRemarks  map[string]string   `json:"linkRemarks"`  // 客服链接的备注，key为domain，value为备注
}

// LineServiceResponse Line服务响应
type LineServiceResponse struct {
	ID           uint      `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	ShortCode    string    `json:"shortCode"`
	Remark       string    `json:"remark"`
	RedirectType string    `json:"redirectType"`
	Domains      string    `json:"domains"`
	LinkStatuses string    `json:"linkStatuses"`
	LinkRemarks  string    `json:"linkRemarks"`
	AccessRule   string    `json:"accessRule"`
	LockIP       bool      `json:"lockIP"`
	Status       bool      `json:"status"`
	Sort         int       `json:"sort"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// LineLinkDetail 单个客服链接的详细数据
type LineLinkDetail struct {
	ServiceID   uint    `json:"serviceId"`
	ServiceName string  `json:"serviceName"`
	ShortCode   string  `json:"shortCode"`
	URL         string  `json:"url"`
	Remark      string  `json:"remark"`
	Status      bool    `json:"status"`
	UV          int64   `json:"uv"`
	PV          int64   `json:"pv"`
	Percentage  float64 `json:"percentage"` // 占比%
}

// GetDomainList 获取域名列表
func (l *LineService) GetDomainList() []string {
	if l.Domains == "" {
		return []string{}
	}
	
	domainList := strings.Split(l.Domains, ",")
	var cleanDomains []string
	for _, domain := range domainList {
		domain = strings.TrimSpace(domain)
		if domain != "" {
			cleanDomains = append(cleanDomains, domain)
		}
	}
	return cleanDomains
}

// GetDomainList 获取域名列表(Response版本)
func (l *LineServiceResponse) GetDomainList() []string {
	if l.Domains == "" {
		return []string{}
	}
	
	domainList := strings.Split(l.Domains, ",")
	var cleanDomains []string
	for _, domain := range domainList {
		domain = strings.TrimSpace(domain)
		if domain != "" {
			cleanDomains = append(cleanDomains, domain)
		}
	}
	return cleanDomains
}

// GetAccessRuleText 获取访问规则文本
func (l *LineService) GetAccessRuleText() string {
	switch l.AccessRule {
	case "order":
		return "顺序"
	case "random":
		return "随机"
	default:
		return "顺序"
	}
}

// GetRedirectTypeText 获取跳转类型文本
func (l *LineService) GetRedirectTypeText() string {
	switch l.RedirectType {
	case "link":
		return "链接跳转"
	case "id":
		return "Line ID"
	default:
		return "Line ID"
	}
}

// LineStats 统计数据模型 - 用于持久化存储
type LineStats struct {
	ID          uint      `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	
	// 关联信息
	ServiceID   uint   `json:"serviceId" gorm:"not null;index:idx_line_service_date;comment:服务ID"`
	ShortCode   string `json:"shortCode" gorm:"size:6;not null;index:idx_line_shortcode_date;comment:短链接码"`
	TargetURL   string `json:"targetUrl" gorm:"type:text;comment:目标URL"`
	
	// 统计信息
	Date        string `json:"date" gorm:"size:10;not null;index:idx_line_service_date;index:idx_line_shortcode_date;index:idx_line_date;comment:统计日期(YYYY-MM-DD)"`
	UV          int64  `json:"uv" gorm:"default:0;comment:独立访客数"`
	PV          int64  `json:"pv" gorm:"default:0;comment:页面访问数"`
	IP          string `json:"ip" gorm:"size:45;comment:访问IP地址"`
}

// TableName 指定表名
func (LineStats) TableName() string {
	return "line_stats"
}


