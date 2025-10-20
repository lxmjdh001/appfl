package handler

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"go7/internal/model"
	"go7/internal/service"
)

// WhatsAppHandler WhatsApp 处理器
type WhatsAppHandler struct {
	db          *gorm.DB
	redisClient *redis.Client
	whatsappService *service.WhatsAppService
	statsSyncService *service.StatsSyncService
}

// NewWhatsAppHandler 创建新的 WhatsApp 处理器
func NewWhatsAppHandler(db *gorm.DB, redisClient *redis.Client) *WhatsAppHandler {
	return &WhatsAppHandler{
		db:          db,
		redisClient: redisClient,
		whatsappService: service.NewWhatsAppService(db, redisClient),
		statsSyncService: service.NewStatsSyncService(db, redisClient),
	}
}

// GetWhatsAppServices 获取所有 WhatsApp 服务
func (h *WhatsAppHandler) GetWhatsAppServices(c *gin.Context) {
	services, err := h.whatsappService.GetAllServices()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取服务列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    services,
	})
}

// CreateWhatsAppService 创建 WhatsApp 服务
func (h *WhatsAppHandler) CreateWhatsAppService(c *gin.Context) {
	var req model.WhatsAppServiceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 生成短码
	shortCode := h.generateShortCode()

	// 创建服务对象
	service := &model.WhatsAppService{
		ShortCode:      shortCode,
		ServiceName:    req.ServiceName,
		Description:    req.Description,
		RedirectType:   req.RedirectType,
		Domains:        req.Domains,
		AccessRule:     req.AccessRule,
		LockIP:         req.LockIP,
		GlobalGreeting: req.GlobalGreeting,
		GreetingMode:   req.GreetingMode,
		GreetingPool:   req.GreetingPool,
		Status:         req.Status,
		Sort:           req.Sort,
	}

	createdService, err := h.whatsappService.CreateService(service)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "创建成功",
		"data":    h.toResponse(createdService),
	})
}

// GetWhatsAppServiceByID 根据 ID 获取 WhatsApp 服务
func (h *WhatsAppHandler) GetWhatsAppServiceByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务ID"})
		return
	}

	service, err := h.whatsappService.GetServiceByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    service,
	})
}

// UpdateWhatsAppService 更新 WhatsApp 服务
func (h *WhatsAppHandler) UpdateWhatsAppService(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务ID"})
		return
	}

	var req model.WhatsAppServiceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedService, err := h.whatsappService.UpdateService(uint(id), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新服务失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    updatedService,
	})
}

// DeleteWhatsAppService 删除 WhatsApp 服务
func (h *WhatsAppHandler) DeleteWhatsAppService(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务ID"})
		return
	}

	err = h.whatsappService.DeleteService(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除服务失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "服务删除成功",
	})
}

// GetWhatsAppStats 获取 WhatsApp 服务统计数据
func (h *WhatsAppHandler) GetWhatsAppStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务ID"})
		return
	}

	daysStr := c.DefaultQuery("days", "1")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days < 1 || days > 7 {
		days = 1
	}

	stats, err := h.whatsappService.GetServiceStats(uint(id), days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取统计数据失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// GetWhatsAppTrafficData 获取 WhatsApp 服务流量数据（分流数据）
func (h *WhatsAppHandler) GetWhatsAppTrafficData(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务ID"})
		return
	}

	trafficData, err := h.whatsappService.GetTrafficData(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取流量数据失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    trafficData,
	})
}

