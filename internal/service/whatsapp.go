package service

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"go7/internal/model"
)

// WhatsAppService WhatsApp 服务层
type WhatsAppService struct {
	db          *gorm.DB
	redisClient *redis.Client
}

// NewWhatsAppService 创建新的 WhatsApp 服务
func NewWhatsAppService(db *gorm.DB, redisClient *redis.Client) *WhatsAppService {
	return &WhatsAppService{
		db:          db,
		redisClient: redisClient,
	}
}

// GetDB 获取数据库实例
func (s *WhatsAppService) GetDB() *gorm.DB {
	return s.db
}

// GetAllServices 获取所有 WhatsApp 服务
func (s *WhatsAppService) GetAllServices() ([]model.WhatsAppService, error) {
	var services []model.WhatsAppService
	err := s.db.Where("deleted_at IS NULL").Order("created_at DESC").Find(&services).Error
	if err != nil {
		return nil, err
	}

	// 获取每个服务的今日统计数据
	for i := range services {
		services[i].Stats = s.getTodayStats(services[i].ID, services[i].ShortCode)
	}

	return services, nil
}

// validateDomains 验证域名或手机号格式
func (s *WhatsAppService) validateDomains(domains string, redirectType string) error {
	if domains == "" {
		return fmt.Errorf("至少需要一个客服链接或手机号")
	}

	domainList := strings.Split(domains, ",")
	for _, domain := range domainList {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}

		if redirectType == "phone" {
			// 验证手机号格式：只要是纯数字即可
			// 移除空格和+号后进行验证
			cleanPhone := strings.ReplaceAll(domain, " ", "")
			cleanPhone = strings.ReplaceAll(cleanPhone, "+", "")
			phoneRegex := regexp.MustCompile(`^\d+$`)
			if !phoneRegex.MatchString(cleanPhone) {
				return fmt.Errorf("手机号格式不正确，只允许纯数字: %s", domain)
			}
		} else {
			// 验证 WhatsApp 链接格式：支持 whatsapp.* 和 wa.me 域名
			whatsappRegex := regexp.MustCompile(`^https?://([a-zA-Z0-9.-]*\.)?whatsapp\.(com|net|org|co\.uk|co\.in|co\.za|co\.br|co\.mx|co\.ar|co\.cl|co\.pe|co\.ve|co\.co|co\.id|co\.th|co\.my|co\.sg|co\.ph|co\.vn|co\.kr|co\.jp|co\.tw|co\.hk|co\.nz|co\.au|co\.ca|co\.us)(/.*)?$`)
			wameRegex := regexp.MustCompile(`^https?://wa\.me(/.*)?$`)
			
			if !whatsappRegex.MatchString(domain) && !wameRegex.MatchString(domain) {
				return fmt.Errorf("链接格式不正确，只允许 whatsapp官方域名或 wa.me 格式: %s", domain)
			}
		}
	}

	return nil
}

// CreateService 创建 WhatsApp 服务
func (s *WhatsAppService) CreateService(service *model.WhatsAppService) (*model.WhatsAppService, error) {
	// 设置默认值
	if service.RedirectType == "" {
		service.RedirectType = "phone"
	}
	if service.AccessRule == "" {
		service.AccessRule = "order"
	}
	if service.GreetingMode == "" {
		service.GreetingMode = "single"
	}
	
	// 处理问候语模式逻辑（参考 chuhai77777）
	if service.GreetingPool != "" {
		// 批量模式优先
		service.GreetingMode = "batch"
		service.GlobalGreeting = ""
	} else if service.GlobalGreeting != "" {
		// 单条模式
		service.GreetingMode = "single"
		service.GreetingPool = ""
	}
	
	// 初始化问候语索引
	service.CurrentGreetingIndex = 0

	// 验证域名或手机号格式
	if err := s.validateDomains(service.Domains, service.RedirectType); err != nil {
		return nil, err
	}

	// 检查短码是否已存在
	var existingService model.WhatsAppService
	err := s.db.Where("short_code = ? AND deleted_at IS NULL", service.ShortCode).First(&existingService).Error
	if err == nil {
		return nil, fmt.Errorf("短码已存在")
	}

	err = s.db.Create(service).Error
	if err != nil {
		return nil, err
	}

	return service, nil
}

