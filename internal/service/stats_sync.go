package service

import (
	"context"
	"crypto/md5"
	"fmt"
	"log"
	"strings"
	"time"

	"go7/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// StatsSyncService 统计数据同步服务
type StatsSyncService struct {
	db          *gorm.DB
	redisClient *redis.Client
}

// NewStatsSyncService 创建统计数据同步服务
func NewStatsSyncService(db *gorm.DB, redisClient *redis.Client) *StatsSyncService {
	return &StatsSyncService{
		db:          db,
		redisClient: redisClient,
	}
}

// SyncStatsToDatabase 将Redis中的统计数据同步到数据库
// 建议每小时执行一次，或者每天凌晨执行
func (s *StatsSyncService) SyncStatsToDatabase() error {
	ctx := context.Background()
	
	// 获取昨天的日期（因为今天的数据还在实时更新）
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	
	log.Printf("🔄 开始同步统计数据到数据库，日期: %s", yesterday)
	
	// 1. 同步服务级别的统计数据
	if err := s.syncServiceLevelStats(ctx, yesterday); err != nil {
		log.Printf("❌ 同步服务级别统计数据失败: %v", err)
		return err
	}
	
	// 2. 同步链接级别的统计数据
	if err := s.syncLinkLevelStats(ctx, yesterday); err != nil {
		log.Printf("❌ 同步链接级别统计数据失败: %v", err)
		return err
	}
	
	log.Printf("✅ 统计数据同步完成")
	return nil
}

// SyncSingleServiceStats 同步单个服务的统计数据(包括今天的数据) - 用于按需加载
func (s *StatsSyncService) SyncSingleServiceStats(serviceID uint, days int) error {
	// 为了向后兼容，默认使用 Kakao 服务类型
	return s.SyncSingleServiceStatsByType(serviceID, days, "kakao")
}

// SyncSingleServiceStatsByType 根据服务类型同步单个服务的统计数据
func (s *StatsSyncService) SyncSingleServiceStatsByType(serviceID uint, days int, serviceType string) error {
	ctx := context.Background()
	
	// 根据服务类型查询不同的服务表
	switch serviceType {
	case "kakao":
		var service model.KakaoService
		if err := s.db.First(&service, serviceID).Error; err != nil {
			return fmt.Errorf("查询Kakao服务失败: %w", err)
		}
		return s.syncKakaoServiceStats(ctx, service, days)
	case "line":
		var service model.LineService
		if err := s.db.First(&service, serviceID).Error; err != nil {
			return fmt.Errorf("查询Line服务失败: %w", err)
		}
		return s.syncLineServiceStats(ctx, service, days)
	case "whatsapp":
		var service model.WhatsAppService
		if err := s.db.First(&service, serviceID).Error; err != nil {
			return fmt.Errorf("查询WhatsApp服务失败: %w", err)
		}
		return s.syncWhatsAppServiceStats(ctx, service, days)
	case "tg":
		var service model.TGService
		if err := s.db.First(&service, serviceID).Error; err != nil {
			return fmt.Errorf("查询TG服务失败: %w", err)
		}
		return s.syncTGServiceStats(ctx, service, days)
	default:
		return fmt.Errorf("不支持的服务类型: %s", serviceType)
	}
}

// syncKakaoServiceStats 同步Kakao服务统计数据
func (s *StatsSyncService) syncKakaoServiceStats(ctx context.Context, service model.KakaoService, days int) error {
	
	log.Printf("🔄 开始同步Kakao服务 %s (ID:%d) 最近%d天的统计数据", service.Name, service.ID, days)
	
	// 同步最近N天的数据(包括今天)
	for i := 0; i < days; i++ {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		
		// 1. 同步服务级别数据
		if err := s.syncSingleServiceLevelStats(ctx, service, date); err != nil {
			log.Printf("❌ 同步服务级别数据失败(%s): %v", date, err)
			continue
		}
		
		// 2. 同步链接级别数据
		if err := s.syncSingleLinkLevelStats(ctx, service, date); err != nil {
			log.Printf("❌ 同步链接级别数据失败(%s): %v", date, err)
			continue
		}
		
		log.Printf("✅ 已同步 %s 的数据", date)
	}
	
	log.Printf("✅ 服务 %s 统计数据同步完成", service.Name)
	return nil
}

// syncSingleServiceLevelStats 同步单个服务的服务级别统计
func (s *StatsSyncService) syncSingleServiceLevelStats(ctx context.Context, service model.KakaoService, date string) error {
	serviceUVKey := fmt.Sprintf("kakao:uv:%s:%s", service.ShortCode, date)
	servicePVKey := fmt.Sprintf("kakao:pv:%s:%s", service.ShortCode, date)
	serviceIPKey := fmt.Sprintf("kakao:ips:%s:%s", service.ShortCode, date)
	
	uv := s.redisClient.PFCount(ctx, serviceUVKey).Val()
	pv, _ := s.redisClient.Get(ctx, servicePVKey).Int64()
	
	// 获取IP列表（优先选择非本地IP，显示更有代表性的IP）
	var ip string
	ips := s.redisClient.SMembers(ctx, serviceIPKey).Val()
	if len(ips) > 0 {
		// 优先选择非本地IP作为代表
		for _, candidateIP := range ips {
			if candidateIP != "::1" && candidateIP != "127.0.0.1" {
				ip = candidateIP
				break
			}
		}
		// 如果都是本地IP，则选择第一个
		if ip == "" {
			ip = ips[0]
		}
	}
	
	// 只有有数据时才保存
	if uv > 0 || pv > 0 {
		stats := model.KakaoStats{
			ServiceID: service.ID,
			ShortCode: service.ShortCode,
			TargetURL: "",
			Date:      date,
			UV:        uv,
			PV:        pv,
			IP:        ip,
		}
		
		var existingStats model.KakaoStats
		err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
			service.ID, service.ShortCode, "", date).First(&existingStats).Error
		
		if err == gorm.ErrRecordNotFound {
			return s.db.Create(&stats).Error
		} else if err == nil {
			return s.db.Model(&existingStats).Updates(map[string]interface{}{
				"uv": uv,
				"pv": pv,
				"ip": ip,
			}).Error
		}
		return err
	}
	return nil
}

