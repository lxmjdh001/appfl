package service

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"go7/internal/model"
	"gorm.io/gorm"
)

type LineService struct {
	db *gorm.DB
}

func NewLineService(db *gorm.DB) *LineService {
	return &LineService{
		db: db,
	}
}

// GetDB 获取数据库实例
func (s *LineService) GetDB() *gorm.DB {
	return s.db
}

// generateShortCode 生成6位随机短码（大小写字母+数字）
func (s *LineService) generateShortCode() (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const length = 6
	
	// 最多尝试10次生成唯一短码
	for i := 0; i < 10; i++ {
		code := make([]byte, length)
		for j := 0; j < length; j++ {
			num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
			if err != nil {
				return "", fmt.Errorf("生成随机数失败: %v", err)
			}
			code[j] = charset[num.Int64()]
		}
		
		shortCode := string(code)
		
		// 检查短码是否已存在
		var count int64
		if err := s.db.Model(&model.LineService{}).Where("short_code = ?", shortCode).Count(&count).Error; err != nil {
			return "", fmt.Errorf("检查短码唯一性失败: %v", err)
		}
		
		if count == 0 {
			return shortCode, nil
		}
	}
	
	return "", errors.New("生成唯一短码失败，请重试")
}

// validateDomains 验证域名格式，根据跳转类型使用不同验证规则
func (s *LineService) validateDomains(domains string, redirectType string) error {
	if domains == "" {
		return errors.New("配置不能为空")
	}
	
	// 分割配置
	domainList := strings.Split(domains, ",")
	if len(domainList) > 5000 {
		return errors.New("配置数量不能超过5000个")
	}
	
	if redirectType == "id" {
		// Line ID 模式：验证 Line ID 格式
		lineIDRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
		for _, lineID := range domainList {
			lineID = strings.TrimSpace(lineID)
			if lineID == "" {
				continue
			}
			
			// Line ID 长度限制：4-20位
			if len(lineID) < 4 || len(lineID) > 20 {
				return fmt.Errorf("Line ID长度必须在4-20位之间: %s", lineID)
			}
			
			if !lineIDRegex.MatchString(lineID) {
				return fmt.Errorf("Line ID格式不正确，只能包含字母、数字、下划线和连字符: %s", lineID)
			}
		}
	} else {
		// Link 模式：验证 Line URL 格式
		// 支持：line.me, line.cc, line.io, line.com 等 line.* 域名
		// 支持：*.line.* 子域名格式
		lineUrlRegex := regexp.MustCompile(`^https?://([a-zA-Z0-9.-]*\.)?line\.(me|cc|io|com|net|org|co\.jp|co\.kr|co\.th|co\.id|co\.vn|co\.ph|co\.sg|co\.my|co\.tw|co\.hk)(/.*)?$`)
		for _, domain := range domainList {
			domain = strings.TrimSpace(domain)
			if domain == "" {
				continue
			}
			
			if !lineUrlRegex.MatchString(domain) {
				return fmt.Errorf("链接格式不正确，只允许 line官方域名格式: %s", domain)
			}
		}
	}
	
	return nil
}

// CreateLineService 创建Line服务
func (s *LineService) CreateLineService(req *model.LineServiceCreateRequest) (*model.LineServiceResponse, error) {
	// 验证跳转类型
	if req.RedirectType != "link" && req.RedirectType != "id" {
		req.RedirectType = "id"
	}
	
	// 根据跳转类型验证配置格式
	if err := s.validateDomains(req.Domains, req.RedirectType); err != nil {
		return nil, err
	}
	
	// 验证访问规则
	if req.AccessRule != "order" && req.AccessRule != "random" {
		req.AccessRule = "order"
	}
	
	// 生成唯一短码
	shortCode, err := s.generateShortCode()
	if err != nil {
		return nil, err
	}
	
	// 创建服务
	kakaoService := &model.LineService{
		Name:         req.Name,
		Description:  req.Description,
		ShortCode:    shortCode,
		RedirectType: req.RedirectType,
		Domains:      req.Domains,
		AccessRule:   req.AccessRule,
		LockIP:       req.LockIP,
		Status:       req.Status,
		Sort:         req.Sort,
		Remark:       req.Remark,
	}
	
	if err := s.db.Create(kakaoService).Error; err != nil {
		return nil, fmt.Errorf("创建Line服务失败: %v", err)
	}
	
	return s.toResponse(kakaoService), nil
}