// GetServiceByID 根据 ID 获取 WhatsApp 服务
func (s *WhatsAppService) GetServiceByID(id uint) (*model.WhatsAppService, error) {
	var service model.WhatsAppService
	err := s.db.Where("id = ? AND deleted_at IS NULL", id).First(&service).Error
	if err != nil {
		return nil, err
	}

	return &service, nil
}

// GetServiceByShortCode 根据短码获取 WhatsApp 服务
func (s *WhatsAppService) GetServiceByShortCode(shortCode string) (*model.WhatsAppService, error) {
	var service model.WhatsAppService
	err := s.db.Where("short_code = ? AND deleted_at IS NULL", shortCode).First(&service).Error
	if err != nil {
		return nil, err
	}

	return &service, nil
}

// UpdateService 更新 WhatsApp 服务
func (s *WhatsAppService) UpdateService(id uint, req *model.WhatsAppServiceUpdateRequest) (*model.WhatsAppService, error) {
	// 设置默认值
	if req.RedirectType == "" {
		req.RedirectType = "phone"
	}
	if req.AccessRule == "" {
		req.AccessRule = "order"
	}

	// 验证域名或手机号格式
	if err := s.validateDomains(req.Domains, req.RedirectType); err != nil {
		return nil, err
	}

	// 更新服务（不更新短码）
	err := s.db.Model(&model.WhatsAppService{}).Where("id = ?", id).Updates(map[string]interface{}{
		"service_name":      req.ServiceName,
		"description":       req.Description,
		"redirect_type":     req.RedirectType,
		"domains":           req.Domains,
		"access_rule":       req.AccessRule,
		"lock_ip":           req.LockIP,
		"global_greeting":   req.GlobalGreeting,
		"greeting_mode":     req.GreetingMode,
		"greeting_pool":     req.GreetingPool,
		"status":            req.Status,
		"sort":              req.Sort,
	}).Error
	if err != nil {
		return nil, err
	}

	// 返回更新后的服务
	return s.GetServiceByID(id)
}

// UpdateLinkMeta 更新链接的元数据（状态、备注、问候语）
func (s *WhatsAppService) UpdateLinkMeta(serviceID uint, linkStatusesJSON, linkRemarksJSON, linkGreetingsJSON string) error {
	updates := map[string]interface{}{
		"link_statuses":  linkStatusesJSON,
		"link_remarks":   linkRemarksJSON,
		"link_greetings": linkGreetingsJSON,
	}

	return s.db.Model(&model.WhatsAppService{}).Where("id = ?", serviceID).Updates(updates).Error
}

// DeleteService 删除 WhatsApp 服务
func (s *WhatsAppService) DeleteService(id uint) error {
	return s.db.Delete(&model.WhatsAppService{}, id).Error
}

