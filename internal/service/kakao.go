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

type KakaoService struct {
	db *gorm.DB
}

func NewKakaoService(db *gorm.DB) *KakaoService {
	return &KakaoService{
		db: db,
	}
}

// GetDB 获取数据库实例
func (s *KakaoService) GetDB() *gorm.DB {
	return s.db
}

// generateShortCode 生成6位随机短码（大小写字母+数字）
func (s *KakaoService) generateShortCode() (string, error) {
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
		if err := s.db.Model(&model.KakaoService{}).Where("short_code = ?", shortCode).Count(&count).Error; err != nil {
			return "", fmt.Errorf("检查短码唯一性失败: %v", err)
		}
		
		if count == 0 {
			return shortCode, nil
		}
	}
	
	return "", errors.New("生成唯一短码失败，请重试")
}

// validateDomains 验证域名格式，允许kakao.com主域名和任何子域名
func (s *KakaoService) validateDomains(domains string) error {
	if domains == "" {
		return errors.New("域名不能为空")
	}
	
	// 分割域名
	domainList := strings.Split(domains, ",")
	if len(domainList) > 5000 {
		return errors.New("域名数量不能超过5000个")
	}
	
	// 验证每个域名 - 允许 kakao.com 主域名和任何子域名
	kakaoDomainRegex := regexp.MustCompile(`^https?://([a-zA-Z0-9.-]*\.)?kakao\.com(/.*)?$`)
	for _, domain := range domainList {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}
		
		if !kakaoDomainRegex.MatchString(domain) {
			return fmt.Errorf("域名格式不正确，只允许kakao.com及其子域名: %s", domain)
		}
	}
	
	return nil
}

// CreateKakaoService 创建Kakao服务
func (s *KakaoService) CreateKakaoService(req *model.KakaoServiceCreateRequest) (*model.KakaoServiceResponse, error) {
	// 验证域名格式
	if err := s.validateDomains(req.Domains); err != nil {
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
	kakaoService := &model.KakaoService{
		Name:        req.Name,
		Description: req.Description,
		ShortCode:   shortCode,
		Domains:     req.Domains,
		AccessRule:  req.AccessRule,
		LockIP:      req.LockIP,
		Status:      req.Status,
		Sort:        req.Sort,
	}
	
	if err := s.db.Create(kakaoService).Error; err != nil {
		return nil, fmt.Errorf("创建Kakao服务失败: %v", err)
	}
	
	return s.toResponse(kakaoService), nil
}

// GetKakaoServiceByID 根据ID获取Kakao服务
func (s *KakaoService) GetKakaoServiceByID(id uint) (*model.KakaoServiceResponse, error) {
	var kakaoService model.KakaoService
	if err := s.db.First(&kakaoService, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Kakao服务不存在")
		}
		return nil, fmt.Errorf("获取Kakao服务失败: %v", err)
	}
	
	return s.toResponse(&kakaoService), nil
}

// UpdateKakaoService 更新Kakao服务
func (s *KakaoService) UpdateKakaoService(id uint, req *model.KakaoServiceUpdateRequest) (*model.KakaoServiceResponse, error) {
	// 验证域名格式
	if req.Domains != "" {
		if err := s.validateDomains(req.Domains); err != nil {
			return nil, err
		}
	}
	
	// 验证访问规则
	if req.AccessRule != "" && req.AccessRule != "order" && req.AccessRule != "random" {
		req.AccessRule = "order"
	}
	
	var kakaoService model.KakaoService
	if err := s.db.First(&kakaoService, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Kakao服务不存在")
		}
		return nil, fmt.Errorf("获取Kakao服务失败: %v", err)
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
	kakaoService.LockIP = req.LockIP
	kakaoService.Status = req.Status
	kakaoService.Sort = req.Sort
	kakaoService.Remark = req.Remark
	// 注意：不更新 ShortCode，保持原有值
	
	if err := s.db.Save(&kakaoService).Error; err != nil {
		return nil, fmt.Errorf("更新Kakao服务失败: %v", err)
	}
	
	return s.toResponse(&kakaoService), nil
}

// UpdateKakaoLinkMeta 更新链接的meta信息(状态或备注)
func (s *KakaoService) UpdateKakaoLinkMeta(serviceID uint, linkStatuses, linkRemarks string) error {
	return s.db.Model(&model.KakaoService{}).Where("id = ?", serviceID).Updates(map[string]interface{}{
		"link_statuses": linkStatuses,
		"link_remarks":  linkRemarks,
	}).Error
}

// DeleteKakaoService 删除Kakao服务
func (s *KakaoService) DeleteKakaoService(id uint) error {
	if err := s.db.Delete(&model.KakaoService{}, id).Error; err != nil {
		return fmt.Errorf("删除Kakao服务失败: %v", err)
	}
	return nil
}

