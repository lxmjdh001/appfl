package model

import (
	"time"
	"gorm.io/gorm"
)

// Menu 菜单模型
type Menu struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 基本信息
	Name        string `json:"name" gorm:"size:100;not null;comment:菜单名称"`
	Path        string `json:"path" gorm:"size:200;not null;comment:路由路径"`
	Component   string `json:"component" gorm:"size:200;comment:组件路径"`
	Icon        string `json:"icon" gorm:"size:50;comment:菜单图标"`
	Description string `json:"description" gorm:"size:500;comment:菜单描述"`

	// 层级关系
	ParentID *uint  `json:"parentId" gorm:"comment:父菜单ID"`
	Parent   *Menu  `json:"parent" gorm:"foreignKey:ParentID"`
	Children []Menu `json:"children" gorm:"foreignKey:ParentID"`

	// 排序和状态
	Sort   int  `json:"sort" gorm:"default:0;comment:排序"`
	Status bool `json:"status" gorm:"default:true;comment:状态"`

	// 权限相关
	Access string `json:"access" gorm:"size:100;comment:权限标识"`
}

// TableName 指定表名
func (Menu) TableName() string {
	return "menus"
}

// MenuCreateRequest 创建菜单请求
type MenuCreateRequest struct {
	Name        string `json:"name" binding:"required"`
	Path        string `json:"path" binding:"required"`
	Component   string `json:"component"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	ParentID    *uint  `json:"parentId"`
	Sort        int    `json:"sort"`
	Status      bool   `json:"status"`
	Access      string `json:"access"`
}

// MenuUpdateRequest 更新菜单请求
type MenuUpdateRequest struct {
	Name        string `json:"name" binding:"required"`
	Path        string `json:"path" binding:"required"`
	Component   string `json:"component"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	ParentID    *uint  `json:"parentId"`
	Sort        int    `json:"sort"`
	Status      bool   `json:"status"`
	Access      string `json:"access"`
}

// MenuResponse 菜单响应
type MenuResponse struct {
	ID          uint           `json:"id"`
	Name        string         `json:"name"`
	Path        string         `json:"path"`
	Component   string         `json:"component"`
	Icon        string         `json:"icon"`
	Description string         `json:"description"`
	ParentID    *uint          `json:"parentId"`
	Sort        int            `json:"sort"`
	Status      bool           `json:"status"`
	Access      string         `json:"access"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	Children    []MenuResponse `json:"children,omitempty"`
}
