package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"go7/internal/api"
	"go7/internal/middleware"
	"go7/internal/model"
	"go7/internal/pkg/cache"
	"go7/internal/pkg/database"
	"go7/config"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化数据库
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 数据库迁移
	if err := db.AutoMigrate(&model.Menu{}, &model.KakaoService{}, &model.KakaoStats{}, &model.WhatsAppService{}, &model.WhatsAppStats{}, &model.LineService{}, &model.LineStats{}, &model.TGService{}, &model.TGStats{}, &model.User{}, &model.SiteConfig{}); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	log.Println("✅ 数据库迁移完成")

	// 初始化 Redis
	rdb, err := cache.InitRedis(cfg)
	if err != nil {
		log.Fatalf("初始化 Redis 失败: %v", err)
	}

	// 设置 Gin 模式
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	r := gin.New()

	// 🔧 配置信任的代理（用于正确获取客户端IP）
	// 在开发环境信任本地代理，生产环境需要配置具体的代理服务器IP
	if cfg.Server.Mode == "debug" {
		// 开发环境：信任所有代理，确保能正确获取客户端IP
		r.SetTrustedProxies([]string{"0.0.0.0/0", "::/0"})
	} else {
		// 生产环境建议配置具体的代理服务器IP
		// r.SetTrustedProxies([]string{"your-proxy-ip"})
		r.SetTrustedProxies(nil) // 生产环境不信任任何代理，或配置具体的代理IP
	}

	// 使用中间件
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.RateLimit())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"message": "Go7 API Server is running",
		})
	})

	// 注册 API 路由
	api.RegisterRoutes(r, db, rdb)

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("🚀 服务器启动在 %s", addr)
	log.Printf("📝 运行模式: %s", cfg.Server.Mode)
	
	if err := r.Run(addr); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}

