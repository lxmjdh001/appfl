package handler

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go7/internal/model"
	"go7/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type TGHandler struct {
	tgService        *service.TGService
	redisClient      *redis.Client
	statsSyncService *service.StatsSyncService
}

func NewTGHandler(db *gorm.DB, rdb *redis.Client) *TGHandler {
	return &TGHandler{
		tgService:        service.NewTGService(db),
		redisClient:      rdb,
		statsSyncService: service.NewStatsSyncService(db, rdb),
	}
}

// getTGServiceFromCache 从Redis缓存获取TG服务配置（高并发优化）
func (h *TGHandler) getTGServiceFromCache(shortCode string) (*model.TGService, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("tg:service:%s", shortCode)
	
	// 尝试从Redis缓存获取
	cachedData, err := h.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		// 缓存命中，解析JSON
		var tgService model.TGService
		if err := json.Unmarshal([]byte(cachedData), &tgService); err == nil {
			return &tgService, nil
		}
	}
	
	// 缓存未命中或解析失败，从数据库获取
	tgService, err := h.tgService.GetTGServiceByShortCode(shortCode)
	if err != nil {
		return nil, err
	}
	
	// 🚀 优化：写入缓存（TTL: 48小时）
	// 48小时过期时间 + 主动更新机制，确保配置长期缓存且实时生效
	serviceJSON, err := json.Marshal(tgService)
	if err == nil {
		h.redisClient.Set(ctx, cacheKey, serviceJSON, 48*time.Hour)
	}
	
	return tgService, nil
}

// invalidateTGServiceCache 清除TG服务缓存
func (h *TGHandler) invalidateTGServiceCache(shortCode string) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("tg:service:%s", shortCode)
	h.redisClient.Del(ctx, cacheKey)
}

// trackUniqueVisitor 记录独立访客（使用HyperLogLog高效统计UV）
// 🔥 修改：同时记录服务级别和链接级别的UV/PV，并记录IP信息
func (h *TGHandler) trackUniqueVisitor(ctx context.Context, shortCode string, targetDomain string, ip string) {
	// 🚀 高并发优化：使用Redis HyperLogLog统计UV
	// HyperLogLog优势：内存占用极小（12KB可统计数百万UV），误差率0.81%
	
	today := time.Now().Format("2006-01-02")
	
	// 🔥 1. 记录服务级别的UV/PV/IP（用于列表页面显示）
	serviceUVKey := fmt.Sprintf("tg:uv:%s:%s", shortCode, today)
	servicePVKey := fmt.Sprintf("tg:pv:%s:%s", shortCode, today)
	serviceIPKey := fmt.Sprintf("tg:ips:%s:%s", shortCode, today)
	
	h.redisClient.PFAdd(ctx, serviceUVKey, ip)
	h.redisClient.Incr(ctx, servicePVKey)
	h.redisClient.SAdd(ctx, serviceIPKey, ip) // 记录IP到Set
	h.redisClient.Expire(ctx, serviceUVKey, 7*24*time.Hour) // 保留7天
	h.redisClient.Expire(ctx, servicePVKey, 7*24*time.Hour) // 保留7天
	h.redisClient.Expire(ctx, serviceIPKey, 7*24*time.Hour) // 保留7天
	
	// 🔥 2. 记录具体链接级别的UV/PV（用于分流数据详情）
	// 对domain做简单hash，避免URL中的特殊字符影响Redis Key
	domainHash := fmt.Sprintf("%x", md5.Sum([]byte(targetDomain)))[:8]
	
	linkUVKey := fmt.Sprintf("tg:link:uv:%s:%s:%s", shortCode, domainHash, today)
	linkPVKey := fmt.Sprintf("tg:link:pv:%s:%s:%s", shortCode, domainHash, today)
	linkIPKey := fmt.Sprintf("tg:link:ips:%s:%s:%s", shortCode, domainHash, today)
	
	h.redisClient.PFAdd(ctx, linkUVKey, ip)
	h.redisClient.Incr(ctx, linkPVKey)
	h.redisClient.SAdd(ctx, linkIPKey, ip) // 记录IP到Set
	h.redisClient.Expire(ctx, linkUVKey, 7*24*time.Hour) // 保留7天
	h.redisClient.Expire(ctx, linkPVKey, 7*24*time.Hour) // 保留7天
	h.redisClient.Expire(ctx, linkIPKey, 7*24*time.Hour) // 保留7天
}

