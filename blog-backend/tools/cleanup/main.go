package main

import (
	"fmt"
	"os"

	"github.com/yourname/hoshizora-blog/internal/config"
)

func main() {
	cfg := config.Load()
	db := cfg.DB

	// Delete test-article rows (ID>3 are the bad debug inserts)
	db.Exec("DELETE FROM articles WHERE id > 3")
	db.Exec("DELETE FROM sqlite_sequence WHERE name = 'articles'")

	var cnt int64
	db.Table("articles").Count(&cnt)
	fmt.Printf("Articles after cleanup: %d\n", cnt)

	var list []struct{ ID uint; Title string }
	db.Raw("SELECT id, title FROM articles ORDER BY id").Scan(&list)
	for _, a := range list {
		fmt.Printf("  id=%d title=%s\n", a.ID, a.Title)
	}
	os.Exit(0)
}