// ValidateSingleDomain 验证单个域名或手机号格式
func (s *WhatsAppService) ValidateSingleDomain(domain string, redirectType string) error {
	domain = strings.TrimSpace(domain)
	if domain == "" {
		return fmt.Errorf("链接或手机号不能为空")
	}

	if redirectType == "phone" {
		// 验证手机号格式：只要是纯数字即可
		cleanPhone := strings.ReplaceAll(domain, " ", "")
		cleanPhone = strings.ReplaceAll(cleanPhone, "+", "")
		phoneRegex := regexp.MustCompile(`^\d+$`)
		if !phoneRegex.MatchString(cleanPhone) {
			return fmt.Errorf("手机号格式不正确，只允许纯数字: %s", domain)
		}
	} else {
		// 验证 WhatsApp 链接格式：支持 whatsapp.* 和 wa.me 域名
		whatsappRegex := regexp.MustCompile(`^https?://([a-zA-Z0-9.-]*\.)?whatsapp\.(com|net|org|co\.uk|co\.in|co\.za|co\.br|co\.mx|co\.ar|co\.cl|co\.pe|co\.ve|co\.co|co\.id|co\.th|co\.my|co\.sg|co\.ph|co\.vn|co\.kr|co\.jp|co\.tw|co\.hk|co\.nz|co\.au|co\.ca|co\.us)(/.*)?$`)
		wameRegex := regexp.MustCompile(`^https?://wa\.me(/.*)?$`)
		
		if !whatsappRegex.MatchString(domain) && !wameRegex.MatchString(domain) {
			return fmt.Errorf("链接格式不正确，只允许 whatsapp官方域名或 wa.me 格式: %s", domain)
		}
	}

	return nil
}

// UpdateServiceDomain 更新服务中的单个域名
func (s *WhatsAppService) UpdateServiceDomain(serviceID uint, oldURL, newURL string) error {
	// 获取服务
	service, err := s.GetServiceByID(serviceID)
	if err != nil {
		return err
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
		return fmt.Errorf("未找到要更新的链接: %s", oldURL)
	}

	// 更新数据库
	newDomains := strings.Join(updatedDomains, ",")
	err = s.db.Model(&model.WhatsAppService{}).Where("id = ?", serviceID).Update("domains", newDomains).Error
	if err != nil {
		return err
	}

	return nil
}

// UpdateServiceDomainWithMeta 更新服务中的单个域名并同步更新linkStatuses、linkRemarks和linkCustomerIds
func (s *WhatsAppService) UpdateServiceDomainWithMeta(serviceID uint, oldURL, newURL string) (*model.WhatsAppService, error) {
	// 获取服务
	service, err := s.GetServiceByID(serviceID)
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

	// 更新linkStatuses、linkRemarks和linkCustomerIds中的key
	var linkStatuses map[string]bool
	var linkRemarks map[string]string
	var linkCustomerIds map[string]string
	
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
	
	if service.LinkCustomerIds != "" {
		json.Unmarshal([]byte(service.LinkCustomerIds), &linkCustomerIds)
	} else {
		linkCustomerIds = make(map[string]string)
	}
	
	// 如果oldURL有status、remark或customerId，转移到newURL
	if status, exists := linkStatuses[oldURL]; exists {
		linkStatuses[newURL] = status
		delete(linkStatuses, oldURL)
	}
	
	if remark, exists := linkRemarks[oldURL]; exists {
		linkRemarks[newURL] = remark
		delete(linkRemarks, oldURL)
	}
	
	if customerId, exists := linkCustomerIds[oldURL]; exists {
		linkCustomerIds[newURL] = customerId
		delete(linkCustomerIds, oldURL)
	}
	
	// 序列化回JSON
	statusesJSON, _ := json.Marshal(linkStatuses)
	remarksJSON, _ := json.Marshal(linkRemarks)
	customerIdsJSON, _ := json.Marshal(linkCustomerIds)

	// 更新数据库
	newDomains := strings.Join(updatedDomains, ",")
	err = s.db.Model(&model.WhatsAppService{}).Where("id = ?", serviceID).Updates(map[string]interface{}{
		"domains":            newDomains,
		"link_statuses":      string(statusesJSON),
		"link_remarks":       string(remarksJSON),
		"link_customer_ids":  string(customerIdsJSON),
	}).Error
	if err != nil {
		return nil, err
	}

	// 返回更新后的服务
	return s.GetServiceByID(serviceID)
}