// syncSingleLinkLevelStats 同步单个服务的链接级别统计
func (s *StatsSyncService) syncSingleLinkLevelStats(ctx context.Context, service model.KakaoService, date string) error {
	domainList := service.GetDomainList()
	
	for _, domain := range domainList {
		domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
		
		linkUVKey := fmt.Sprintf("kakao:link:uv:%s:%s:%s", service.ShortCode, domainHash, date)
		linkPVKey := fmt.Sprintf("kakao:link:pv:%s:%s:%s", service.ShortCode, domainHash, date)
		linkIPKey := fmt.Sprintf("kakao:link:ips:%s:%s:%s", service.ShortCode, domainHash, date)
		
		uv := s.redisClient.PFCount(ctx, linkUVKey).Val()
		pv, _ := s.redisClient.Get(ctx, linkPVKey).Int64()
		
		// 获取IP列表（优先选择非本地IP，显示更有代表性的IP）
		var ip string
		ips := s.redisClient.SMembers(ctx, linkIPKey).Val()
		if len(ips) > 0 {
			// 优先选择非本地IP作为代表
			for _, candidateIP := range ips {
				if candidateIP != "::1" && candidateIP != "127.0.0.1" {
					ip = candidateIP
					break
				}
			}
			// 如果都是本地IP，则选择第一个
			if ip == "" {
				ip = ips[0]
			}
		}
		
		if uv > 0 || pv > 0 {
			stats := model.KakaoStats{
				ServiceID: service.ID,
				ShortCode: service.ShortCode,
				TargetURL: domain,
				Date:      date,
				UV:        uv,
				PV:        pv,
				IP:        ip,
			}
			
			var existingStats model.KakaoStats
			err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
				service.ID, service.ShortCode, domain, date).First(&existingStats).Error
			
			if err == gorm.ErrRecordNotFound {
				if err := s.db.Create(&stats).Error; err != nil {
					log.Printf("❌ 创建链接统计记录失败: %v", err)
				}
			} else if err == nil {
				if err := s.db.Model(&existingStats).Updates(map[string]interface{}{
					"uv": uv,
					"pv": pv,
					"ip": ip,
				}).Error; err != nil {
					log.Printf("❌ 更新链接统计记录失败: %v", err)
				}
			}
		}
	}
	
	return nil
}