// GetLineServiceByID 根据ID获取Line服务
func (s *LineService) GetLineServiceByID(id uint) (*model.LineServiceResponse, error) {
	var lineService model.LineService
	if err := s.db.First(&lineService, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Line服务不存在")
		}
		return nil, fmt.Errorf("获取Line服务失败: %v", err)
	}
	
	return s.toResponse(&lineService), nil
}

// UpdateLineService 更新Line服务
func (s *LineService) UpdateLineService(id uint, req *model.LineServiceUpdateRequest) (*model.LineServiceResponse, error) {
	// 验证跳转类型
	if req.RedirectType != "" && req.RedirectType != "link" && req.RedirectType != "id" {
		req.RedirectType = "id"
	}
	
	// 验证域名格式
	if req.Domains != "" {
		// 如果没有提供跳转类型，从数据库获取当前类型
		redirectType := req.RedirectType
		if redirectType == "" {
			var currentService model.LineService
			if err := s.db.First(&currentService, id).Error; err == nil {
				redirectType = currentService.RedirectType
			} else {
				redirectType = "id" // 默认值
			}
		}
		
		if err := s.validateDomains(req.Domains, redirectType); err != nil {
			return nil, err
		}
	}
	
	// 验证访问规则
	if req.AccessRule != "" && req.AccessRule != "order" && req.AccessRule != "random" {
		req.AccessRule = "order"
	}
	
	var kakaoService model.LineService
	if err := s.db.First(&kakaoService, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Line服务不存在")
		}
		return nil, fmt.Errorf("获取Line服务失败: %v", err)
	}
	
	// 更新字段（编辑时保持原有shortCode不变）
	if req.Name != "" {
		kakaoService.Name = req.Name
	}
	if req.Description != "" {
		kakaoService.Description = req.Description
	}
	if req.Domains != "" {
		kakaoService.Domains = req.Domains
	}
	if req.AccessRule != "" {
		kakaoService.AccessRule = req.AccessRule
	}
	if req.RedirectType != "" {
		kakaoService.RedirectType = req.RedirectType
	}
	kakaoService.LockIP = req.LockIP
	kakaoService.Status = req.Status
	kakaoService.Sort = req.Sort
	kakaoService.Remark = req.Remark
	// 注意：不更新 ShortCode，保持原有值
	
	if err := s.db.Save(&kakaoService).Error; err != nil {
		return nil, fmt.Errorf("更新Line服务失败: %v", err)
	}
	
	return s.toResponse(&kakaoService), nil
}

// UpdateLineLinkMeta 更新链接的meta信息(状态或备注)
func (s *LineService) UpdateLineLinkMeta(serviceID uint, linkStatuses, linkRemarks string) error {
	return s.db.Model(&model.LineService{}).Where("id = ?", serviceID).Updates(map[string]interface{}{
		"link_statuses": linkStatuses,
		"link_remarks":  linkRemarks,
	}).Error
}

// DeleteLineService 删除Line服务
func (s *LineService) DeleteLineService(id uint) error {
	if err := s.db.Delete(&model.LineService{}, id).Error; err != nil {
		return fmt.Errorf("删除Line服务失败: %v", err)
	}
	return nil
}

// ValidateSingleDomain 验证单个域名或ID格式
func (s *LineService) ValidateSingleDomain(domain string, redirectType string) error {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return fmt.Errorf("链接或ID不能为空")
	}

	if redirectType == "id" {
		// 验证Line ID格式：字母数字下划线组合
		lineIDRegex := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
		if !lineIDRegex.MatchString(domain) {
			return fmt.Errorf("Line ID格式不正确: %s", domain)
		}
	} else {
		// 验证Line链接格式
		lineRegex := regexp.MustCompile(`^https?://line\.me/.*$`)
		if !lineRegex.MatchString(domain) {
			return fmt.Errorf("链接格式不正确，只允许 line.me 格式: %s", domain)
		}
	}

	return nil
}

