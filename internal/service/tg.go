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

type TGService struct {
	db *gorm.DB
}

func NewTGService(db *gorm.DB) *TGService {
	return &TGService{
		db: db,
	}
}

// GetDB 获取数据库实例
func (s *TGService) GetDB() *gorm.DB {
	return s.db
}

// generateShortCode 生成6位随机短码（大小写字母+数字）
func (s *TGService) generateShortCode() (string, error) {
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
		if err := s.db.Model(&model.TGService{}).Where("short_code = ?", shortCode).Count(&count).Error; err != nil {
			return "", fmt.Errorf("检查短码唯一性失败: %v", err)
		}
		
		if count == 0 {
			return shortCode, nil
		}
	}
	
	return "", errors.New("生成唯一短码失败，请重试")
}

// validateDomains 验证域名格式，根据跳转类型使用不同验证规则
func (s *TGService) validateDomains(domains string, redirectType string) error {
	if domains == "" {
		return errors.New("配置不能为空")
	}
	
	// 分割配置
	domainList := strings.Split(domains, ",")
	if len(domainList) > 5000 {
		return errors.New("配置数量不能超过5000个")
	}
	
	if redirectType == "username" {
		// Telegram ID 模式：验证用户名格式
		usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_]{5,32}$`)
		for _, username := range domainList {
			username = strings.TrimSpace(username)
			if username == "" {
				continue
			}
			
			if !usernameRegex.MatchString(username) {
				return fmt.Errorf("Telegram ID格式不正确(5-32位字母/数字/下划线): %s", username)
			}
		}
	} else {
		// Link 模式：验证 Telegram URL 格式
		// 支持：t.me, telegram.me, telegram.dog 等域名
		tgUrlRegex := regexp.MustCompile(`^https?://(t\.me|telegram\.me|telegram\.dog)(/.*)?$`)
		for _, domain := range domainList {
			domain = strings.TrimSpace(domain)
			if domain == "" {
				continue
			}
			
			if !tgUrlRegex.MatchString(domain) {
				return fmt.Errorf("Link格式不正确，只允许 Telegram官方域名格式: %s", domain)
			}
		}
	}
	
	return nil
}