// selectDomainByRule 根据访问规则选择域名（高并发优化）
func (h *TGHandler) selectDomainByRule(ctx context.Context, shortCode string, domains []string, accessRule string) string {
	if accessRule == "random" {
		// 🎲 随机选择
		rand.Seed(time.Now().UnixNano())
		return domains[rand.Intn(len(domains))]
	}
	
	// 📊 顺序选择 - 使用Redis Pipeline批量操作提升性能
	redisKey := "tg:order:" + shortCode
	
	// 使用Pipeline批量执行Redis命令，减少网络往返
	pipe := h.redisClient.Pipeline()
	
	// 批量执行：获取计数 + 增加计数 + 设置过期时间
	getCmd := pipe.Get(ctx, redisKey)
	pipe.Incr(ctx, redisKey)
	pipe.Expire(ctx, redisKey, 24*time.Hour)
	
	// 执行Pipeline
	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		// Redis错误时降级为随机选择
		rand.Seed(time.Now().UnixNano())
		return domains[rand.Intn(len(domains))]
	}
	
	// 获取当前计数（如果key不存在，getCmd.Err()会是redis.Nil，currentCount为0）
	currentCount := 0
	if getCmd.Err() == nil {
		currentCount, _ = getCmd.Int()
	}
	
	// 使用访问计数取模选择域名
	index := currentCount % len(domains)
	return domains[index]
}

// CreateTGService 创建TG服务
// @Summary 创建TG服务
// @Description 创建新的TG服务
// @Tags TG服务管理
// @Accept json
// @Produce json
// @Param request body model.TGServiceCreateRequest true "创建请求"
// @Success 200 {object} map[string]interface{} "成功响应"
// @Failure 400 {object} map[string]interface{} "请求错误"
// @Failure 500 {object} map[string]interface{} "服务器错误"
// @Router /api/v1/tg [post]
func (h *TGHandler) CreateTGService(c *gin.Context) {
	var req model.TGServiceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	tgService, err := h.tgService.CreateTGService(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	// 🚀 优化：创建服务后立即缓存到Redis（48小时）
	h.getTGServiceFromCache(tgService.ShortCode)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    tgService,
	})
}

// GetTGServiceByID 根据ID获取TG服务
// @Summary 根据ID获取TG服务
// @Description 根据ID获取TG服务详情
// @Tags TG服务管理
// @Accept json
// @Produce json
// @Param id path int true "服务ID"
// @Success 200 {object} map[string]interface{} "成功响应"
// @Failure 400 {object} map[string]interface{} "请求错误"
// @Failure 404 {object} map[string]interface{} "服务不存在"
// @Router /api/v1/tg/{id} [get]
func (h *TGHandler) GetTGServiceByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的服务ID",
		})
		return
	}

	tgService, err := h.tgService.GetTGServiceByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    tgService,
	})
}

// UpdateTGService 更新TG服务
// @Summary 更新TG服务
// @Description 更新TG服务信息
// @Tags TG服务管理
// @Accept json
// @Produce json
// @Param id path int true "服务ID"
// @Param request body model.TGServiceUpdateRequest true "更新请求"
// @Success 200 {object} map[string]interface{} "成功响应"
// @Failure 400 {object} map[string]interface{} "请求错误"
// @Failure 404 {object} map[string]interface{} "服务不存在"
// @Router /api/v1/tg/{id} [put]
func (h *TGHandler) UpdateTGService(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的服务ID",
		})
		return
	}

	var req model.TGServiceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	tgService, err := h.tgService.UpdateTGService(uint(id), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	// 🚀 优化：更新服务后主动刷新缓存（立即生效）
	// 先删除旧缓存，再写入新配置，确保配置实时更新
	h.invalidateTGServiceCache(tgService.ShortCode)
	h.getTGServiceFromCache(tgService.ShortCode)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    tgService,
	})
}