// GetServiceStats 获取服务统计数据
func (s *WhatsAppService) GetServiceStats(id uint, days int) (map[string]interface{}, error) {
	service, err := s.GetServiceByID(id)
	if err != nil {
		return nil, err
	}

	// 获取今日统计数据
	todayStats := s.getTodayStats(service.ID, service.ShortCode)

	// 计算总UV和PV
	var totalUV, totalPV int64
	for _, stat := range todayStats {
		totalUV += stat.UV
		totalPV += stat.PV
	}

	return map[string]interface{}{
		"service":    service,
		"todayStats": todayStats,
		"totalUV":    totalUV,
		"totalPV":    totalPV,
	}, nil
}

// GetTrafficData 获取流量数据（分流数据）
func (s *WhatsAppService) GetTrafficData(id uint) ([]map[string]interface{}, error) {
	service, err := s.GetServiceByID(id)
	if err != nil {
		return nil, err
	}

	domainList := service.GetDomainList()
	today := time.Now().Format("2006-01-02")
	
	// 解析链接状态、备注和客服ID
	var linkStatuses map[string]bool
	var linkRemarks map[string]string
	var linkCustomerIds map[string]string
	
	if service.LinkStatuses != "" {
		json.Unmarshal([]byte(service.LinkStatuses), &linkStatuses)
	}
	if service.LinkRemarks != "" {
		json.Unmarshal([]byte(service.LinkRemarks), &linkRemarks)
	}
	if service.LinkCustomerIds != "" {
		json.Unmarshal([]byte(service.LinkCustomerIds), &linkCustomerIds)
	}
	
	var trafficData []map[string]interface{}

	for _, domain := range domainList {
		// 从 Redis 获取统计数据
		uv, pv := s.getLinkStatsFromRedis(service.ShortCode, domain, today)
		
		// 获取链接状态（默认启用）
		status := true
		if linkStatuses != nil {
			if s, ok := linkStatuses[domain]; ok {
				status = s
			}
		}
		
		// 获取备注
		remark := ""
		if linkRemarks != nil {
			if r, ok := linkRemarks[domain]; ok {
				remark = r
			}
		}
		
		// 获取客服ID
		customerId := ""
		if linkCustomerIds != nil {
			if c, ok := linkCustomerIds[domain]; ok {
				customerId = c
			}
		}
		
		trafficData = append(trafficData, map[string]interface{}{
			"serviceId":  service.ID,
			"linkUrl":    domain,
			"uv":         uv,
			"pv":         pv,
			"percentage": 0, // 可以后续计算占比
			"status":     status,
			"remark":     remark,
			"customerId": customerId,
		})
	}

	return trafficData, nil
}

// UpdateWhatsAppLinkMeta 更新链接的meta信息(状态、备注、客服ID)
func (s *WhatsAppService) UpdateWhatsAppLinkMeta(serviceID uint, linkStatuses, linkRemarks, linkCustomerIds string) error {
	return s.db.Model(&model.WhatsAppService{}).Where("id = ?", serviceID).Updates(map[string]interface{}{
		"link_statuses":     linkStatuses,
		"link_remarks":      linkRemarks,
		"link_customer_ids": linkCustomerIds,
	}).Error
}

// ResetStats 重置统计数据
func (s *WhatsAppService) ResetStats(id uint) error {
	service, err := s.GetServiceByID(id)
	if err != nil {
		return err
	}

	// 清除 Redis 中的统计数据
	today := time.Now().Format("2006-01-02")
	
	// 清除服务级别统计
	serviceUVKey := fmt.Sprintf("whatsapp:uv:%s:%s", service.ShortCode, today)
	servicePVKey := fmt.Sprintf("whatsapp:pv:%s:%s", service.ShortCode, today)
	serviceIPKey := fmt.Sprintf("whatsapp:ips:%s:%s", service.ShortCode, today)
	
	ctx := context.Background()
	s.redisClient.Del(ctx, serviceUVKey)
	s.redisClient.Del(ctx, servicePVKey)
	s.redisClient.Del(ctx, serviceIPKey)

	// 清除链接级别统计
	domainList := service.GetDomainList()
	for _, domain := range domainList {
		domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
		
		linkUVKey := fmt.Sprintf("whatsapp:link:uv:%s:%s:%s", service.ShortCode, domainHash, today)
		linkPVKey := fmt.Sprintf("whatsapp:link:pv:%s:%s:%s", service.ShortCode, domainHash, today)
		linkIPKey := fmt.Sprintf("whatsapp:link:ips:%s:%s:%s", service.ShortCode, domainHash, today)
		
		s.redisClient.Del(ctx, linkUVKey)
		s.redisClient.Del(ctx, linkPVKey)
		s.redisClient.Del(ctx, linkIPKey)
	}

	return nil
}