// ValidateSingleURL 验证单个URL格式
func (s *KakaoService) ValidateSingleURL(url string) error {
	url = strings.TrimSpace(url)
	if url == "" {
		return fmt.Errorf("链接不能为空")
	}

	// 验证KakaoTalk链接格式
	kakaoRegex := regexp.MustCompile(`^https?://open\.kakao\.com/o/[a-zA-Z0-9]+$`)
	if !kakaoRegex.MatchString(url) {
		return fmt.Errorf("链接格式不正确，只允许 open.kakao.com 格式: %s", url)
	}

	return nil
}

// UpdateServiceURL 更新服务中的单个URL
func (s *KakaoService) UpdateServiceURL(serviceID uint, oldURL, newURL string) error {
	// 获取服务
	service, err := s.GetKakaoServiceByID(serviceID)
	if err != nil {
		return err
	}

	// 解析域名列表
	urlList := strings.Split(service.Domains, ",")
	var updatedURLs []string
	
	// 替换指定的URL
	found := false
	for _, url := range urlList {
		url = strings.TrimSpace(url)
		if url == oldURL {
			updatedURLs = append(updatedURLs, newURL)
			found = true
		} else {
			updatedURLs = append(updatedURLs, url)
		}
	}
	
	if !found {
		return fmt.Errorf("未找到要更新的链接: %s", oldURL)
	}

	// 更新数据库
	newURLs := strings.Join(updatedURLs, ",")
	err = s.db.Model(&model.KakaoService{}).Where("id = ?", serviceID).Update("domains", newURLs).Error
	if err != nil {
		return err
	}

	return nil
}

// UpdateServiceURLWithMeta 更新服务中的单个URL并同步更新linkStatuses和linkRemarks
func (s *KakaoService) UpdateServiceURLWithMeta(serviceID uint, oldURL, newURL string) (*model.KakaoServiceResponse, error) {
	// 获取服务
	service, err := s.GetKakaoServiceByID(serviceID)
	if err != nil {
		return nil, err
	}

	// 解析域名列表
	urlList := strings.Split(service.Domains, ",")
	var updatedURLs []string
	
	// 替换指定的URL
	found := false
	for _, url := range urlList {
		url = strings.TrimSpace(url)
		if url == oldURL {
			updatedURLs = append(updatedURLs, newURL)
			found = true
		} else {
			updatedURLs = append(updatedURLs, url)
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
	}
	
	if remark, exists := linkRemarks[oldURL]; exists {
		linkRemarks[newURL] = remark
		delete(linkRemarks, oldURL)
	}
	
	// 序列化回JSON
	statusesJSON, _ := json.Marshal(linkStatuses)
	remarksJSON, _ := json.Marshal(linkRemarks)

	// 更新数据库
	newURLs := strings.Join(updatedURLs, ",")
	err = s.db.Model(&model.KakaoService{}).Where("id = ?", serviceID).Updates(map[string]interface{}{
		"domains":       newURLs,
		"link_statuses": string(statusesJSON),
		"link_remarks":  string(remarksJSON),
	}).Error
	if err != nil {
		return nil, err
	}

	// 返回更新后的服务
	return s.GetKakaoServiceByID(serviceID)
}

// GetKakaoServices 获取所有Kakao服务
func (s *KakaoService) GetKakaoServices() ([]model.KakaoServiceResponse, error) {
	var kakaoServices []model.KakaoService
	if err := s.db.Order("sort ASC, created_at DESC").Find(&kakaoServices).Error; err != nil {
		return nil, fmt.Errorf("获取Kakao服务列表失败: %v", err)
	}
	
	var responses []model.KakaoServiceResponse
	for _, service := range kakaoServices {
		responses = append(responses, *s.toResponse(&service))
	}
	
	return responses, nil
}

// GetKakaoServiceByShortCode 根据短码获取Kakao服务
func (s *KakaoService) GetKakaoServiceByShortCode(shortCode string) (*model.KakaoService, error) {
	var kakaoService model.KakaoService
	if err := s.db.Where("short_code = ? AND status = ?", shortCode, true).First(&kakaoService).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("服务不存在或已禁用")
		}
		return nil, fmt.Errorf("获取Kakao服务失败: %v", err)
	}
	
	return &kakaoService, nil
}

// toResponse 转换为响应格式
func (s *KakaoService) toResponse(kakaoService *model.KakaoService) *model.KakaoServiceResponse {
	return &model.KakaoServiceResponse{
		ID:          kakaoService.ID,
		Name:        kakaoService.Name,
		Description: kakaoService.Description,
		ShortCode:   kakaoService.ShortCode,
		Domains:     kakaoService.Domains,
		AccessRule:  kakaoService.AccessRule,
		LockIP:      kakaoService.LockIP,
		Status:      kakaoService.Status,
		Sort:        kakaoService.Sort,
		CreatedAt:   kakaoService.CreatedAt,
		UpdatedAt:   kakaoService.UpdatedAt,
	}
}