// DeleteTGService 删除TG服务
// @Summary 删除TG服务
// @Description 删除TG服务
// @Tags TG服务管理
// @Accept json
// @Produce json
// @Param id path int true "服务ID"
// @Success 200 {object} map[string]interface{} "成功响应"
// @Failure 400 {object} map[string]interface{} "请求错误"
// @Failure 404 {object} map[string]interface{} "服务不存在"
// @Router /api/v1/tg/{id} [delete]
func (h *TGHandler) DeleteTGService(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的服务ID",
		})
		return
	}

	// 删除前先获取短码，用于清除缓存
	tgService, err := h.tgService.GetTGServiceByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "服务不存在",
		})
		return
	}

	if err := h.tgService.DeleteTGService(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err.Error(),
		})
		return
	}

	// 🚀 优化：删除服务后立即清除缓存
	h.invalidateTGServiceCache(tgService.ShortCode)

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

// GetTGServices 获取所有TG服务
// @Summary 获取所有TG服务
// @Description 获取所有TG服务列表
// @Tags TG服务管理
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "成功响应"
// @Failure 500 {object} map[string]interface{} "服务器错误"
// @Router /api/v1/tg [get]
func (h *TGHandler) GetTGServices(c *gin.Context) {
	tgServices, err := h.tgService.GetTGServices()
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
		"data":    tgServices,
	})
}

// GetTGStats 获取TG服务统计数据
// @Summary 获取TG服务统计数据
// @Description 获取指定TG服务的UV/PV统计数据
// @Tags TG服务管理
// @Accept json
// @Produce json
// @Param id path int true "服务ID"
// @Param days query int false "统计天数，默认7天"
// @Success 200 {object} map[string]interface{} "成功响应"
// @Failure 400 {object} map[string]interface{} "请求错误"
// @Router /api/v1/tg/{id}/stats [get]
func (h *TGHandler) GetTGStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的服务ID",
		})
		return
	}

	// 获取统计天数参数（默认7天）
	daysStr := c.DefaultQuery("days", "7")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days < 1 || days > 30 {
		days = 7
	}

	// 获取服务信息
	tgService, err := h.tgService.GetTGServiceByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "服务不存在",
		})
		return
	}

	// 📊 从Redis获取UV/PV统计数据
	ctx := context.Background()
	stats := make([]map[string]interface{}, 0)
	
	var totalUV int64 = 0
	var totalPV int64 = 0
	
	// 查询最近N天的数据
	for i := 0; i < days; i++ {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		
		// 获取UV（HyperLogLog）
		uvKey := fmt.Sprintf("tg:uv:%s:%s", tgService.ShortCode, date)
		uv := h.redisClient.PFCount(ctx, uvKey).Val()
		
		// 获取PV（计数器）
		pvKey := fmt.Sprintf("tg:pv:%s:%s", tgService.ShortCode, date)
		pv, _ := h.redisClient.Get(ctx, pvKey).Int64()
		
		totalUV += uv
		totalPV += pv
		
		stats = append(stats, map[string]interface{}{
			"date": date,
			"uv":   uv,
			"pv":   pv,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data": gin.H{
			"serviceId":   id,
			"serviceName": tgService.Name,
			"shortCode":   tgService.ShortCode,
			"totalUV":     totalUV,
			"totalPV":     totalPV,
			"days":        days,
			"stats":       stats,
		},
	})
}

