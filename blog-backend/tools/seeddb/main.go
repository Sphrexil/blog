package main

import (
	"fmt"
	"os"

	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("./data/blog.db"), &gorm.Config{})
	if err != nil {
		fmt.Println("Open error:", err)
		os.Exit(1)
	}
	db.AutoMigrate(&model.Article{}, &model.Comment{}, &model.User{}, &model.Like{}, &model.Bookmark{})

	// 清空已有数据
	db.Exec("DELETE FROM articles; DELETE FROM comments; DELETE FROM users; DELETE FROM likes; DELETE FROM bookmarks;")
	db.Exec("UPDATE sqlite_sequence SET seq=0")

	// 插入管理员用户
	admin := model.User{Username: "admin", Email: "admin@hoshizora.dev", Password: "admin123", IsAdmin: true}
	if err := db.Create(&admin).Error; err != nil {
		fmt.Println("Insert admin error:", err)
		os.Exit(1)
	}
	fmt.Printf("Created admin user id=%d\n", admin.ID)

	// 插入示例文章
	articles := []model.Article{
		{
			Title:     "欢迎来到星光夢幻ノ手帳",
			Slug:      "welcome-to-hoshizora",
			Excerpt:   "这是一个用 Go + Astro 构建的二次元个人博客",
			Content:   "# 欢迎\n\n这是我的个人博客「**星光夢幻ノ手帳**」。\n\n在这里我会记录关于技术、动漫和生活的点点滴滴。",
			Category:  "life",
			Status:    "published",
			ViewCount: 128,
			LikeCount: 5,
		},
		{
			Title:     "Hello World — 博客启动篇",
			Slug:      "hello-world",
			Excerpt:   "博客搭建的第一步，记录初始环境配置和架构设计。",
			Content:   "这是我的第一篇文章。博客正在搭建中，更多内容敬请期待！\n\n## 技术栈\n- Go + Gin\n- Astro + Vue 3\n- SQLite",
			Category:  "tech",
			Status:    "published",
			ViewCount: 64,
			LikeCount: 3,
		},
		{
			Title:     "二次元壁纸收藏指南",
			Slug:      "anime-wallpaper-guide",
			Excerpt:   "如何收集和整理高清二次元壁纸",
			Content:   "壁纸是二次元文化不可或缺的一部分...\n\n## 网站推荐\n- Safebooru\n- Wallhaven\n- Pixiv",
			Category:  "anime",
			Status:    "published",
			ViewCount: 256,
			LikeCount: 12,
		},
	}

	for i := range articles {
		if err := db.Create(&articles[i]).Error; err != nil {
			fmt.Printf("Insert article '%s' error: %v\n", articles[i].Title, err)
			os.Exit(1)
		}
		fmt.Printf("Created article id=%d title=%s\n", articles[i].ID, articles[i].Title)
	}

	// 插入示例评论
	uid := admin.ID
	comments := []model.Comment{
		{ArticleID: 1, UserID: &uid, Nickname: "星光旅人", Content: "欢迎来到这个美好的角落！🎉"},
		{ArticleID: 1, UserID: &uid, Nickname: "星空守望者", Content: "博客界面非常漂亮，继续加油！"},
		{ArticleID: 2, UserID: &uid, Nickname: "技术宅", Content: "期待更多技术文章！"},
	}
	for i := range comments {
		if err := db.Create(&comments[i]).Error; err != nil {
			fmt.Printf("Insert comment error: %v\n", err)
		} else {
			fmt.Printf("Created comment id=%d\n", comments[i].ID)
		}
	}

	// 插入 Like 和 Bookmark
	db.Create(&model.Like{ArticleID: 1, UserID: uid})
	db.Create(&model.Like{ArticleID: 2, UserID: uid})
	db.Create(&model.Bookmark{ArticleID: 1, UserID: uid})
	fmt.Println("Created likes and bookmarks")

	// 验证
	var count int64
	db.Model(&model.Article{}).Count(&count)
	fmt.Printf("\n✅ Database seeded: %d articles\n", count)
	db.Model(&model.User{}).Count(&count)
	fmt.Printf("✅ %d users\n", count)
	db.Model(&model.Comment{}).Count(&count)
	fmt.Printf("✅ %d comments\n", count)
	db.Model(&model.Like{}).Count(&count)
	fmt.Printf("✅ %d likes\n", count)
	db.Model(&model.Bookmark{}).Count(&count)
	fmt.Printf("✅ %d bookmarks\n", count)
}
