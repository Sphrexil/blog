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

	var articles []model.Article
	db.Find(&articles)
	fmt.Printf("Articles: %d\n", len(articles))
	for _, a := range articles {
		fmt.Printf("  - ID=%d Title=%s Slug=%s\n", a.ID, a.Title, a.Slug)
	}

	var users []model.User
	db.Find(&users)
	fmt.Printf("Users: %d\n", len(users))
	for _, u := range users {
		fmt.Printf("  - ID=%d Username=%s IsAdmin=%v\n", u.ID, u.Username, u.IsAdmin)
	}

	var comments []model.Comment
	db.Find(&comments)
	fmt.Printf("Comments: %d\n", len(comments))

	var likes []model.Like
	db.Find(&likes)
	fmt.Printf("Likes: %d\n", len(likes))

	rows, err := db.Raw("SELECT name FROM sqlite_master WHERE type='table'").Rows()
	if err != nil {
		fmt.Println("Query sqlite_master error:", err)
		return
	}
	defer rows.Close()
	fmt.Println("\nTables:")
	for rows.Next() {
		var name string
		rows.Scan(&name)
		fmt.Println(" -", name)
	}
}