// GetTGTrafficData 获取单个服务的分流详细数据(按客服链接维度)
func (h *TGHandler) GetTGTrafficData(c *gin.Context) {
	ctx := context.Background()
	
	// 获取服务ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	
	// 直接查询数据库获取完整的service model
	var service model.TGService
	if err := h.tgService.GetDB().First(&service, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "服务不存在"})
		return
	}

	var linkDetails []model.TGLinkDetail

	// 获取域名列表
	domainList := service.GetDomainList()
	
	// 解析link statuses和remarks
	var linkStatuses map[string]bool
	var linkRemarks map[string]string
	
	if service.LinkStatuses != "" {
		json.Unmarshal([]byte(service.LinkStatuses), &linkStatuses)
	}
	if service.LinkRemarks != "" {
		json.Unmarshal([]byte(service.LinkRemarks), &linkRemarks)
	}
	
	// 🔥 计算总PV用于占比统计
	var totalPV int64 = 0
	today := time.Now().Format("2006-01-02")
	
	// 先统计总PV
	for _, domain := range domainList {
		domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
		pvKey := fmt.Sprintf("tg:link:pv:%s:%s:%s", service.ShortCode, domainHash, today)
		pv, _ := h.redisClient.Get(ctx, pvKey).Int64()
		totalPV += pv
	}
	
	// 为每个域名创建一条记录
	for _, domain := range domainList {
		status := true // 默认启用
		if linkStatuses != nil {
			if s, ok := linkStatuses[domain]; ok {
				status = s
			}
		}
		
		remark := ""
		if linkRemarks != nil {
			if r, ok := linkRemarks[domain]; ok {
				remark = r
			}
		}
		
		// 🔥 从Redis读取该链接的UV/PV
		domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
		
		uvKey := fmt.Sprintf("tg:link:uv:%s:%s:%s", service.ShortCode, domainHash, today)
		linkUV := h.redisClient.PFCount(ctx, uvKey).Val()
		
		pvKey := fmt.Sprintf("tg:link:pv:%s:%s:%s", service.ShortCode, domainHash, today)
		linkPV, _ := h.redisClient.Get(ctx, pvKey).Int64()
		
		// 计算该链接的PV占比
		var percentage float64 = 0
		if totalPV > 0 {
			percentage = (float64(linkPV) / float64(totalPV)) * 100.0
		}
		
		linkDetails = append(linkDetails, model.TGLinkDetail{
			ServiceID:   service.ID,
			ServiceName: service.Name,
			ShortCode:   service.ShortCode,
			URL:         domain,
			Remark:      remark,
			Status:      status,
			UV:          linkUV,       // 🔥 每个链接单独的UV
			PV:          linkPV,       // 🔥 每个链接单独的PV
			Percentage:  percentage,   // 🔥 根据PV计算实际占比
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    linkDetails,
	})
}

