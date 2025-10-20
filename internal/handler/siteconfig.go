package handler

import (
	"net/http"

	"go7/internal/model"
	"go7/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SiteConfigHandler struct {
	configService *service.SiteConfigService
}

func NewSiteConfigHandler(db *gorm.DB) *SiteConfigHandler {
	return &SiteConfigHandler{
		configService: service.NewSiteConfigService(db),
	}
}

// GetSiteConfig 获取网站配置
// @Summary 获取网站配置
// @Description 获取网站配置信息
// @Tags 网站配置
// @Produce json
// @Success 200 {object} Response{data=model.SiteConfig} "获取成功"
// @Failure 500 {object} Response "内部服务器错误"
// @Router /api/v1/site-config [get]
func (h *SiteConfigHandler) GetSiteConfig(c *gin.Context) {
	config, err := h.configService.GetConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    config,
	})
}

// UpdateSiteConfig 更新网站配置
// @Summary 更新网站配置
// @Description 更新网站配置信息
// @Tags 网站配置
// @Accept json
// @Produce json
// @Param config body model.SiteConfigRequest true "配置信息"
// @Success 200 {object} Response{data=model.SiteConfig} "更新成功"
// @Failure 400 {object} Response "请求参数错误"
// @Failure 500 {object} Response "内部服务器错误"
// @Router /api/v1/site-config [put]
func (h *SiteConfigHandler) UpdateSiteConfig(c *gin.Context) {
	var req model.SiteConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	config, err := h.configService.UpdateConfig(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    config,
	})
}

