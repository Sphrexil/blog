package config

import (
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/yourname/hoshizora-blog/internal/cache"
	"github.com/yourname/hoshizora-blog/internal/model"
)

type Config struct {
	DB         *gorm.DB
	JWTSecret  string
	Port       string
	Engine     *gin.Engine
	CacheStore cache.Store
	ViewCounter *cache.ViewCounter
}

func Load() *Config {
	godotenv.Load()

	port := getEnv("PORT", "8080")
	ginMode := getEnv("GIN_MODE", "debug")
	dbDriver := getEnv("DB_DRIVER", "sqlite")
	jwtSecret := getEnv("JWT_SECRET", "dev-secret-change-me")

	gin.SetMode(ginMode)
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	db := initDB(dbDriver)

	// ⑥ 初始化缓存层（ristretto）
	cacheStore, cacheErr := cache.New()
	if cacheErr != nil {
		fmt.Fprintf(os.Stderr, "⚠️  cache init failed (non-fatal): %v\n", cacheErr)
	}

	// ⑥ 初始化视图计数器（30s flush 间隔）
	vc := cache.NewViewCounter(db, 30*time.Second)

	_ = time.Now // keep time import
	fmt.Println("✅ Database connected: " + dbDriver)
	if cacheErr == nil {
		fmt.Println("✅ Cache layer initialized (ristretto)")
	}

	return &Config{
		DB:         db,
		JWTSecret:  jwtSecret,
		Port:       port,
		Engine:     engine,
		CacheStore: cacheStore,
		ViewCounter: vc,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func initDB(driver string) *gorm.DB {
	var db *gorm.DB
	var err error

	switch driver {
	case "postgres":
		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
			getEnv("DB_HOST", "localhost"),
			getEnv("DB_USER", "postgres"),
			getEnv("DB_PASS", "postgres"),
			getEnv("DB_NAME", "hoshizora_blog"),
			getEnv("DB_PORT", "5432"),
		)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	case "sqlite":
		dbPath := getEnv("DB_PATH", "./data/blog.db")
		db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	default:
		panic("unsupported DB driver: " + driver)
	}

	if err != nil {
		panic("failed to connect to database: " + err.Error())
	}

	db.AutoMigrate(
		&model.Article{},
		&model.Comment{},
		&model.User{},
		&model.Like{},
		&model.Bookmark{},
		&model.Media{},
		&model.Setting{},
		&model.Category{},
	)

	return db
}