// UpdateServiceDomainWithMeta 更新服务中的单个域名并同步更新linkStatuses和linkRemarks
func (s *LineService) UpdateServiceDomainWithMeta(serviceID uint, oldURL, newURL string) (*model.LineServiceResponse, error) {
	// 获取服务
	service, err := s.GetLineServiceByID(serviceID)
	if err != nil {
		return nil, err
	}

	// 解析域名列表
	domainList := strings.Split(service.Domains, ",")
	var updatedDomains []string
	
	// 替换指定的域名
	found := false
	for _, domain := range domainList {
		domain = strings.TrimSpace(domain)
		if domain == oldURL {
			updatedDomains = append(updatedDomains, newURL)
			found = true
		} else {
			updatedDomains = append(updatedDomains, domain)
		}
	}
	
	if !found {
		return nil, fmt.Errorf("未找到要更新的链接: %s", oldURL)
	}

	// 更新linkStatuses和linkRemarks中的key
	var linkStatuses map[string]bool
	var linkRemarks map[string]string
	
	if service.LinkStatuses != "" {
		json.Unmarshal([]byte(service.LinkStatuses), &linkStatuses)
	} else {
		linkStatuses = make(map[string]bool)
	}
	
	if service.LinkRemarks != "" {
		json.Unmarshal([]byte(service.LinkRemarks), &linkRemarks)
	} else {
		linkRemarks = make(map[string]string)
	}
	
	// 如果oldURL有status或remark，转移到newURL
	if status, exists := linkStatuses[oldURL]; exists {
		linkStatuses[newURL] = status
		delete(linkStatuses, oldURL)
	} else {
		// 如果oldURL没有状态记录，给newURL设置默认启用状态
		linkStatuses[newURL] = true
	}
	
	if remark, exists := linkRemarks[oldURL]; exists {
		linkRemarks[newURL] = remark
		delete(linkRemarks, oldURL)
	}
	
	// 序列化回JSON
	statusesJSON, _ := json.Marshal(linkStatuses)
	remarksJSON, _ := json.Marshal(linkRemarks)

	// 更新数据库
	newDomains := strings.Join(updatedDomains, ",")
	err = s.db.Model(&model.LineService{}).Where("id = ?", serviceID).Updates(map[string]interface{}{
		"domains":       newDomains,
		"link_statuses": string(statusesJSON),
		"link_remarks":  string(remarksJSON),
	}).Error
	if err != nil {
		return nil, err
	}

	// 返回更新后的服务
	return s.GetLineServiceByID(serviceID)
}

// GetLineServices 获取所有Line服务
func (s *LineService) GetLineServices() ([]model.LineServiceResponse, error) {
	var lineServices []model.LineService
	if err := s.db.Order("sort ASC, created_at DESC").Find(&lineServices).Error; err != nil {
		return nil, fmt.Errorf("获取Line服务列表失败: %v", err)
	}
	
	var responses []model.LineServiceResponse
	for _, service := range lineServices {
		responses = append(responses, *s.toResponse(&service))
	}
	
	return responses, nil
}

// GetLineServiceByShortCode 根据短码获取Line服务
func (s *LineService) GetLineServiceByShortCode(shortCode string) (*model.LineService, error) {
	var lineService model.LineService
	if err := s.db.Where("short_code = ? AND status = ?", shortCode, true).First(&lineService).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("服务不存在或已禁用")
		}
		return nil, fmt.Errorf("获取Line服务失败: %v", err)
	}
	
	return &lineService, nil
}

// toResponse 转换为响应格式
func (s *LineService) toResponse(lineService *model.LineService) *model.LineServiceResponse {
	return &model.LineServiceResponse{
		ID:           lineService.ID,
		Name:         lineService.Name,
		Description:  lineService.Description,
		ShortCode:    lineService.ShortCode,
		Remark:       lineService.Remark,
		RedirectType: lineService.RedirectType,
		Domains:      lineService.Domains,
		LinkStatuses: lineService.LinkStatuses,
		LinkRemarks:  lineService.LinkRemarks,
		AccessRule:   lineService.AccessRule,
		LockIP:       lineService.LockIP,
		Status:       lineService.Status,
		Sort:         lineService.Sort,
		CreatedAt:    lineService.CreatedAt,
		UpdatedAt:    lineService.UpdatedAt,
	}
}