// syncServiceLevelStats 同步服务级别的统计数据
func (s *StatsSyncService) syncServiceLevelStats(ctx context.Context, date string) error {
	// 获取所有服务的短链接码
	var services []model.KakaoService
	if err := s.db.Find(&services).Error; err != nil {
		return fmt.Errorf("查询服务列表失败: %w", err)
	}
	
	for _, service := range services {
		// 从Redis获取服务级别的UV/PV
		serviceUVKey := fmt.Sprintf("kakao:uv:%s:%s", service.ShortCode, date)
		servicePVKey := fmt.Sprintf("kakao:pv:%s:%s", service.ShortCode, date)
		
		uv := s.redisClient.PFCount(ctx, serviceUVKey).Val()
		pv, _ := s.redisClient.Get(ctx, servicePVKey).Int64()
		
		// 只有有数据时才保存到数据库
		if uv > 0 || pv > 0 {
			stats := model.KakaoStats{
				ServiceID: service.ID,
				ShortCode: service.ShortCode,
				TargetURL: "", // 服务级别统计，目标URL为空
				Date:      date,
				UV:        uv,
				PV:        pv,
			}
			
			// 使用 ON DUPLICATE KEY UPDATE 或者先查询后更新
			var existingStats model.KakaoStats
			err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
				service.ID, service.ShortCode, "", date).First(&existingStats).Error
			
			if err == gorm.ErrRecordNotFound {
				// 记录不存在，创建新记录
				if err := s.db.Create(&stats).Error; err != nil {
					log.Printf("❌ 创建服务统计记录失败: %v", err)
				} else {
					log.Printf("✅ 创建服务统计记录: %s, UV: %d, PV: %d", service.ShortCode, uv, pv)
				}
			} else if err == nil {
				// 记录存在，更新数据
				if err := s.db.Model(&existingStats).Updates(map[string]interface{}{
					"uv": uv,
					"pv": pv,
				}).Error; err != nil {
					log.Printf("❌ 更新服务统计记录失败: %v", err)
				} else {
					log.Printf("✅ 更新服务统计记录: %s, UV: %d, PV: %d", service.ShortCode, uv, pv)
				}
			}
		}
	}
	
	return nil
}

