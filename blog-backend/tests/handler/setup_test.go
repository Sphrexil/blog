package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/yourname/hoshizora-blog/internal/handler"
	"github.com/yourname/hoshizora-blog/internal/middleware"
	"github.com/yourname/hoshizora-blog/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestEnv 测试环境
type TestEnv struct {
	Router          *gin.Engine
	DB              *gorm.DB
	ArticleH        *handler.ArticleHandler
	CommentH        *handler.CommentHandler
	LikeH           *handler.LikeHandler
	AuthH           *handler.AuthHandler
	AdminH          *handler.AdminHandler
	DashboardH      *handler.DashboardHandler
	MediaH          *handler.MediaHandler
	SettingsH       *handler.SettingsHandler
	AdminCommentH   *handler.AdminCommentHandler
	CategoryH       *handler.CategoryHandler
	jwtSecret       string
	testUserID      uint
	testAdminID     uint
	testArticleID   uint
	testCategoryID  uint
	testCommentID   uint
	cleanup         func()
}

// SetupTestEnv 初始化独立数据库测试环境（每次调用无副作用，可任意顺序调用）
func SetupTestEnv(t interface {
	Fatalf(format string, args ...any)
}) *TestEnv {
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=private"), &gorm.Config{})
	if err != nil {
		t.Fatalf("fail open db: %v", err)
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

	jwtSecret := "test-jwt-secret-for-unit-testing"

	articleH  := handler.NewArticleHandler(db)
	commentH  := handler.NewCommentHandler(db)
	likeH     := handler.NewLikeHandler(db)
	authH     := handler.NewAuthHandler(db, jwtSecret)
	adminH    := handler.NewAdminHandler(db)
	dashH     := handler.NewDashboardHandler(db)
	mediaH    := handler.NewMediaHandler(db)
	settingsH := handler.NewSettingsHandler(db)
	adminCmth := handler.NewAdminCommentHandler(db)
	categoryH := handler.NewCategoryHandler(db)

	r := gin.New()
	r.Static("/assets", "./web/dist/assets")
	r.Static("/uploads", "./web/uploads")

	// ═══ Public API ═══
	v1 := r.Group("/api/v1")
	{
		v1.GET("/articles", articleH.List)
		v1.GET("/articles/:id", articleH.Get)
		v1.GET("/articles/:id/comments", commentH.List)
		v1.POST("/articles/:id/comments", commentH.Create)
		v1.POST("/comments/:id/like", commentH.Like)
		v1.GET("/random-name", handler.RandomName)
		v1.GET("/stats", handler.Stats(db))
		v1.GET("/categories", categoryH.List)

		auth := v1.Group("/auth")
		auth.POST("/register", authH.Register)
		auth.POST("/login", authH.Login)

		logged := v1.Group("")
		logged.Use(middleware.JWTAuth(jwtSecret))
		{
			logged.POST("/articles/:id/like", likeH.ToggleLike)
			logged.POST("/articles/:id/bookmark", likeH.ToggleBookmark)
		}

		admin := v1.Group("")
		admin.Use(middleware.JWTAuth(jwtSecret), middleware.AdminOnly())
		{
			admin.POST("/articles", articleH.Create)
			admin.PUT("/articles/:id", articleH.Update)
			admin.DELETE("/articles/:id", articleH.Delete)
		}
	}

	// ═══ Admin API ═══
	adminGroup := r.Group("/api/admin/v1")
	adminGroup.Use(middleware.JWTAuth(jwtSecret), middleware.AdminOnly())
	{
		adminGroup.GET("/dashboard", dashH.Overview)
		adminGroup.GET("/stats/trend", dashH.Trend)

	artAdmin := adminGroup.Group("/articles")
	{
			artAdmin.POST("", articleH.Create)
			artAdmin.PUT("/:id", articleH.Update)
			artAdmin.DELETE("/:id", articleH.Delete)
			artAdmin.POST("/batch-delete", adminH.BatchDeleteArticles)
		}

		cmtAdmin := adminGroup.Group("/comments")
		{
			cmtAdmin.GET("", adminCmth.ListAdmin)
			cmtAdmin.POST("/:id/approve", adminCmth.Approve)
			cmtAdmin.DELETE("/:id", adminCmth.Delete)
		}

		mediaAdmin := adminGroup.Group("/media")
		{
			mediaAdmin.GET("", mediaH.List)
			mediaAdmin.POST("/upload", mediaH.Upload)
			mediaAdmin.DELETE("/:id", mediaH.Delete)
		}

		catAdmin := adminGroup.Group("/categories")
		{
			catAdmin.GET("", adminH.ListCategories)
			catAdmin.POST("", adminH.CreateCategory)
			catAdmin.PUT("/:id", adminH.UpdateCategory)
			catAdmin.DELETE("/:id", adminH.DeleteCategory)
		}

		settingsAdmin := adminGroup.Group("/settings")
		{
			settingsAdmin.GET("", settingsH.Get)
			settingsAdmin.PUT("", settingsH.Update)
		}

		usersAdmin := adminGroup.Group("/users")
		{
			usersAdmin.PUT("/:id/role", adminH.UpdateUserRole)
		}
	}

	env := &TestEnv{
		Router:        r,
		DB:            db,
		ArticleH:      articleH,
		CommentH:      commentH,
		LikeH:         likeH,
		AuthH:         authH,
		AdminH:        adminH,
		DashboardH:    dashH,
		MediaH:        mediaH,
		SettingsH:     settingsH,
		AdminCommentH: adminCmth,
		CategoryH:     categoryH,
		jwtSecret:     jwtSecret,
	}

	env.seed(t)
	return env
}

// Cleanup removes all seed data so subsequent tests start fresh.
func (e *TestEnv) Cleanup() {
	tables := []string{
		"likes", "bookmarks", "comments", "articles",
		"media", "categories", "settings", "users",
	}
	for _, t := range tables {
		e.DB.Exec("DELETE FROM " + t)
	}
}

func (e *TestEnv) seed(t interface {
	Fatalf(format string, args ...any)
}) {
	user := model.User{Username: "testuser", Email: "test@test.com", Password: "test123"}
	if err := e.DB.Create(&user).Error; err != nil {
		t.Fatalf("seed user fail: %v", err)
	}
	e.testUserID = user.ID

	// seed admin user (idempotent)
	admin := model.User{Username: "admin", Email: "admin@hoshizora.dev", Password: "admin123", IsAdmin: true}
	if err := e.DB.Create(&admin).Error; err != nil {
		t.Fatalf("seed admin fail: %v", err)
	}
	e.testAdminID = admin.ID

	// seed category (idempotent)
	cat := model.Category{Name: "Tech", Slug: "tech", Color: "#638cff"}
	if err := e.DB.Create(&cat).Error; err != nil {
		t.Fatalf("seed category fail: %v", err)
	}
	e.testCategoryID = cat.ID

	article := model.Article{
		Title:   "Test Article",
		Slug:    "test-article",
		Content: "# Test Content\nTest body.",
		Excerpt: "Test excerpt",
		Category: "tech",
		Status:  "published",
	}
	if err := e.DB.Where("slug = ?", "test-article").FirstOrCreate(&article).Error; err != nil {
		t.Fatalf("seed article fail: %v", err)
	}
	e.testArticleID = article.ID

	comment := model.Comment{
		ArticleID: article.ID,
		Nickname:  "Tester",
		Content:   "Test comment",
		Status:    "pending",
	}
	if err := e.DB.Create(&comment).Error; err != nil {
		t.Fatalf("seed comment fail: %v", err)
	}
	e.testCommentID = comment.ID
}

func (e *TestEnv) genUserToken() string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  e.testUserID,
		"is_admin": false,
	})
	s, _ := token.SignedString([]byte(e.jwtSecret))
	return s
}

func (e *TestEnv) genAdminToken() string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  e.testAdminID,
		"is_admin": true,
	})
	s, _ := token.SignedString([]byte(e.jwtSecret))
	return s
}

func (e *TestEnv) do(method, path, token string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.Router.ServeHTTP(w, req)
	return w
}

func (e *TestEnv) Get(path string, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.Router.ServeHTTP(w, req)
	return w
}

// assertCode verifies the recorder status and reports PASS on success.
func assertCode(t interface {
	Fatalf(format string, args ...any)
}, name string, w *httptest.ResponseRecorder, expected int) {
	if w.Code != expected {
		t.Fatalf("[%s] expect status %d, got %d, body: %s",
			name, expected, w.Code, w.Body.String())
	}
	fmt.Printf("[PASS] %s: status=%d\n", name, w.Code)
}

// parseBody decode response JSON into v
func parseBody(w *httptest.ResponseRecorder, v any) {
	json.Unmarshal(w.Body.Bytes(), v)
}

var _ = os.Args
var _ = json.Marshal