// UpdateWhatsAppLinkStatus 更新 WhatsApp 链接状态
func (h *WhatsAppHandler) UpdateWhatsAppLinkStatus(c *gin.Context) {
	var req struct {
		ServiceID  uint   `json:"serviceId" binding:"required"`
		LinkURL    string `json:"linkUrl" binding:"required"`
		Status     *bool  `json:"status"`
		Remark     *string `json:"remark"`
		CustomerID *string `json:"customerId"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 直接查询数据库获取完整的service model
	var service model.WhatsAppService
	if err := h.whatsappService.GetDB().First(&service, req.ServiceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "服务不存在"})
		return
	}
	
	// 解析现有的statuses、remarks和customerIds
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
	
	// 只更新传入的字段
	if req.Status != nil {
		linkStatuses[req.LinkURL] = *req.Status
	}
	if req.Remark != nil {
		linkRemarks[req.LinkURL] = *req.Remark
	}
	if req.CustomerID != nil {
		linkCustomerIds[req.LinkURL] = *req.CustomerID
	}
	
	// 序列化回JSON
	statusesJSON, _ := json.Marshal(linkStatuses)
	remarksJSON, _ := json.Marshal(linkRemarks)
	customerIdsJSON, _ := json.Marshal(linkCustomerIds)
	
	// 更新数据库
	if err := h.whatsappService.UpdateWhatsAppLinkMeta(req.ServiceID, string(statusesJSON), string(remarksJSON), string(customerIdsJSON)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "链接状态更新成功",
	})
}

// UpdateWhatsAppLinkContent 更新 WhatsApp 链接内容（编辑链接或手机号）
func (h *WhatsAppHandler) UpdateWhatsAppLinkContent(c *gin.Context) {
	var req struct {
		ServiceID uint   `json:"serviceId" binding:"required"`
		OldURL    string `json:"oldUrl" binding:"required"`
		NewURL    string `json:"newUrl" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取服务信息
	service, err := h.whatsappService.GetServiceByID(req.ServiceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "服务不存在"})
		return
	}

	// 验证新URL格式
	if err := h.whatsappService.ValidateSingleDomain(req.NewURL, service.RedirectType); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 更新服务中的域名列表（同时更新linkStatuses、linkRemarks和linkCustomerIds的key）
	updatedService, err := h.whatsappService.UpdateServiceDomainWithMeta(req.ServiceID, req.OldURL, req.NewURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新失败"})
		return
	}

	// 🚀 关键优化：清除Redis缓存（确保分流逻辑使用最新配置）
	// WhatsApp没有服务级别的缓存，但我们需要清除IP锁定缓存中的旧URL
	ctx := context.Background()
	pattern := fmt.Sprintf("whatsapp:ip_lock:%s:*", updatedService.ShortCode)
	iter := h.redisClient.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()
		// 检查缓存的值是否是oldURL，如果是则删除（让其重新分配）
		cachedURL := h.redisClient.Get(ctx, key).Val()
		if cachedURL == req.OldURL {
			h.redisClient.Del(ctx, key)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "链接内容更新成功",
	})
}

// ResetWhatsAppStats 重置 WhatsApp 统计数据
func (h *WhatsAppHandler) ResetWhatsAppStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务ID"})
		return
	}

	err = h.whatsappService.ResetStats(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重置统计数据失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "统计数据重置成功",
	})
}

// GetHistoricalStats 获取历史统计数据（访问统计页面）
func (h *WhatsAppHandler) GetHistoricalStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务ID"})
		return
	}

	daysStr := c.DefaultQuery("days", "1")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days < 1 || days > 7 {
		days = 1
	}

	// 先同步统计数据到 MySQL
	err = h.statsSyncService.SyncSingleServiceStatsByType(uint(id), days, "whatsapp")
	if err != nil {
		log.Printf("❌ 同步 WhatsApp 统计数据失败: %v", err)
		// 不返回错误，继续查询已有数据
	}

	// 获取历史统计数据
	stats, err := h.whatsappService.GetHistoricalStats(uint(id), days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取历史统计数据失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// ManualSyncStats 手动同步统计数据
func (h *WhatsAppHandler) ManualSyncStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务ID"})
		return
	}

	err = h.statsSyncService.SyncSingleServiceStatsByType(uint(id), 1, "whatsapp")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "同步统计数据失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "统计数据同步成功",
	})
}

