package handler

import (
	"net/http"
	"strconv"

	"go7/internal/model"
	"go7/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MenuHandler struct {
	menuService *service.MenuService
}

func NewMenuHandler(db *gorm.DB) *MenuHandler {
	return &MenuHandler{
		menuService: service.NewMenuService(db),
	}
}

// CreateMenu 创建菜单
// @Summary 创建菜单
// @Description 创建新的菜单项
// @Tags 菜单管理
// @Accept json
// @Produce json
// @Param menu body model.MenuCreateRequest true "菜单信息"
// @Success 200 {object} model.MenuResponse "创建成功"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 500 {object} map[string]string "服务器错误"
// @Router /api/menus [post]
func (h *MenuHandler) CreateMenu(c *gin.Context) {
	var req model.MenuCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	menu, err := h.menuService.CreateMenu(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    menu,
	})
}

// GetMenus 获取菜单列表
// @Summary 获取菜单列表
// @Description 获取所有菜单的树形结构
// @Tags 菜单管理
// @Produce json
// @Success 200 {object} []model.MenuResponse "菜单列表"
// @Failure 500 {object} map[string]string "服务器错误"
// @Router /api/menus [get]
func (h *MenuHandler) GetMenus(c *gin.Context) {
	menus, err := h.menuService.GetMenus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    menus,
	})
}

// GetMenuByID 根据ID获取菜单
// @Summary 根据ID获取菜单
// @Description 根据菜单ID获取菜单详情
// @Tags 菜单管理
// @Produce json
// @Param id path int true "菜单ID"
// @Success 200 {object} model.MenuResponse "菜单详情"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 404 {object} map[string]string "菜单不存在"
// @Failure 500 {object} map[string]string "服务器错误"
// @Router /api/menus/{id} [get]
func (h *MenuHandler) GetMenuByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的菜单ID"})
		return
	}

	menu, err := h.menuService.GetMenuByID(uint(id))
	if err != nil {
		if err.Error() == "菜单不存在" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    menu,
	})
}

// UpdateMenu 更新菜单
// @Summary 更新菜单
// @Description 根据ID更新菜单信息
// @Tags 菜单管理
// @Accept json
// @Produce json
// @Param id path int true "菜单ID"
// @Param menu body model.MenuUpdateRequest true "菜单信息"
// @Success 200 {object} model.MenuResponse "更新成功"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 404 {object} map[string]string "菜单不存在"
// @Failure 500 {object} map[string]string "服务器错误"
// @Router /api/menus/{id} [put]
func (h *MenuHandler) UpdateMenu(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的菜单ID"})
		return
	}

	var req model.MenuUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	menu, err := h.menuService.UpdateMenu(uint(id), &req)
	if err != nil {
		if err.Error() == "菜单不存在" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    menu,
	})
}

// DeleteMenu 删除菜单
// @Summary 删除菜单
// @Description 根据ID删除菜单
// @Tags 菜单管理
// @Produce json
// @Param id path int true "菜单ID"
// @Success 200 {object} map[string]string "删除成功"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 404 {object} map[string]string "菜单不存在"
// @Failure 500 {object} map[string]string "服务器错误"
// @Router /api/menus/{id} [delete]
func (h *MenuHandler) DeleteMenu(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的菜单ID"})
		return
	}

	err = h.menuService.DeleteMenu(uint(id))
	if err != nil {
		if err.Error() == "菜单不存在" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}
