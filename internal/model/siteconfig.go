package model

import (
	"time"

	"gorm.io/gorm"
)

// SiteConfig 网站配置模型
type SiteConfig struct {
	ID          uint           `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	SiteTitle   string `json:"siteTitle" gorm:"type:varchar(100);comment:网站标题"`
	SeoTitle    string `json:"seoTitle" gorm:"type:varchar(200);comment:SEO标题"`
	SeoDesc     string `json:"seoDesc" gorm:"type:text;comment:SEO描述"`
	SeoKeywords string `json:"seoKeywords" gorm:"type:text;comment:SEO关键词"`
}

// TableName 指定表名
func (SiteConfig) TableName() string {
	return "site_config"
}

// SiteConfigRequest 网站配置请求结构
type SiteConfigRequest struct {
	SiteTitle   string `json:"siteTitle" binding:"required"`
	SeoTitle    string `json:"seoTitle" binding:"required"`
	SeoDesc     string `json:"seoDesc" binding:"required"`
	SeoKeywords string `json:"seoKeywords" binding:"required"`
}