// RedirectByShortCode 根据短码重定向
func (h *WhatsAppHandler) RedirectByShortCode(c *gin.Context) {
	shortCode := c.Param("shortCode")
	if shortCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "短码不能为空"})
		return
	}

	// 获取服务信息
	service, err := h.whatsappService.GetServiceByShortCode(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务不存在"})
		return
	}

	if !service.Status {
		c.JSON(http.StatusForbidden, gin.H{"error": "服务已禁用"})
		return
	}

	// 获取客户端IP
	clientIP := c.ClientIP()
	ctx := context.Background()

	// 获取所有域名
	domainList := service.GetDomainList()
	if len(domainList) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "没有可用的目标链接"})
		return
	}

	// 🔥 过滤禁用的链接（从LinkStatuses JSON中读取）
	var linkStatuses map[string]bool
	if service.LinkStatuses != "" {
		json.Unmarshal([]byte(service.LinkStatuses), &linkStatuses)
	}
	
	// 只保留启用的链接
	var enabledDomains []string
	for _, domain := range domainList {
		// 如果LinkStatuses中没有该链接，默认为启用(true)
		isEnabled := true
		if linkStatuses != nil {
			if status, exists := linkStatuses[domain]; exists {
				isEnabled = status
			}
		}
		
		if isEnabled {
			enabledDomains = append(enabledDomains, domain)
		}
	}
	
	// 检查是否还有可用链接
	if len(enabledDomains) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "所有链接均已禁用"})
		return
	}
	
	// 使用启用的链接进行分流
	domainList = enabledDomains

	// 🚀 优化3：根据IP锁定和访问规则选择域名
	var targetDomain string
	
	// 🔒 IP锁定功能：确保同一个IP始终访问同一个客服链接
	if service.LockIP {
		ipLockKey := fmt.Sprintf("whatsapp:ip_lock:%s:%s", shortCode, clientIP)
		cachedDomain := h.redisClient.Get(ctx, ipLockKey).Val()
		if cachedDomain != "" {
			// 检查缓存的域名是否还在启用列表中
			isValidDomain := false
			for _, domain := range domainList {
				if domain == cachedDomain {
					isValidDomain = true
					break
				}
			}
			
			if isValidDomain {
				// 🎯 IP锁定命中且链接仍启用：返回缓存的域名
				targetDomain = cachedDomain
			} else {
				// ⚠️ 锁定的链接已被禁用：重新分配并更新缓存
				targetDomain = h.selectDomainByRule(ctx, shortCode, domainList, service.AccessRule)
				h.redisClient.Set(ctx, ipLockKey, targetDomain, 48*time.Hour)
			}
		} else {
			// 🆕 首次访问：根据访问规则分配域名
			targetDomain = h.selectDomainByRule(ctx, shortCode, domainList, service.AccessRule)
			// 🚀 高并发优化：将IP与域名绑定，缓存到Redis（TTL: 48小时）
			// 48小时内同一IP访问都会跳转到相同的客服链接
			h.redisClient.Set(ctx, ipLockKey, targetDomain, 48*time.Hour)
		}
	} else {
		// 未启用IP锁定：每次都按规则选择域名
		targetDomain = h.selectDomainByRule(ctx, shortCode, domainList, service.AccessRule)
	}
	
	// 📊 UV/PV统计：记录每个具体客服链接的独立访客
	h.trackUniqueVisitor(ctx, shortCode, targetDomain, clientIP)
	
	// 🔥 根据跳转类型决定跳转方式
	var redirectURL string
	if service.RedirectType == "phone" {
		// 手机号模式：构造 WhatsApp 链接
		// WhatsApp 链接格式：https://wa.me/{phone}?text={greeting}
		phone := strings.ReplaceAll(targetDomain, "+", "") // 移除+号
		phone = strings.ReplaceAll(phone, " ", "")         // 移除空格
		
		// 获取问候语（支持批量轮询）
		greeting := h.getCurrentGreeting(service)
		if greeting == "" {
			greeting = "你好，我想咨询一下。"
		}
		
		redirectURL = fmt.Sprintf("https://wa.me/%s?text=%s", phone, greeting)
	} else {
		// 链接模式：直接跳转到链接
		redirectURL = targetDomain
	}
	
	// 重定向到目标URL
	c.Redirect(http.StatusFound, redirectURL)
}

// trackUniqueVisitor 记录独立访客访问
func (h *WhatsAppHandler) trackUniqueVisitor(ctx context.Context, shortCode string, targetDomain string, ip string) {
	// 🚀 高并发优化：使用Redis HyperLogLog统计UV
	// HyperLogLog优势：内存占用极小（12KB可统计数百万UV），误差率0.81%

	today := time.Now().Format("2006-01-02")

	// 🔥 1. 记录服务级别的UV/PV/IP（用于列表页面显示）
	serviceUVKey := fmt.Sprintf("whatsapp:uv:%s:%s", shortCode, today)
	servicePVKey := fmt.Sprintf("whatsapp:pv:%s:%s", shortCode, today)
	serviceIPKey := fmt.Sprintf("whatsapp:ips:%s:%s", shortCode, today)

	h.redisClient.PFAdd(ctx, serviceUVKey, ip)
	h.redisClient.Incr(ctx, servicePVKey)
	h.redisClient.SAdd(ctx, serviceIPKey, ip) // 记录IP到Set
	h.redisClient.Expire(ctx, serviceUVKey, 7*24*time.Hour) // 保留7天
	h.redisClient.Expire(ctx, servicePVKey, 7*24*time.Hour) // 保留7天
	h.redisClient.Expire(ctx, serviceIPKey, 7*24*time.Hour) // 保留7天

	// 🔥 2. 记录具体链接级别的UV/PV（用于分流数据详情）
	// 对domain做简单hash，避免URL中的特殊字符影响Redis Key
	domainHash := fmt.Sprintf("%x", md5.Sum([]byte(targetDomain)))[:8]

	linkUVKey := fmt.Sprintf("whatsapp:link:uv:%s:%s:%s", shortCode, domainHash, today)
	linkPVKey := fmt.Sprintf("whatsapp:link:pv:%s:%s:%s", shortCode, domainHash, today)
	linkIPKey := fmt.Sprintf("whatsapp:link:ips:%s:%s:%s", shortCode, domainHash, today)

	h.redisClient.PFAdd(ctx, linkUVKey, ip)
	h.redisClient.Incr(ctx, linkPVKey)
	h.redisClient.SAdd(ctx, linkIPKey, ip) // 记录IP到Set
	h.redisClient.Expire(ctx, linkUVKey, 7*24*time.Hour) // 保留7天
	h.redisClient.Expire(ctx, linkPVKey, 7*24*time.Hour) // 保留7天
	h.redisClient.Expire(ctx, linkIPKey, 7*24*time.Hour) // 保留7天
}