// syncLinkLevelStats 同步链接级别的统计数据
func (s *StatsSyncService) syncLinkLevelStats(ctx context.Context, date string) error {
	// 获取所有服务的短链接码
	var services []model.KakaoService
	if err := s.db.Find(&services).Error; err != nil {
		return fmt.Errorf("查询服务列表失败: %w", err)
	}
	
	for _, service := range services {
		domainList := service.GetDomainList()
		
		for _, domain := range domainList {
			// 对domain做hash，与Redis key保持一致
			domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
			
			// 从Redis获取链接级别的UV/PV
			linkUVKey := fmt.Sprintf("kakao:link:uv:%s:%s:%s", service.ShortCode, domainHash, date)
			linkPVKey := fmt.Sprintf("kakao:link:pv:%s:%s:%s", service.ShortCode, domainHash, date)
			
			uv := s.redisClient.PFCount(ctx, linkUVKey).Val()
			pv, _ := s.redisClient.Get(ctx, linkPVKey).Int64()
			
			// 只有有数据时才保存到数据库
			if uv > 0 || pv > 0 {
				stats := model.KakaoStats{
					ServiceID: service.ID,
					ShortCode: service.ShortCode,
					TargetURL: domain, // 链接级别统计，记录具体的目标URL
					Date:      date,
					UV:        uv,
					PV:        pv,
				}
				
				// 使用 ON DUPLICATE KEY UPDATE 或者先查询后更新
				var existingStats model.KakaoStats
				err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
					service.ID, service.ShortCode, domain, date).First(&existingStats).Error
				
				if err == gorm.ErrRecordNotFound {
					// 记录不存在，创建新记录
					if err := s.db.Create(&stats).Error; err != nil {
						log.Printf("❌ 创建链接统计记录失败: %v", err)
					} else {
						log.Printf("✅ 创建链接统计记录: %s -> %s, UV: %d, PV: %d", service.ShortCode, domain, uv, pv)
					}
				} else if err == nil {
					// 记录存在，更新数据
					if err := s.db.Model(&existingStats).Updates(map[string]interface{}{
						"uv": uv,
						"pv": pv,
					}).Error; err != nil {
						log.Printf("❌ 更新链接统计记录失败: %v", err)
					} else {
						log.Printf("✅ 更新链接统计记录: %s -> %s, UV: %d, PV: %d", service.ShortCode, domain, uv, pv)
					}
				}
			}
		}
	}
	
	return nil
}

// GetStatsFromDatabase 从数据库获取统计数据（为了向后兼容，默认查询Kakao）
func (s *StatsSyncService) GetStatsFromDatabase(serviceID uint, startDate, endDate string) ([]model.KakaoStats, error) {
	result, err := s.GetStatsFromDatabaseByType(serviceID, startDate, endDate, "kakao")
	if err != nil {
		return nil, err
	}
	return result.([]model.KakaoStats), nil
}

