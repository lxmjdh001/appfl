package service

import (
	"errors"
	"fmt"
	"go7/internal/model"
	"gorm.io/gorm"
)

type MenuService struct {
	db *gorm.DB
}

func NewMenuService(db *gorm.DB) *MenuService {
	return &MenuService{
		db: db,
	}
}

// CreateMenu 创建菜单
func (s *MenuService) CreateMenu(req *model.MenuCreateRequest) (*model.MenuResponse, error) {
	menu := &model.Menu{
		Name:        req.Name,
		Path:        req.Path,
		Component:   req.Component,
		Icon:        req.Icon,
		Description: req.Description,
		ParentID:    req.ParentID,
		Sort:        req.Sort,
		Status:      req.Status,
		Access:      req.Access,
	}

	// 检查路径是否已存在
	var existingMenu model.Menu
	if err := s.db.Where("path = ?", req.Path).First(&existingMenu).Error; err == nil {
		return nil, errors.New("菜单路径已存在")
	}

	// 检查父菜单是否存在
	if req.ParentID != nil {
		var parentMenu model.Menu
		if err := s.db.First(&parentMenu, *req.ParentID).Error; err != nil {
			return nil, errors.New("父菜单不存在")
		}
	}

	if err := s.db.Create(menu).Error; err != nil {
		return nil, fmt.Errorf("创建菜单失败: %v", err)
	}

	return s.convertToResponse(menu), nil
}

// GetMenus 获取菜单列表
func (s *MenuService) GetMenus() ([]model.MenuResponse, error) {
	var menus []model.Menu
	if err := s.db.Preload("Children").Where("parent_id IS NULL").Order("sort ASC").Find(&menus).Error; err != nil {
		return nil, fmt.Errorf("获取菜单列表失败: %v", err)
	}

	var responses []model.MenuResponse
	for _, menu := range menus {
		responses = append(responses, *s.convertToResponse(&menu))
	}

	return responses, nil
}

// GetMenuByID 根据ID获取菜单
func (s *MenuService) GetMenuByID(id uint) (*model.MenuResponse, error) {
	var menu model.Menu
	if err := s.db.Preload("Children").First(&menu, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("菜单不存在")
		}
		return nil, fmt.Errorf("获取菜单失败: %v", err)
	}

	return s.convertToResponse(&menu), nil
}

// UpdateMenu 更新菜单
func (s *MenuService) UpdateMenu(id uint, req *model.MenuUpdateRequest) (*model.MenuResponse, error) {
	var menu model.Menu
	if err := s.db.First(&menu, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("菜单不存在")
		}
		return nil, fmt.Errorf("获取菜单失败: %v", err)
	}

	// 检查路径是否已被其他菜单使用
	var existingMenu model.Menu
	if err := s.db.Where("path = ? AND id != ?", req.Path, id).First(&existingMenu).Error; err == nil {
		return nil, errors.New("菜单路径已被其他菜单使用")
	}

	// 检查父菜单是否存在且不能是自己
	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, errors.New("不能将自己设为父菜单")
		}
		var parentMenu model.Menu
		if err := s.db.First(&parentMenu, *req.ParentID).Error; err != nil {
			return nil, errors.New("父菜单不存在")
		}
	}

	// 更新菜单
	menu.Name = req.Name
	menu.Path = req.Path
	menu.Component = req.Component
	menu.Icon = req.Icon
	menu.Description = req.Description
	menu.ParentID = req.ParentID
	menu.Sort = req.Sort
	menu.Status = req.Status
	menu.Access = req.Access

	if err := s.db.Save(&menu).Error; err != nil {
		return nil, fmt.Errorf("更新菜单失败: %v", err)
	}

	return s.convertToResponse(&menu), nil
}

// DeleteMenu 删除菜单
func (s *MenuService) DeleteMenu(id uint) error {
	var menu model.Menu
	if err := s.db.First(&menu, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("菜单不存在")
		}
		return fmt.Errorf("获取菜单失败: %v", err)
	}

	// 检查是否有子菜单
	var count int64
	if err := s.db.Model(&model.Menu{}).Where("parent_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("检查子菜单失败: %v", err)
	}
	if count > 0 {
		return errors.New("存在子菜单，无法删除")
	}

	if err := s.db.Delete(&menu).Error; err != nil {
		return fmt.Errorf("删除菜单失败: %v", err)
	}

	return nil
}

// convertToResponse 转换为响应格式
func (s *MenuService) convertToResponse(menu *model.Menu) *model.MenuResponse {
	response := &model.MenuResponse{
		ID:          menu.ID,
		Name:        menu.Name,
		Path:        menu.Path,
		Component:   menu.Component,
		Icon:        menu.Icon,
		Description: menu.Description,
		ParentID:    menu.ParentID,
		Sort:        menu.Sort,
		Status:      menu.Status,
		Access:      menu.Access,
		CreatedAt:   menu.CreatedAt,
		UpdatedAt:   menu.UpdatedAt,
	}

	// 转换子菜单
	if len(menu.Children) > 0 {
		for _, child := range menu.Children {
			response.Children = append(response.Children, *s.convertToResponse(&child))
		}
	}

	return response
}
