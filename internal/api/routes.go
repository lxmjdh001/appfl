package api

import (
	"go7/internal/handler"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// RegisterRoutes 注册所有 API 路由
func RegisterRoutes(r *gin.Engine, db *gorm.DB, rdb *redis.Client) {
	// 初始化处理器
	menuHandler := handler.NewMenuHandler(db)
	kakaoHandler := handler.NewKakaoHandler(db, rdb)
	whatsappHandler := handler.NewWhatsAppHandler(db, rdb)
	lineHandler := handler.NewLineHandler(db, rdb)
	tgHandler := handler.NewTGHandler(db, rdb)
	userHandler := handler.NewUserHandler(db)
	siteConfigHandler := handler.NewSiteConfigHandler(db)

	// 用户相关（不需要认证）
	r.GET("/api/currentUser", userHandler.GetCurrentUser)

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// 认证相关
		auth := v1.Group("/auth")
		{
			auth.POST("/login", userHandler.Login)
			auth.POST("/register", userHandler.Register)
			auth.POST("/logout", userHandler.Logout)
			auth.POST("/google/login", userHandler.GoogleLogin) // Google登录
		}

		// 菜单管理
		menus := v1.Group("/menus")
		{
			menus.GET("", menuHandler.GetMenus)
			menus.POST("", menuHandler.CreateMenu)
			menus.GET("/:id", menuHandler.GetMenuByID)
			menus.PUT("/:id", menuHandler.UpdateMenu)
			menus.DELETE("/:id", menuHandler.DeleteMenu)
		}

		// Kakao服务管理
		kakao := v1.Group("/kakao")
		{
			kakao.GET("", kakaoHandler.GetKakaoServices)
			kakao.POST("", kakaoHandler.CreateKakaoService)
			kakao.GET("/:id", kakaoHandler.GetKakaoServiceByID)
			kakao.PUT("/:id", kakaoHandler.UpdateKakaoService)
			kakao.DELETE("/:id", kakaoHandler.DeleteKakaoService)
			kakao.GET("/:id/stats", kakaoHandler.GetKakaoStats)
			kakao.GET("/:id/traffic-data", kakaoHandler.GetKakaoTrafficData) // 单个服务的分流数据统计
			kakao.PUT("/link/update", kakaoHandler.UpdateKakaoLinkStatus) // 更新单个链接状态/备注
			kakao.PUT("/link/edit", kakaoHandler.UpdateKakaoLinkContent) // 编辑单个链接内容
			kakao.POST("/:id/reset-stats", kakaoHandler.ResetKakaoStats) // 重置统计数据
			kakao.GET("/:id/historical-stats", kakaoHandler.GetHistoricalStats) // 获取历史统计数据
			kakao.POST("/sync-stats", kakaoHandler.ManualSyncStats) // 手动同步统计数据
		}

		// WhatsApp服务管理
		whatsapp := v1.Group("/whatsapp")
		{
			whatsapp.GET("", whatsappHandler.GetWhatsAppServices)
			whatsapp.POST("", whatsappHandler.CreateWhatsAppService)
			whatsapp.GET("/:id", whatsappHandler.GetWhatsAppServiceByID)
			whatsapp.PUT("/:id", whatsappHandler.UpdateWhatsAppService)
			whatsapp.DELETE("/:id", whatsappHandler.DeleteWhatsAppService)
			whatsapp.GET("/:id/stats", whatsappHandler.GetWhatsAppStats)
			whatsapp.GET("/:id/traffic-data", whatsappHandler.GetWhatsAppTrafficData) // 单个服务的分流数据统计
			whatsapp.PUT("/link/update", whatsappHandler.UpdateWhatsAppLinkStatus) // 更新单个链接状态/备注
			whatsapp.PUT("/link/edit", whatsappHandler.UpdateWhatsAppLinkContent) // 编辑单个链接内容
			whatsapp.POST("/:id/reset-stats", whatsappHandler.ResetWhatsAppStats) // 重置统计数据
			whatsapp.GET("/:id/historical-stats", whatsappHandler.GetHistoricalStats) // 获取历史统计数据
			whatsapp.POST("/sync-stats", whatsappHandler.ManualSyncStats) // 手动同步统计数据
		}

		// Line服务管理
		line := v1.Group("/line")
		{
			line.GET("", lineHandler.GetLineServices)
			line.POST("", lineHandler.CreateLineService)
			line.GET("/:id", lineHandler.GetLineServiceByID)
			line.PUT("/:id", lineHandler.UpdateLineService)
			line.DELETE("/:id", lineHandler.DeleteLineService)
			line.GET("/:id/stats", lineHandler.GetLineStats)
			line.GET("/:id/traffic-data", lineHandler.GetLineTrafficData) // 单个服务的分流数据统计
			line.PUT("/link/update", lineHandler.UpdateLineLinkStatus) // 更新单个链接状态/备注
			line.PUT("/link/edit", lineHandler.UpdateLineLinkContent) // 编辑单个链接内容
			line.POST("/:id/reset-stats", lineHandler.ResetLineStats) // 重置统计数据
			line.GET("/:id/historical-stats", lineHandler.GetHistoricalStats) // 获取历史统计数据
			line.POST("/sync-stats", lineHandler.ManualSyncStats) // 手动同步统计数据
		}

		// TG服务管理
		tg := v1.Group("/tg")
		{
			tg.GET("", tgHandler.GetTGServices)
			tg.POST("", tgHandler.CreateTGService)
			tg.GET("/:id", tgHandler.GetTGServiceByID)
			tg.PUT("/:id", tgHandler.UpdateTGService)
			tg.DELETE("/:id", tgHandler.DeleteTGService)
			tg.GET("/:id/stats", tgHandler.GetTGStats)
			tg.GET("/:id/traffic-data", tgHandler.GetTGTrafficData) // 单个服务的分流数据统计
			tg.PUT("/link/update", tgHandler.UpdateTGLinkStatus) // 更新单个链接状态/备注
			tg.PUT("/link/edit", tgHandler.UpdateTGLinkContent) // 编辑单个链接内容
			tg.POST("/:id/reset-stats", tgHandler.ResetTGStats) // 重置统计数据
			tg.GET("/:id/historical-stats", tgHandler.GetHistoricalStats) // 获取历史统计数据
			tg.POST("/sync-stats", tgHandler.ManualSyncStats) // 手动同步统计数据
		}

		// 会员相关
		member := v1.Group("/member")
		{
			member.GET("/profile", GetProfileHandler)
			member.PUT("/profile", UpdateProfileHandler)
		}

		// 斗篷系统
		cloak := v1.Group("/cloak")
		{
			cloak.GET("/list", CloakListHandler)
			cloak.POST("/create", CloakCreateHandler)
			cloak.GET("/:id", CloakDetailHandler)
			cloak.PUT("/:id", CloakUpdateHandler)
			cloak.DELETE("/:id", CloakDeleteHandler)
		}

		// 落地页系统
		landing := v1.Group("/landing")
		{
			landing.GET("/list", LandingListHandler)
			landing.POST("/create", LandingCreateHandler)
			landing.GET("/:id", LandingDetailHandler)
			landing.PUT("/:id", LandingUpdateHandler)
			landing.DELETE("/:id", LandingDeleteHandler)
		}

		// 海外分流系统
		distribute := v1.Group("/distribute")
		{
			distribute.GET("/telegram/list", TelegramListHandler)
			distribute.GET("/whatsapp/list", WhatsAppListHandler)
			distribute.GET("/kakao/list", KakaoListHandler)
			distribute.GET("/line/list", LineListHandler)
		}

		// 回传系统
		tracking := v1.Group("/tracking")
		{
			tracking.GET("/tiktok/list", TikTokTrackingListHandler)
			tracking.GET("/facebook/list", FacebookTrackingListHandler)
		}

		// 统计数据
		stats := v1.Group("/stats")
		{
			stats.GET("/dashboard", DashboardStatsHandler)
			stats.GET("/cloak/:id", CloakStatsHandler)
			stats.GET("/landing/:id", LandingStatsHandler)
		}

		// 网站配置
		v1.GET("/site-config", siteConfigHandler.GetSiteConfig)
		v1.PUT("/site-config", siteConfigHandler.UpdateSiteConfig)
	}
	
	// 短链跳转
	// 格式：/s/短码（6位大小写字母+数字组合）- Kakao
	r.GET("/s/:shortCode", kakaoHandler.RedirectByShortCode)
	
	// WhatsApp 短链跳转
	// 格式：/w/短码（6位大小写字母+数字组合）- WhatsApp
	r.GET("/w/:shortCode", whatsappHandler.RedirectByShortCode)
	
	// Line 短链跳转
	// 格式：/l/短码（6位大小写字母+数字组合）- Line
	r.GET("/l/:shortCode", lineHandler.RedirectByShortCode)
	
	// TG 短链跳转
	// 格式：/t/短码（6位大小写字母+数字组合）- Telegram
	r.GET("/t/:shortCode", tgHandler.RedirectByShortCode)
}

