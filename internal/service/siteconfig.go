package service

import (
	"errors"
	"fmt"
	"go7/internal/model"

	"gorm.io/gorm"
)

type SiteConfigService struct {
	db *gorm.DB
}

func NewSiteConfigService(db *gorm.DB) *SiteConfigService {
	return &SiteConfigService{
		db: db,
	}
}

// GetConfig 获取网站配置（始终返回第一条记录）
func (s *SiteConfigService) GetConfig() (*model.SiteConfig, error) {
	var config model.SiteConfig
	// 查找第一条记录，如果不存在则创建默认配置
	if err := s.db.First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 创建默认配置
			defaultConfig := model.SiteConfig{
				SiteTitle:   "Ant Design Pro",
				SeoTitle:    "出海7 - 专业的海外营销工具平台CHUHAI7",
				SeoDesc:     "出海7 CHUHAI7是专业的海外营销工具平台，提供TikTok广告事件API、智能斗篷AB页、WhatsApp,Line等社交App客服分流、广告投放落地页制作等一站式海外营销解决方案.",
				SeoKeywords: "出海营销,海外营销工具,TikTok广告像素回调,WhatsApp营销,Line营销,kakao营销,落地页制作,海外推广,营销自动化,CHUHAI7,出海7,出海去平台,出海去官网",
			}
			if err := s.db.Create(&defaultConfig).Error; err != nil {
				return nil, fmt.Errorf("创建默认配置失败: %w", err)
			}
			return &defaultConfig, nil
		}
		return nil, fmt.Errorf("查询配置失败: %w", err)
	}
	return &config, nil
}

// UpdateConfig 更新网站配置
func (s *SiteConfigService) UpdateConfig(req model.SiteConfigRequest) (*model.SiteConfig, error) {
	var config model.SiteConfig
	
	// 查找现有配置
	if err := s.db.First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 如果不存在，创建新配置
			config = model.SiteConfig{
				SiteTitle:   req.SiteTitle,
				SeoTitle:    req.SeoTitle,
				SeoDesc:     req.SeoDesc,
				SeoKeywords: req.SeoKeywords,
			}
			if err := s.db.Create(&config).Error; err != nil {
				return nil, fmt.Errorf("创建配置失败: %w", err)
			}
			return &config, nil
		}
		return nil, fmt.Errorf("查询配置失败: %w", err)
	}

	// 更新配置
	config.SiteTitle = req.SiteTitle
	config.SeoTitle = req.SeoTitle
	config.SeoDesc = req.SeoDesc
	config.SeoKeywords = req.SeoKeywords

	if err := s.db.Save(&config).Error; err != nil {
		return nil, fmt.Errorf("更新配置失败: %w", err)
	}

	return &config, nil
}