// GetStatsFromDatabaseByType 根据服务类型从数据库获取统计数据
func (s *StatsSyncService) GetStatsFromDatabaseByType(serviceID uint, startDate, endDate, serviceType string) (interface{}, error) {
	query := s.db.Where("service_id = ?", serviceID)
	
	if startDate != "" {
		query = query.Where("date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("date <= ?", endDate)
	}
	
	switch serviceType {
	case "kakao":
		var stats []model.KakaoStats
		err := query.Order("date DESC, target_url").Find(&stats).Error
		return stats, err
	case "line":
		var stats []model.LineStats
		err := query.Order("date DESC, target_url").Find(&stats).Error
		return stats, err
	case "whatsapp":
		var stats []model.WhatsAppStats
		err := query.Order("date DESC, target_url").Find(&stats).Error
		return stats, err
	case "tg":
		var stats []model.TGStats
		err := query.Order("date DESC, target_url").Find(&stats).Error
		return stats, err
	default:
		return nil, fmt.Errorf("不支持的服务类型: %s", serviceType)
	}
}

// GetServiceStatsFromDatabase 从数据库获取服务级别的统计数据
func (s *StatsSyncService) GetServiceStatsFromDatabase(serviceID uint, startDate, endDate string) ([]model.KakaoStats, error) {
	var stats []model.KakaoStats
	
	query := s.db.Where("service_id = ? AND target_url = ''", serviceID)
	
	if startDate != "" {
		query = query.Where("date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("date <= ?", endDate)
	}
	
	err := query.Order("date DESC").Find(&stats).Error
	return stats, err
}

// GetLinkStatsFromDatabase 从数据库获取链接级别的统计数据
func (s *StatsSyncService) GetLinkStatsFromDatabase(serviceID uint, startDate, endDate string) ([]model.KakaoStats, error) {
	var stats []model.KakaoStats
	
	query := s.db.Where("service_id = ? AND target_url != ''", serviceID)
	
	if startDate != "" {
		query = query.Where("date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("date <= ?", endDate)
	}
	
	err := query.Order("date DESC, target_url").Find(&stats).Error
	return stats, err
}

// syncLineServiceStats 同步Line服务统计数据
func (s *StatsSyncService) syncLineServiceStats(ctx context.Context, service model.LineService, days int) error {
	
	log.Printf("🔄 开始同步Line服务 %s (ID:%d) 最近%d天的统计数据", service.Name, service.ID, days)
	
	// 同步最近N天的数据(包括今天)
	for i := 0; i < days; i++ {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		
		// 1. 同步服务级别数据
		if err := s.syncSingleLineServiceLevelStats(ctx, service, date); err != nil {
			log.Printf("❌ 同步Line服务级别数据失败(%s): %v", date, err)
			continue
		}
		
		// 2. 同步链接级别数据
		if err := s.syncSingleLineLinkLevelStats(ctx, service, date); err != nil {
			log.Printf("❌ 同步Line链接级别数据失败(%s): %v", date, err)
			continue
		}
		
		log.Printf("✅ 已同步 %s 的Line数据", date)
	}
	
	log.Printf("✅ Line服务 %s 统计数据同步完成", service.Name)
	return nil
}

// syncWhatsAppServiceStats 同步WhatsApp服务统计数据
func (s *StatsSyncService) syncWhatsAppServiceStats(ctx context.Context, service model.WhatsAppService, days int) error {
	
	log.Printf("🔄 开始同步WhatsApp服务 %s (ID:%d) 最近%d天的统计数据", service.ServiceName, service.ID, days)
	
	// 同步最近N天的数据(包括今天)
	for i := 0; i < days; i++ {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		
		// 1. 同步服务级别数据
		if err := s.syncSingleWhatsAppServiceLevelStats(ctx, service, date); err != nil {
			log.Printf("❌ 同步WhatsApp服务级别数据失败(%s): %v", date, err)
			continue
		}
		
		// 2. 同步链接级别数据
		if err := s.syncSingleWhatsAppLinkLevelStats(ctx, service, date); err != nil {
			log.Printf("❌ 同步WhatsApp链接级别数据失败(%s): %v", date, err)
			continue
		}
		
		log.Printf("✅ 已同步 %s 的WhatsApp数据", date)
	}
	
	log.Printf("✅ WhatsApp服务 %s 统计数据同步完成", service.ServiceName)
	return nil
}

// syncSingleLineServiceLevelStats 同步单个Line服务的服务级别统计
func (s *StatsSyncService) syncSingleLineServiceLevelStats(ctx context.Context, service model.LineService, date string) error {
	serviceUVKey := fmt.Sprintf("line:uv:%s:%s", service.ShortCode, date)
	servicePVKey := fmt.Sprintf("line:pv:%s:%s", service.ShortCode, date)
	serviceIPKey := fmt.Sprintf("line:ips:%s:%s", service.ShortCode, date)
	
	uv := s.redisClient.PFCount(ctx, serviceUVKey).Val()
	pv, _ := s.redisClient.Get(ctx, servicePVKey).Int64()
	
	// 获取IP列表（优先选择非本地IP，显示更有代表性的IP）
	var ip string
	ips := s.redisClient.SMembers(ctx, serviceIPKey).Val()
	if len(ips) > 0 {
		// 优先选择非本地IP作为代表
		for _, candidateIP := range ips {
			if candidateIP != "::1" && candidateIP != "127.0.0.1" {
				ip = candidateIP
				break
			}
		}
		// 如果都是本地IP，则选择第一个
		if ip == "" {
			ip = ips[0]
		}
	}
	
	// 只有有数据时才保存
	if uv > 0 || pv > 0 {
		stats := model.LineStats{
			ServiceID: service.ID,
			ShortCode: service.ShortCode,
			TargetURL: "",
			Date:      date,
			UV:        uv,
			PV:        pv,
			IP:        ip,
		}
		
		var existingStats model.LineStats
		err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
			service.ID, service.ShortCode, "", date).First(&existingStats).Error
		
		if err == gorm.ErrRecordNotFound {
			return s.db.Create(&stats).Error
		} else if err == nil {
			return s.db.Model(&existingStats).Updates(map[string]interface{}{
				"uv": uv,
				"pv": pv,
				"ip": ip,
			}).Error
		}
		return err
	}
	
	return nil
}

// syncSingleLineLinkLevelStats 同步单个Line服务的链接级别统计
func (s *StatsSyncService) syncSingleLineLinkLevelStats(ctx context.Context, service model.LineService, date string) error {
	// 解析服务配置的域名
	domains := strings.Split(service.Domains, ",")
	
	for _, domain := range domains {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}
		
		// 对domain做简单hash，避免URL中的特殊字符影响Redis Key（与trackUniqueVisitor保持一致）
		domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
		
		linkUVKey := fmt.Sprintf("line:link:uv:%s:%s:%s", service.ShortCode, domainHash, date)
		linkPVKey := fmt.Sprintf("line:link:pv:%s:%s:%s", service.ShortCode, domainHash, date)
		linkIPKey := fmt.Sprintf("line:link:ips:%s:%s:%s", service.ShortCode, domainHash, date)
		
		uv := s.redisClient.PFCount(ctx, linkUVKey).Val()
		pv, _ := s.redisClient.Get(ctx, linkPVKey).Int64()
		
		// 获取IP列表（优先选择非本地IP）
		var ip string
		ips := s.redisClient.SMembers(ctx, linkIPKey).Val()
		if len(ips) > 0 {
			for _, candidateIP := range ips {
				if candidateIP != "::1" && candidateIP != "127.0.0.1" {
					ip = candidateIP
					break
				}
			}
			if ip == "" {
				ip = ips[0]
			}
		}
		
		// 只有有数据时才保存
		if uv > 0 || pv > 0 {
			stats := model.LineStats{
				ServiceID: service.ID,
				ShortCode: service.ShortCode,
				TargetURL: domain,
				Date:      date,
				UV:        uv,
				PV:        pv,
				IP:        ip,
			}
			
			var existingStats model.LineStats
			err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
				service.ID, service.ShortCode, domain, date).First(&existingStats).Error
			
			if err == gorm.ErrRecordNotFound {
				if err := s.db.Create(&stats).Error; err != nil {
					return err
				}
			} else if err == nil {
				if err := s.db.Model(&existingStats).Updates(map[string]interface{}{
					"uv": uv,
					"pv": pv,
					"ip": ip,
				}).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
	}
	
	return nil
}

// syncSingleWhatsAppServiceLevelStats 同步单个WhatsApp服务的服务级别统计
func (s *StatsSyncService) syncSingleWhatsAppServiceLevelStats(ctx context.Context, service model.WhatsAppService, date string) error {
	serviceUVKey := fmt.Sprintf("whatsapp:uv:%s:%s", service.ShortCode, date)
	servicePVKey := fmt.Sprintf("whatsapp:pv:%s:%s", service.ShortCode, date)
	serviceIPKey := fmt.Sprintf("whatsapp:ips:%s:%s", service.ShortCode, date)
	
	uv := s.redisClient.PFCount(ctx, serviceUVKey).Val()
	pv, _ := s.redisClient.Get(ctx, servicePVKey).Int64()
	
	// 获取IP列表（优先选择非本地IP，显示更有代表性的IP）
	var ip string
	ips := s.redisClient.SMembers(ctx, serviceIPKey).Val()
	if len(ips) > 0 {
		// 优先选择非本地IP作为代表
		for _, candidateIP := range ips {
			if candidateIP != "::1" && candidateIP != "127.0.0.1" {
				ip = candidateIP
				break
			}
		}
		// 如果都是本地IP，则选择第一个
		if ip == "" {
			ip = ips[0]
		}
	}
	
	// 只有有数据时才保存
	if uv > 0 || pv > 0 {
		stats := model.WhatsAppStats{
			ServiceID: service.ID,
			ShortCode: service.ShortCode,
			TargetURL: "",
			Date:      date,
			UV:        uv,
			PV:        pv,
			IP:        ip,
		}
		
		var existingStats model.WhatsAppStats
		err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
			service.ID, service.ShortCode, "", date).First(&existingStats).Error
		
		if err == gorm.ErrRecordNotFound {
			return s.db.Create(&stats).Error
		} else if err == nil {
			return s.db.Model(&existingStats).Updates(map[string]interface{}{
				"uv": uv,
				"pv": pv,
				"ip": ip,
			}).Error
		}
		return err
	}
	
	return nil
}

// syncSingleWhatsAppLinkLevelStats 同步单个WhatsApp服务的链接级别统计
func (s *StatsSyncService) syncSingleWhatsAppLinkLevelStats(ctx context.Context, service model.WhatsAppService, date string) error {
	// 获取服务配置的域名列表
	domains := service.GetDomainList()
	
	for _, domain := range domains {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}
		
		// 对domain做简单hash，避免URL中的特殊字符影响Redis Key（与trackUniqueVisitor保持一致）
		domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
		
		linkUVKey := fmt.Sprintf("whatsapp:link:uv:%s:%s:%s", service.ShortCode, domainHash, date)
		linkPVKey := fmt.Sprintf("whatsapp:link:pv:%s:%s:%s", service.ShortCode, domainHash, date)
		linkIPKey := fmt.Sprintf("whatsapp:link:ips:%s:%s:%s", service.ShortCode, domainHash, date)
		
		uv := s.redisClient.PFCount(ctx, linkUVKey).Val()
		pv, _ := s.redisClient.Get(ctx, linkPVKey).Int64()
		
		// 获取IP列表（优先选择非本地IP）
		var ip string
		ips := s.redisClient.SMembers(ctx, linkIPKey).Val()
		if len(ips) > 0 {
			for _, candidateIP := range ips {
				if candidateIP != "::1" && candidateIP != "127.0.0.1" {
					ip = candidateIP
					break
				}
			}
			if ip == "" {
				ip = ips[0]
			}
		}
		
		// 只有有数据时才保存
		if uv > 0 || pv > 0 {
			stats := model.WhatsAppStats{
				ServiceID: service.ID,
				ShortCode: service.ShortCode,
				TargetURL: domain,
				Date:      date,
				UV:        uv,
				PV:        pv,
				IP:        ip,
			}
			
			var existingStats model.WhatsAppStats
			err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
				service.ID, service.ShortCode, domain, date).First(&existingStats).Error
			
			if err == gorm.ErrRecordNotFound {
				if err := s.db.Create(&stats).Error; err != nil {
					return err
				}
			} else if err == nil {
				if err := s.db.Model(&existingStats).Updates(map[string]interface{}{
					"uv": uv,
					"pv": pv,
					"ip": ip,
				}).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
	}
	
	return nil
}

// syncTGServiceStats 同步TG服务统计数据
func (s *StatsSyncService) syncTGServiceStats(ctx context.Context, service model.TGService, days int) error {
	
	log.Printf("🔄 开始同步TG服务 %s (ID:%d) 最近%d天的统计数据", service.Name, service.ID, days)
	
	// 同步最近N天的数据(包括今天)
	for i := 0; i < days; i++ {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		
		// 1. 同步服务级别数据
		if err := s.syncSingleTGServiceLevelStats(ctx, service, date); err != nil {
			log.Printf("❌ 同步TG服务级别数据失败(%s): %v", date, err)
			continue
		}
		
		// 2. 同步链接级别数据
		if err := s.syncSingleTGLinkLevelStats(ctx, service, date); err != nil {
			log.Printf("❌ 同步TG链接级别数据失败(%s): %v", date, err)
			continue
		}
		
		log.Printf("✅ 已同步 %s 的TG数据", date)
	}
	
	log.Printf("✅ TG服务 %s 统计数据同步完成", service.Name)
	return nil
}

// syncSingleTGServiceLevelStats 同步单个TG服务的服务级别统计
func (s *StatsSyncService) syncSingleTGServiceLevelStats(ctx context.Context, service model.TGService, date string) error {
	serviceUVKey := fmt.Sprintf("tg:uv:%s:%s", service.ShortCode, date)
	servicePVKey := fmt.Sprintf("tg:pv:%s:%s", service.ShortCode, date)
	serviceIPKey := fmt.Sprintf("tg:ips:%s:%s", service.ShortCode, date)
	
	uv := s.redisClient.PFCount(ctx, serviceUVKey).Val()
	pv, _ := s.redisClient.Get(ctx, servicePVKey).Int64()
	
	// 获取IP列表（优先选择非本地IP，显示更有代表性的IP）
	var ip string
	ips := s.redisClient.SMembers(ctx, serviceIPKey).Val()
	if len(ips) > 0 {
		// 优先选择非本地IP作为代表
		for _, candidateIP := range ips {
			if candidateIP != "::1" && candidateIP != "127.0.0.1" {
				ip = candidateIP
				break
			}
		}
		// 如果都是本地IP，则选择第一个
		if ip == "" {
			ip = ips[0]
		}
	}
	
	// 只有有数据时才保存
	if uv > 0 || pv > 0 {
		stats := model.TGStats{
			ServiceID: service.ID,
			ShortCode: service.ShortCode,
			TargetURL: "",
			Date:      date,
			UV:        uv,
			PV:        pv,
			IP:        ip,
		}
		
		var existingStats model.TGStats
		err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
			service.ID, service.ShortCode, "", date).First(&existingStats).Error
		
		if err == gorm.ErrRecordNotFound {
			return s.db.Create(&stats).Error
		} else if err == nil {
			return s.db.Model(&existingStats).Updates(map[string]interface{}{
				"uv": uv,
				"pv": pv,
				"ip": ip,
			}).Error
		}
		return err
	}
	
	return nil
}