// UpdateTGLinkStatus 更新单个链接状态或备注
func (h *TGHandler) UpdateTGLinkStatus(c *gin.Context) {
	var req struct {
		ServiceID uint   `json:"serviceId" binding:"required"`
		URL       string `json:"url" binding:"required"`
		Status    *bool  `json:"status"`
		Remark    *string `json:"remark"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	
	// 直接查询数据库获取完整的service model
	var service model.TGService
	if err := h.tgService.GetDB().First(&service, req.ServiceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "服务不存在"})
		return
	}
	
	// 解析现有的statuses和remarks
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
	
	// 更新
	if req.Status != nil {
		linkStatuses[req.URL] = *req.Status
	}
	if req.Remark != nil {
		linkRemarks[req.URL] = *req.Remark
	}
	
	// 序列化回JSON
	statusesJSON, _ := json.Marshal(linkStatuses)
	remarksJSON, _ := json.Marshal(linkRemarks)
	
	// 更新数据库
	updateReq := &model.TGServiceUpdateRequest{
		Name:         service.Name,
		LinkStatuses: linkStatuses,
		LinkRemarks:  linkRemarks,
	}
	
	// 更新数据库
	if err := h.tgService.UpdateTGLinkMeta(req.ServiceID, string(statusesJSON), string(remarksJSON)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新失败"})
		return
	}
	
	// 🚀 关键优化：清除旧缓存并立即刷新（确保分流逻辑使用最新配置）
	h.invalidateTGServiceCache(service.ShortCode)
	h.getTGServiceFromCache(service.ShortCode) // 立即重新缓存最新配置
	
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": updateReq})
}

// UpdateTGLinkContent 更新 TG 链接内容（编辑链接或用户名）
func (h *TGHandler) UpdateTGLinkContent(c *gin.Context) {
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
	service, err := h.tgService.GetTGServiceByID(req.ServiceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "服务不存在"})
		return
	}

	// 验证新URL格式
	if err := h.tgService.ValidateSingleDomain(req.NewURL, service.RedirectType); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// 更新服务中的域名列表（同时更新linkStatuses和linkRemarks的key）
	updatedService, err := h.tgService.UpdateServiceDomainWithMeta(req.ServiceID, req.OldURL, req.NewURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "更新失败"})
		return
	}

	// 🚀 关键优化：清除Redis缓存（确保分流逻辑使用最新配置）
	// 1. 清除服务级别的缓存
	h.invalidateTGServiceCache(updatedService.ShortCode)
	
	// 2. 立即重新缓存最新配置
	h.getTGServiceFromCache(updatedService.ShortCode)
	
	// 3. 清除IP锁定缓存中的旧URL
	ctx := context.Background()
	pattern := fmt.Sprintf("tg:ip_lock:%s:*", updatedService.ShortCode)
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

// ResetTGStats 重置TG服务的UV/PV统计数据
func (h *TGHandler) ResetTGStats(c *gin.Context) {
	ctx := context.Background()
	
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	
	// 查询服务信息
	var service model.TGService
	if err := h.tgService.GetDB().First(&service, uint(id)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "服务不存在"})
		return
	}
	
	// 获取所有客服链接
	domainList := service.GetDomainList()
	today := time.Now().Format("2006-01-02")
	
	// 🔥 清除服务级别的UV/PV/IP数据
	var keysToDelete []string
	
	// 1. 清除服务级别的统计数据（用于列表页面显示）
	serviceUVKey := fmt.Sprintf("tg:uv:%s:%s", service.ShortCode, today)
	servicePVKey := fmt.Sprintf("tg:pv:%s:%s", service.ShortCode, today)
	serviceIPKey := fmt.Sprintf("tg:ips:%s:%s", service.ShortCode, today)
	keysToDelete = append(keysToDelete, serviceUVKey, servicePVKey, serviceIPKey)
	
	// 2. 清除所有链接级别的UV/PV/IP数据（用于分流数据详情）
	for _, domain := range domainList {
		domainHash := fmt.Sprintf("%x", md5.Sum([]byte(domain)))[:8]
		
		// 链接级别的UV/PV/IP keys
		linkUVKey := fmt.Sprintf("tg:link:uv:%s:%s:%s", service.ShortCode, domainHash, today)
		linkPVKey := fmt.Sprintf("tg:link:pv:%s:%s:%s", service.ShortCode, domainHash, today)
		linkIPKey := fmt.Sprintf("tg:link:ips:%s:%s:%s", service.ShortCode, domainHash, today)
		keysToDelete = append(keysToDelete, linkUVKey, linkPVKey, linkIPKey)
	}
	
	// 批量删除Redis keys
	if len(keysToDelete) > 0 {
		h.redisClient.Del(ctx, keysToDelete...)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "统计数据已重置(包括列表页面的每日UV)",
		"data": map[string]interface{}{
			"deletedKeys": len(keysToDelete),
			"resetItems":  []string{"列表页面每日UV", "分流数据UV/PV"},
		},
	})
}

// RedirectByShortCode 短链跳转
// @Summary 短链跳转
// @Description 通过短码跳转到对应的TG域名
// @Tags TG短链
// @Param shortCode path string true "短码"
// @Success 302 {string} string "重定向"
// @Failure 404 {object} map[string]interface{} "未找到"
// @Router /{shortCode} [get]
func (h *TGHandler) RedirectByShortCode(c *gin.Context) {
	shortCode := c.Param("shortCode")
	
	// 验证短码格式（6位大小写字母+数字）
	if len(shortCode) != 6 {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "短链接不存在",
		})
		return
	}
	
	// 🚀 优化1：优先从Redis缓存获取服务配置（避免数据库查询）
	tgService, err := h.getTGServiceFromCache(shortCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "短链接不存在或已禁用",
		})
		return
	}
	
	// 获取域名列表
	domainList := strings.Split(tgService.Domains, ",")
	if len(domainList) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "服务配置错误：无可用域名",
		})
		return
	}
	
	// 清理域名（去除空格）
	var cleanDomains []string
	for _, domain := range domainList {
		domain = strings.TrimSpace(domain)
		if domain != "" {
			cleanDomains = append(cleanDomains, domain)
		}
	}
	
	if len(cleanDomains) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "服务配置错误：无可用域名",
		})
		return
	}
	
	// 🔥 过滤禁用的链接（从LinkStatuses JSON中读取）
	var linkStatuses map[string]bool
	if tgService.LinkStatuses != "" {
		json.Unmarshal([]byte(tgService.LinkStatuses), &linkStatuses)
	}
	
	// 只保留启用的链接
	var enabledDomains []string
	for _, domain := range cleanDomains {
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
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "服务配置错误：所有链接均已禁用",
		})
		return
	}
	
	// 使用启用的链接进行分流
	cleanDomains = enabledDomains
	
	// 🚀 优化3：根据IP锁定和访问规则选择域名
	var targetDomain string
	clientIP := c.ClientIP()
	
	// 🔥 IP格式统一处理：确保IPv4和IPv6都能正确获取
	// 1. IPv4地址：192.168.1.100 → 保持原样
	// 2. IPv6地址：2001:db8::1 → 保持原样
	// 3. IPv4-mapped IPv6：::ffff:192.168.1.100 → 保持原样
	// 4. IPv6回环地址：::1 → 转换为::ffff:127.0.0.1（与Kakao保持一致）
	if clientIP == "::1" {
		clientIP = "::ffff:127.0.0.1"
	}
	
	ctx := context.Background()
	
	// 🔒 IP锁定功能：确保同一个IP始终访问同一个客服链接
	if tgService.LockIP {
		// Redis key: "tg:ip_lock:{shortCode}:{ip}"
		ipLockKey := fmt.Sprintf("tg:ip_lock:%s:%s", shortCode, clientIP)
		
		// 尝试从Redis获取该IP已绑定的域名
		cachedDomain, err := h.redisClient.Get(ctx, ipLockKey).Result()
		if err == nil && cachedDomain != "" {
			// 检查缓存的域名是否还在启用列表中
			isValidDomain := false
			for _, domain := range cleanDomains {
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
				targetDomain = h.selectDomainByRule(ctx, shortCode, cleanDomains, tgService.AccessRule)
				h.redisClient.Set(ctx, ipLockKey, targetDomain, 48*time.Hour)
			}
		} else {
			// 🆕 首次访问：根据访问规则分配域名
			targetDomain = h.selectDomainByRule(ctx, shortCode, cleanDomains, tgService.AccessRule)
			
			// 🚀 高并发优化：将IP与域名绑定，缓存到Redis（TTL: 48小时）
			// 48小时内同一IP访问都会跳转到相同的客服链接
			h.redisClient.Set(ctx, ipLockKey, targetDomain, 48*time.Hour)
		}
	} else {
		// 未启用IP锁定：每次都按规则选择域名
		targetDomain = h.selectDomainByRule(ctx, shortCode, cleanDomains, tgService.AccessRule)
	}
	
	// 📊 UV/PV统计：记录每个具体客服链接的独立访客
	h.trackUniqueVisitor(ctx, shortCode, targetDomain, clientIP)
	
	// 🔥 根据跳转类型决定跳转方式
	var redirectURL string
	if tgService.RedirectType == "username" {
		// Telegram 用户名模式：拼凑 Telegram URL
		// Telegram URL 格式：https://t.me/{username}
		redirectURL = fmt.Sprintf("https://t.me/%s", targetDomain)
	} else {
		// Link 模式：直接跳转到链接
		redirectURL = targetDomain
	}
	
	// 302重定向
	c.Redirect(http.StatusFound, redirectURL)
}

// ManualSyncStats 手动同步统计数据到数据库
func (h *TGHandler) ManualSyncStats(c *gin.Context) {
	// 同步昨天的数据
	if err := h.statsSyncService.SyncStatsToDatabase(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "同步统计数据失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "统计数据同步成功",
		"data": gin.H{
			"syncTime": time.Now().Format("2006-01-02 15:04:05"),
		},
	})
}

// GetHistoricalStats 获取历史统计数据(按需同步)
func (h *TGHandler) GetHistoricalStats(c *gin.Context) {
	serviceIDStr := c.Param("id")
	serviceID, err := strconv.ParseUint(serviceIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	// 获取查询参数
	daysStr := c.DefaultQuery("days", "7") // 默认查询最近7天
	days, err := strconv.Atoi(daysStr)
	if err != nil || days < 1 || days > 30 {
		days = 7 // 限制最多查询30天
	}

	// 🚀 按需同步：先将Redis数据同步到MySQL(包括今天的数据)
	if err := h.statsSyncService.SyncSingleServiceStatsByType(uint(serviceID), days, "tg"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "同步统计数据失败",
			"error":   err.Error(),
		})
		return
	}

	// 查询日期范围
	startDate := time.Now().AddDate(0, 0, -(days-1)).Format("2006-01-02")
	endDate := time.Now().Format("2006-01-02")

	// 获取历史统计数据(从MySQL)
	statsInterface, err := h.statsSyncService.GetStatsFromDatabaseByType(uint(serviceID), startDate, endDate, "tg")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取历史统计数据失败",
			"error":   err.Error(),
		})
		return
	}

	stats := statsInterface.([]model.TGStats)
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data": gin.H{
			"stats":     stats,
			"startDate": startDate,
			"endDate":   endDate,
			"days":      days,
			"total":     len(stats),
		},
	})
}



