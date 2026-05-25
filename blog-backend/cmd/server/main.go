package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourname/hoshizora-blog/internal/adapter"
	"github.com/yourname/hoshizora-blog/internal/config"
	"github.com/yourname/hoshizora-blog/internal/handler"
	"github.com/yourname/hoshizora-blog/internal/middleware"
	"github.com/yourname/hoshizora-blog/internal/repository"
	"github.com/yourname/hoshizora-blog/internal/service"
)

func main() {
	cfg := config.Load()
	db := cfg.DB
	r := cfg.Engine
	jwtSecret := cfg.JWTSecret
	cacheStore := cfg.CacheStore
	viewCounter := cfg.ViewCounter

	// Repos
	articleRepo := repository.NewArticleRepo(db)
	catRepo := repository.NewCategoryRepo(db)

	// Services
	artSvc := service.NewArticleService(articleRepo)
	catSvc := service.NewCategoryService(catRepo)
	if cacheStore != nil {
		artSvc.WithCache(cacheStore)
	}
	// SlugGen adapter: auto-generate slug from title on create
	artSvc.WithSlugGen(adapter.NewSlugGen())

	// Handlers
	articleH := handler.NewArticleHandlerWithSvc(artSvc)
	if viewCounter != nil {
		articleH.WithViewCounter(viewCounter)
	}
	commentSvc := service.NewCommentService(repository.NewCommentRepo(db))
	commentH := handler.NewCommentHandlerWithSvc(commentSvc, db)
	if cacheStore != nil {
		commentSvc.WithCache(cacheStore)
	}
	likeSvc := service.NewLikeService(repository.NewLikeRepo(db))
	likeH := handler.NewLikeHandlerWithSvc(likeSvc)

	// Static files
	r.Static("/uploads", "./web/uploads")
	r.StaticFile("/", "./web/dist/index.html")

	// Public API
	v1 := r.Group("/api/v1")
	{
		v1.GET("/articles", articleH.List)
		v1.GET("/articles/:id", articleH.Get)
		v1.GET("/articles/:id/comments", commentH.List)
		v1.POST("/articles/:id/comments", commentH.Create)
		v1.POST("/comments/:id/like", commentH.Like)
		v1.GET("/random-name", handler.RandomName)

		// Stats (db closure)
		v1.GET("/stats", func(c *gin.Context) {
			statsKey := "stats:overview" // matches dashboard cache key for /api/v1/stats
			if cacheStore != nil {
				if v, ok := cacheStore.Get(statsKey); ok {
					c.JSON(200, gin.H{"code": 200, "data": v, "message": "cached"})
					return
				}
			}

			var articleCount, commentCount, totalViews int64
			db.Table("articles").Count(&articleCount)
			db.Table("articles").Select("COALESCE(SUM(view_count),0)").Scan(&totalViews)
			db.Table("comments").Count(&commentCount)
			resp := gin.H{"articles": articleCount, "views": totalViews, "comments": commentCount}
			if cacheStore != nil {
				cacheStore.Set(statsKey, resp, 5*time.Minute)
			}
			c.JSON(200, gin.H{"code": 200, "data": resp, "message": "success"})
		})

		// Categories (public listAll needed by admin frontend)
		v1.GET("/categories", func(c *gin.Context) {
			cats, err := catSvc.List()
			if err != nil {
				c.JSON(500, gin.H{"code": 500, "message": "internal error"})
				return
			}
			c.JSON(200, gin.H{"code": 200, "data": cats, "message": "success"})
		})

		// Logged-in routes
		logged := v1.Group("")
		logged.Use(middleware.JWTAuth(jwtSecret))
		{
			logged.POST("/articles/:id/like", likeH.ToggleLike)
			logged.POST("/articles/:id/bookmark", likeH.ToggleBookmark)
		}

		// Auth routes (register / login)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handler.NewAuthHandler(db, jwtSecret).Register)
			auth.POST("/login", handler.NewAuthHandler(db, jwtSecret).Login)
		}
	}

	// Admin API
	adminH := handler.NewAdminHandlerWithSvc(db, artSvc, catSvc)
	dashH := handler.NewDashboardHandler(db)
	if cacheStore != nil {
		dashH.WithCache(cacheStore)
	}
	mediaH := handler.NewMediaHandler(db)
	settingsH := handler.NewSettingsHandler(db)
	commentAdmH := handler.NewAdminCommentHandler(db)

	admin := r.Group("/api/admin/v1")
	admin.Use(middleware.Recovery())
	{
		admin.GET("/dashboard", dashH.Overview)
		admin.GET("/stats/trend", dashH.Trend)

		// Articles
		artAdmin := admin.Group("/articles")
		artAdmin.Use(middleware.JWTAuth(jwtSecret), middleware.AdminOnly())
		{
			artAdmin.GET("", articleH.List)
			artAdmin.GET("/:id", articleH.Get)
			artAdmin.POST("", articleH.Create)
			artAdmin.PUT("/:id", articleH.Update)
			artAdmin.DELETE("/:id", articleH.Delete)
			artAdmin.POST("/batch-delete", adminH.BatchDeleteArticles)
		}

		// Comments
		cmtAdmin := admin.Group("/comments")
		cmtAdmin.Use(middleware.JWTAuth(jwtSecret), middleware.AdminOnly())
		{
			cmtAdmin.GET("", commentAdmH.ListAdmin)
			cmtAdmin.POST("/:id/approve", commentAdmH.Approve)
			cmtAdmin.POST("/:id/reject", commentAdmH.Reject)
			cmtAdmin.DELETE("/:id", commentAdmH.Delete)
		}

		// Media
		mediaAdmin := admin.Group("/media")
		mediaAdmin.Use(middleware.JWTAuth(jwtSecret), middleware.AdminOnly())
		{
			mediaAdmin.GET("", mediaH.List)
			mediaAdmin.POST("/upload", mediaH.Upload)
			mediaAdmin.DELETE("/:id", mediaH.Delete)
		}

		// Categories
		catAdmin := admin.Group("/categories")
		catAdmin.Use(middleware.JWTAuth(jwtSecret), middleware.AdminOnly())
		{
			catAdmin.GET("", adminH.ListCategories)
			catAdmin.POST("", adminH.CreateCategory)
			catAdmin.PUT("/:id", adminH.UpdateCategory)
			catAdmin.DELETE("/:id", adminH.DeleteCategory)
		}

		// Settings
		settingsAdmin := admin.Group("/settings")
		settingsAdmin.Use(middleware.JWTAuth(jwtSecret), middleware.AdminOnly())
		{
			settingsAdmin.GET("", settingsH.Get)
			settingsAdmin.PUT("", settingsH.Update)
		}

		// Users
		usersAdmin := admin.Group("/users")
		usersAdmin.Use(middleware.JWTAuth(jwtSecret), middleware.AdminOnly())
		{
			usersAdmin.GET("", adminH.ListUsers)
			usersAdmin.PUT("/:id/role", adminH.UpdateUserRole)
			usersAdmin.DELETE("/:id", adminH.DeleteUser)
		}
	}

	log.Printf("Server starting on :%s", cfg.Port)

	// 优雅退出：SIGINT / SIGTERM 时刷盘 ViewCounter 后关闭
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		<-sigCh
		log.Println("Shutting down: flushing view counter...")
		if viewCounter != nil {
			viewCounter.FlushNow()
		}
		if cacheStore != nil {
			cacheStore.FlushAll()
			log.Println("Cache flushed")
		}
		log.Println("Bye")
		os.Exit(0)
	}()

	r.Run(":" + cfg.Port)
}
