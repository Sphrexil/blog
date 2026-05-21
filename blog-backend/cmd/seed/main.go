package main

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"

	"github.com/yourname/hoshizora-blog/internal/model"
)

// ── minimal DB init (reuses .env + godotenv, no Gin engine) ──

func main() {
	_ = godotenv.Load()

	dbPath := getEnv("DB_PATH", "./data/blog.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to connect database: %v\n", err)
		os.Exit(1)
	}

	// AutoMigrate (idempotent — only creates missing tables/columns)
	if err := db.AutoMigrate(
		&model.Article{},
		&model.Comment{},
		&model.User{},
		&model.Like{},
		&model.Bookmark{},
		&model.Media{},
		&model.Setting{},
		&model.Category{},
	); err != nil {
		fmt.Fprintf(os.Stderr, "auto-migrate failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ Database migrated")

	// ── 1. 确保 settings 单行存在 ──
	var cnt int64
	db.Table("settings").Count(&cnt)
	if cnt == 0 {
		db.Exec(`
			INSERT INTO settings (id, site_name, site_desc, danmaku_enabled, kanban_enabled, comment_review)
			SELECT 1, '星光夢幻ノ手帳', '', 0, 1, 1
			WHERE NOT EXISTS (SELECT 1 FROM settings WHERE id = 1)`)
		fmt.Println("✅ Default settings row inserted")
	}

	// ── 2. 确保至少一个管理员用户存在 ──
	var adminUserCount int64
	db.Model(&model.User{}).Count(&adminUserCount)

	hashed, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)

	if adminUserCount == 0 {
		now := time.Now()
		admin := &model.User{
			Username:  "admin",
			Email:     "admin@blog.com",
			Password:  string(hashed),
			AvatarURL: "",
			IsAdmin:   true,
			CreatedAt: now,
		}
		if err := db.Create(admin).Error; err != nil {
			fmt.Fprintf(os.Stderr, "create admin user failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Admin user created: admin / admin123")
	} else {
		// 用已知密码哈希更新 admin 用户（保证可以登录）
		adminUsername := getEnv("SEED_ADMIN_USER", "admin")
		if err := db.Model(&model.User{}).
			Where("username = ?", adminUsername).
			Update("password", string(hashed)).Error; err != nil {
			fmt.Fprintf(os.Stderr, "update admin password failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Admin user password reset: %s / admin123\n", adminUsername)
	}

	// ── 3. 可选：example 文章/分类/评论（表为空时） ──
	var articleCount, commentCount, categoryCount int64
	db.Model(&model.Article{}).Count(&articleCount)
	db.Model(&model.Comment{}).Count(&commentCount)
	db.Model(&model.Category{}).Count(&categoryCount)

	now := time.Now()

	if categoryCount == 0 {
		cats := []model.Category{
			{Name: "技术", Slug: "tech", Description: "编程、架构与技术思考", Color: "#638cff", CreatedAt: now},
			{Name: "生活", Slug: "life", Description: "日常随笔与生活记录", Color: "#f472b6", CreatedAt: now},
			{Name: "随笔", Slug: "note", Description: "随手写下的一些想法", Color: "#34d399", CreatedAt: now},
		}
		for _, c := range cats {
			_ = db.Create(&c).Error
		}
		fmt.Println("✅ Sample categories inserted")
	}

	if articleCount == 0 {
		articles := []model.Article{
			{Title: "致那些陪我看星星的人们", Slug: "zhi-na-xie-peng-ni-kan-xing-xing-de-ren-men",
				Excerpt: "在无数个夜晚，我仰望星空，寻找属于我们的光芒。",
				Content: "# 致那些陪我看星星的人们\n\n在无数个夜晚...",
				Category: "life", Status: "published", Cover: "linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
				ViewCount: 2341, LikeCount: 187, CreatedAt: now, UpdatedAt: now},
			{Title: "Go 并发模式实战备忘录", Slug: "go-bing-fa-mo-shi-shi-zhan-bei-wang-lu",
				Excerpt: "从 select 到 errgroup 的最佳实践",
				Content: "# Go 并发模式",
				Category: "tech", Status: "published", Cover: "linear-gradient(135deg, #f093fb 0%, #f5576c 100%)",
				ViewCount: 1872, LikeCount: 134, CreatedAt: now, UpdatedAt: now},
			{Title: "【草稿】夏日祭回忆录", Slug: "cao-gao-xia-ri-jiao-hui-yi-lu",
				Excerpt: "祭典的灯火、浴衣的少女",
				Content: "# 夏日祭回忆录",
				Category: "life", Status: "draft", Cover: "linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%)",
				ViewCount: 0, LikeCount: 0, CreatedAt: now, UpdatedAt: now},
		}
		for _, a := range articles {
			_ = db.Create(&a).Error
		}
		fmt.Println("✅ Sample articles inserted")
	}

	if commentCount == 0 {
		comments := []model.Comment{
			{ArticleID: 1, UserID: nil, Nickname: "匿名猫猫", AvatarColor: "#a78bfa", Content: "收藏了！", Likes: 11, Status: "approved", CreatedAt: now},
			{ArticleID: 1, UserID: nil, Nickname: "路过的小星星", AvatarColor: "#fbbf24", Content: "五颗星！", Likes: 8, Status: "pending", CreatedAt: now},
			{ArticleID: 2, UserID: nil, Nickname: "CodeRunner", AvatarColor: "#60a5fa", Content: "errgroup timeout 求细讲", Likes: 5, Status: "approved", CreatedAt: now},
		}
		for _, c := range comments {
			_ = db.Create(&c).Error
		}
		fmt.Println("✅ Sample comments inserted")
	}

	fmt.Println("✅ Seed complete")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