// GetHistoricalStats 获取历史统计数据
func (s *WhatsAppService) GetHistoricalStats(id uint, days int) ([]model.WhatsAppStats, error) {
	service, err := s.GetServiceByID(id)
	if err != nil {
		return nil, err
	}

	// 计算日期范围
	endDate := time.Now().Format("2006-01-02")
	startDate := time.Now().AddDate(0, 0, -days+1).Format("2006-01-02")

	var stats []model.WhatsAppStats
	err = s.db.Where("service_id = ? AND date >= ? AND date <= ?", 
		service.ID, startDate, endDate).Order("date DESC").Find(&stats).Error
	
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// getTodayStats 获取今日统计数据
func (s *WhatsAppService) getTodayStats(serviceID uint, shortCode string) []model.WhatsAppStats {
	today := time.Now().Format("2006-01-02")
	
	// 从 Redis 获取服务级别统计
	serviceUV, servicePV := s.getServiceStatsFromRedis(shortCode, today)
	
	var stats []model.WhatsAppStats
	
	// 添加服务总计
	stats = append(stats, model.WhatsAppStats{
		ServiceID: serviceID,
		ShortCode: shortCode,
		TargetURL: "",
		Date:      today,
		UV:        serviceUV,
		PV:        servicePV,
	})

	// 添加各个链接的统计
	service, _ := s.GetServiceByID(serviceID)
	domainList := service.GetDomainList()
	
	for _, domain := range domainList {
		uv, pv := s.getLinkStatsFromRedis(shortCode, domain, today)
		stats = append(stats, model.WhatsAppStats{
			ServiceID: serviceID,
			ShortCode: shortCode,
			TargetURL: domain,
			Date:      today,
			UV:        uv,
			PV:        pv,
		})
	}

	return stats
}

// getServiceStatsFromRedis 从 Redis 获取服务级别统计
func (s *WhatsAppService) getServiceStatsFromRedis(shortCode, date string) (int64, int64) {
	ctx := context.Background()
	
	serviceUVKey := fmt.Sprintf("whatsapp:uv:%s:%s", shortCode, date)
	servicePVKey := fmt.Sprintf("whatsapp:pv:%s:%s", shortCode, date)
	
	uv := s.redisClient.PFCount(ctx, serviceUVKey).Val()
	pv, _ := s.redisClient.Get(ctx, servicePVKey).Int64()
	
	return uv, pv
}

// getLinkStatsFromRedis 从 Redis 获取链接级别统计
func (s *WhatsAppService) getLinkStatsFromRedis(shortCode, domain, date string) (int64, int64) {
	ctx := context.Background()
	
	domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
	linkUVKey := fmt.Sprintf("whatsapp:link:uv:%s:%s:%s", shortCode, domainHash, date)
	linkPVKey := fmt.Sprintf("whatsapp:link:pv:%s:%s:%s", shortCode, domainHash, date)
	
	uv := s.redisClient.PFCount(ctx, linkUVKey).Val()
	pv, _ := s.redisClient.Get(ctx, linkPVKey).Int64()
	
	return uv, pv
}

// UpdateGreetingIndex 更新问候语索引
func (s *WhatsAppService) UpdateGreetingIndex(serviceID uint, index int) error {
	return s.db.Model(&model.WhatsAppService{}).Where("id = ?", serviceID).Update("current_greeting_index", index).Error
}
