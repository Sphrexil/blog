// +build ignore

package main

import (
	"fmt"
	"os"

	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// Auto-migrate new admin tables
	if err := db.AutoMigrate(
		&model.Media{},
		&model.Setting{},
		&model.Category{},
	); err != nil {
		panic(err)
	}
	fmt.Println("admin tables migrated")
}