// 临时处理器（示例）
func LoginHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "登录接口"})
}

func RegisterHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "注册接口"})
}

func LogoutHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "登出接口"})
}

func GetProfileHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "获取个人信息"})
}

func UpdateProfileHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "更新个人信息"})
}

func CloakListHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "斗篷列表"})
}

func CloakCreateHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "创建斗篷"})
}

func CloakDetailHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "斗篷详情"})
}

func CloakUpdateHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "更新斗篷"})
}

func CloakDeleteHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "删除斗篷"})
}

func LandingListHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "落地页列表"})
}

func LandingCreateHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "创建落地页"})
}

func LandingDetailHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "落地页详情"})
}

func LandingUpdateHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "更新落地页"})
}

func LandingDeleteHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "删除落地页"})
}

func TelegramListHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Telegram 分流列表"})
}

func WhatsAppListHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "WhatsApp 分流列表"})
}

func KakaoListHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Kakao 分流列表"})
}

func LineListHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Line 分流列表"})
}

func TikTokTrackingListHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "TikTok 回传列表"})
}

func FacebookTrackingListHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Facebook 回传列表"})
}

func DashboardStatsHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "仪表盘统计"})
}

func CloakStatsHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "斗篷统计"})
}

func LandingStatsHandler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "落地页统计"})
}