// syncSingleTGLinkLevelStats 同步单个TG服务的链接级别统计
func (s *StatsSyncService) syncSingleTGLinkLevelStats(ctx context.Context, service model.TGService, date string) error {
	// 解析服务配置的域名
	domains := strings.Split(service.Domains, ",")
	
	for _, domain := range domains {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}
		
		// 对domain做简单hash，避免URL中的特殊字符影响Redis Key（与trackUniqueVisitor保持一致）
		domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
		
		linkUVKey := fmt.Sprintf("tg:link:uv:%s:%s:%s", service.ShortCode, domainHash, date)
		linkPVKey := fmt.Sprintf("tg:link:pv:%s:%s:%s", service.ShortCode, domainHash, date)
		linkIPKey := fmt.Sprintf("tg:link:ips:%s:%s:%s", service.ShortCode, domainHash, date)
		
		uv := s.redisClient.PFCount(ctx, linkUVKey).Val()
		pv, _ := s.redisClient.Get(ctx, linkPVKey).Int64()
		
		// 获取IP列表（优先选择非本地IP）
		var ip string
		ips := s.redisClient.SMembers(ctx, linkIPKey).Val()
		if len(ips) > 0 {
			for _, candidateIP := range ips {
				if candidateIP != "::1" && candidateIP != "127.0.0.1" {
					ip = candidateIP
					break
				}
			}
			if ip == "" {
				ip = ips[0]
			}
		}
		
		// 只有有数据时才保存
		if uv > 0 || pv > 0 {
			stats := model.TGStats{
				ServiceID: service.ID,
				ShortCode: service.ShortCode,
				TargetURL: domain,
				Date:      date,
				UV:        uv,
				PV:        pv,
				IP:        ip,
			}
			
			var existingStats model.TGStats
			err := s.db.Where("service_id = ? AND short_code = ? AND target_url = ? AND date = ?", 
				service.ID, service.ShortCode, domain, date).First(&existingStats).Error
			
			if err == gorm.ErrRecordNotFound {
				if err := s.db.Create(&stats).Error; err != nil {
					return err
				}
			} else if err == nil {
				if err := s.db.Model(&existingStats).Updates(map[string]interface{}{
					"uv": uv,
					"pv": pv,
					"ip": ip,
				}).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
	}
	
	return nil
}