// selectDomainByRule 根据访问规则选择域名
func (h *WhatsAppHandler) selectDomainByRule(ctx context.Context, shortCode string, domains []string, accessRule string) string {
	if accessRule == "random" {
		// 🎲 随机选择
		rand.Seed(time.Now().UnixNano())
		return domains[rand.Intn(len(domains))]
	}
	
	// 📊 顺序选择 - 使用Redis Pipeline批量操作提升性能
	redisKey := "whatsapp:order:" + shortCode
	
	// 使用Pipeline批量执行Redis命令，减少网络往返
	pipe := h.redisClient.Pipeline()
	
	// 原子性递增操作
	incr := pipe.Incr(ctx, redisKey)
	pipe.Expire(ctx, redisKey, 24*time.Hour) // 设置过期时间
	
	// 执行Pipeline
	_, err := pipe.Exec(ctx)
	if err != nil {
		log.Printf("Redis Pipeline执行失败: %v", err)
		// 降级处理：返回第一个域名
		return domains[0]
	}
	
	// 获取递增后的值
	index := int(incr.Val()) % len(domains)
	return domains[index]
}

// generateShortCode 生成6位短码
func (h *WhatsAppHandler) generateShortCode() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	
	for {
		shortCode := make([]byte, 6)
		for i := range shortCode {
			shortCode[i] = charset[rand.Intn(len(charset))]
		}
		
		// 检查短码是否已存在
		var existingService model.WhatsAppService
		err := h.db.Where("short_code = ? AND deleted_at IS NULL", string(shortCode)).First(&existingService).Error
		if err != nil {
			return string(shortCode)
		}
	}
}

// toResponse 转换为响应格式
func (h *WhatsAppHandler) toResponse(service *model.WhatsAppService) *model.WhatsAppServiceResponse {
	return &model.WhatsAppServiceResponse{
		ID:             service.ID,
		ServiceName:    service.ServiceName,
		Description:    service.Description,
		ShortCode:      service.ShortCode,
		RedirectType:   service.RedirectType,
		Domains:        service.Domains,
		LinkStatuses:   service.LinkStatuses,
		LinkRemarks:    service.LinkRemarks,
		LinkGreetings:  service.LinkGreetings,
		AccessRule:     service.AccessRule,
		LockIP:         service.LockIP,
		GlobalGreeting: service.GlobalGreeting,
		GreetingMode:   service.GreetingMode,
		GreetingPool:   service.GreetingPool,
		CurrentGreetingIndex: service.CurrentGreetingIndex,
		Status:         service.Status,
		Sort:           service.Sort,
		CreatedAt:      service.CreatedAt,
		UpdatedAt:      service.UpdatedAt,
	}
}

// getCurrentGreeting 获取当前问候语（支持批量轮询）
func (h *WhatsAppHandler) getCurrentGreeting(service *model.WhatsAppService) string {
	if service.GreetingMode == "batch" && service.GreetingPool != "" {
		greetings := service.GetGreetingPoolList()
		if len(greetings) > 0 {
			// 使用原子操作更新索引，避免并发问题
			ctx := context.Background()
			indexKey := fmt.Sprintf("whatsapp:greeting_index:%s", service.ShortCode)
			
			// 获取当前索引并递增
			currentIndex := h.redisClient.Incr(ctx, indexKey).Val() - 1
			
			// 如果Redis中没有索引，使用数据库中的索引
			if currentIndex < 0 {
				currentIndex = int64(service.CurrentGreetingIndex)
				h.redisClient.Set(ctx, indexKey, currentIndex, 0) // 永不过期
			}
			
			// 轮询选择问候语
			index := int(currentIndex) % len(greetings)
			
			// 异步更新数据库索引（不阻塞当前请求）
			go func() {
				h.whatsappService.UpdateGreetingIndex(service.ID, int(currentIndex+1))
			}()
			
			return greetings[index]
		}
	}
	return service.GlobalGreeting
}
