package testutil

import (
	"os"
	"testing"

	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestDB opens an in-memory SQLite and auto-migrates all domain models.
func TestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}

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
		t.Fatalf("auto migrate: %v", err)
	}

	_ = os.Setenv("JWT_SECRET", "test-secret")
	return db
}
