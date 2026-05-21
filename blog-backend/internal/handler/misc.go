package handler

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RandomName(c *gin.Context) {
	rand.Seed(time.Now().UnixNano())
	names := []string{
		"星奈", "夢見", "藍羽", "櫻子", "千夜",
		"月見", "風鈴", "雪兎", "霞草", "雨音",
		"霧乃", "燈里", "琴葉", "日向", "紫苑",
	}
	c.String(http.StatusOK, names[rand.Intn(len(names))])
}

func Stats(db *gorm.DB) func(c *gin.Context) {
	return func(c *gin.Context) {
		var articleCount, commentCount, totalViews int64
		db.Table("articles").Count(&articleCount)
		db.Table("articles").Select("COALESCE(SUM(view_count),0)").Scan(&totalViews)
		db.Table("comments").Count(&commentCount)
		c.JSON(200, gin.H{
			"code":    200,
			"data":    gin.H{"articles": articleCount, "views": totalViews, "comments": commentCount},
			"message": "success",
		})
	}
}
