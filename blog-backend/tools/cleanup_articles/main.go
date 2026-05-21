package main

import (
	"fmt"
	"os"

	"github.com/yourname/hoshizora-blog/internal/config"
)

func main() {
	cfg := config.Load()
	db := cfg.DB
	var count int64
	db.Table("articles").Count(&count)
	fmt.Printf("Articles: %d\n", count)
	for i := 0; i < int(count); i++ {
		db.Exec("DELETE FROM articles WHERE id NOT IN (SELECT id FROM articles ORDER BY id ASC LIMIT 3)")
	}
	db.Exec("DELETE FROM articles WHERE slug = '' OR slug IS NULL")
	db.Exec("DELETE FROM sqlite_sequence WHERE name = 'articles'")
	db.Table("articles").Count(&count)
	fmt.Printf("After cleanup Articles: %d\n", count)
	os.Exit(0)
}