// CreateTGService 创建TG服务
func (s *TGService) CreateTGService(req *model.TGServiceCreateRequest) (*model.TGServiceResponse, error) {
	// 验证跳转类型
	if req.RedirectType != "link" && req.RedirectType != "username" {
		req.RedirectType = "link"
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
	tgService := &model.TGService{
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
	
	if err := s.db.Create(tgService).Error; err != nil {
		return nil, fmt.Errorf("创建TG服务失败: %v", err)
	}
	
	return s.toResponse(tgService), nil
}

// GetTGServiceByID 根据ID获取TG服务
func (s *TGService) GetTGServiceByID(id uint) (*model.TGServiceResponse, error) {
	var tgService model.TGService
	if err := s.db.First(&tgService, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("TG服务不存在")
		}
		return nil, fmt.Errorf("获取TG服务失败: %v", err)
	}
	
	return s.toResponse(&tgService), nil
}

// UpdateTGService 更新TG服务
func (s *TGService) UpdateTGService(id uint, req *model.TGServiceUpdateRequest) (*model.TGServiceResponse, error) {
	// 验证跳转类型
	if req.RedirectType != "" && req.RedirectType != "link" && req.RedirectType != "username" {
		req.RedirectType = "link"
	}
	
	// 验证域名格式
	if req.Domains != "" {
		// 如果没有提供跳转类型，从数据库获取当前类型
		redirectType := req.RedirectType
		if redirectType == "" {
			var currentService model.TGService
			if err := s.db.First(&currentService, id).Error; err == nil {
				redirectType = currentService.RedirectType
			} else {
				redirectType = "link" // 默认值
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
	
	var tgService model.TGService
	if err := s.db.First(&tgService, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("TG服务不存在")
		}
		return nil, fmt.Errorf("获取TG服务失败: %v", err)
	}
	
	// 更新字段（编辑时保持原有shortCode不变）
	if req.Name != "" {
		tgService.Name = req.Name
	}
	if req.Description != "" {
		tgService.Description = req.Description
	}
	if req.Domains != "" {
		tgService.Domains = req.Domains
	}
	if req.AccessRule != "" {
		tgService.AccessRule = req.AccessRule
	}
	if req.RedirectType != "" {
		tgService.RedirectType = req.RedirectType
	}
	tgService.LockIP = req.LockIP
	tgService.Status = req.Status
	tgService.Sort = req.Sort
	tgService.Remark = req.Remark
	// 注意：不更新 ShortCode，保持原有值
	
	if err := s.db.Save(&tgService).Error; err != nil {
		return nil, fmt.Errorf("更新TG服务失败: %v", err)
	}
	
	return s.toResponse(&tgService), nil
}

// UpdateTGLinkMeta 更新链接的meta信息(状态或备注)
func (s *TGService) UpdateTGLinkMeta(serviceID uint, linkStatuses, linkRemarks string) error {
	return s.db.Model(&model.TGService{}).Where("id = ?", serviceID).Updates(map[string]interface{}{
		"link_statuses": linkStatuses,
		"link_remarks":  linkRemarks,
	}).Error
}

// ValidateSingleDomain 验证单个域名格式
func (s *TGService) ValidateSingleDomain(domain string, redirectType string) error {
	if domain == "" {
		return fmt.Errorf("域名不能为空")
	}
	
	if redirectType == "username" {
		// TG用户名格式：只允许字母、数字、下划线
		matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, domain)
		if !matched {
			return fmt.Errorf("TG用户名格式不正确，只允许字母、数字、下划线")
		}
	} else {
		// TG链接格式：必须以https://t.me/开头
		matched, _ := regexp.MatchString(`^https://t\.me/.*$`, domain)
		if !matched {
			return fmt.Errorf("TG链接格式不正确，必须以https://t.me/开头")
		}
	}
	
	return nil
}

// UpdateServiceDomainWithMeta 更新服务中的单个域名并同步更新linkStatuses和linkRemarks
func (s *TGService) UpdateServiceDomainWithMeta(serviceID uint, oldURL, newURL string) (*model.TGServiceResponse, error) {
	// 获取服务
	service, err := s.GetTGServiceByID(serviceID)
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
	err = s.db.Model(&model.TGService{}).Where("id = ?", serviceID).Updates(map[string]interface{}{
		"domains":       newDomains,
		"link_statuses": string(statusesJSON),
		"link_remarks":  string(remarksJSON),
	}).Error
	if err != nil {
		return nil, err
	}

	// 返回更新后的服务
	return s.GetTGServiceByID(serviceID)
}

// DeleteTGService 删除TG服务
func (s *TGService) DeleteTGService(id uint) error {
	if err := s.db.Delete(&model.TGService{}, id).Error; err != nil {
		return fmt.Errorf("删除TG服务失败: %v", err)
	}
	return nil
}

// GetTGServices 获取所有TG服务
func (s *TGService) GetTGServices() ([]model.TGServiceResponse, error) {
	var tgServices []model.TGService
	if err := s.db.Order("sort ASC, created_at DESC").Find(&tgServices).Error; err != nil {
		return nil, fmt.Errorf("获取TG服务列表失败: %v", err)
	}
	
	var responses []model.TGServiceResponse
	for _, service := range tgServices {
		responses = append(responses, *s.toResponse(&service))
	}
	
	return responses, nil
}

// GetTGServiceByShortCode 根据短码获取TG服务
func (s *TGService) GetTGServiceByShortCode(shortCode string) (*model.TGService, error) {
	var tgService model.TGService
	if err := s.db.Where("short_code = ? AND status = ?", shortCode, true).First(&tgService).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("服务不存在或已禁用")
		}
		return nil, fmt.Errorf("获取TG服务失败: %v", err)
	}
	
	return &tgService, nil
}

// toResponse 转换为响应格式
func (s *TGService) toResponse(tgService *model.TGService) *model.TGServiceResponse {
	return &model.TGServiceResponse{
		ID:           tgService.ID,
		Name:         tgService.Name,
		Description:  tgService.Description,
		ShortCode:    tgService.ShortCode,
		Remark:       tgService.Remark,
		RedirectType: tgService.RedirectType,
		Domains:      tgService.Domains,
		LinkStatuses: tgService.LinkStatuses,
		LinkRemarks:  tgService.LinkRemarks,
		AccessRule:   tgService.AccessRule,
		LockIP:       tgService.LockIP,
		Status:       tgService.Status,
		Sort:         tgService.Sort,
		CreatedAt:    tgService.CreatedAt,
		UpdatedAt:    tgService.UpdatedAt,
	}
}

