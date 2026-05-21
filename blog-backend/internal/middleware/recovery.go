package middleware

import (
	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				c.AbortWithStatusJSON(500, gin.H{"code": 500, "message": "internal error"})
			}
		}()
		c.Next()
	}
}
