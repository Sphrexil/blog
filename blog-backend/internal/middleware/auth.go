package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTAuth validates Bearer token and sets user_id / is_admin in context
func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := c.GetHeader("Authorization")
		if tokenStr == "" {
			tokenStr = c.Query("token")
		}
		if tokenStr == "" {
			c.AbortWithStatusJSON(401, gin.H{"code": 401, "message": "missing token"})
			return
		}
		if len(tokenStr) > 7 && tokenStr[:7] == "Bearer " {
			tokenStr = tokenStr[7:]
		}
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401, gin.H{"code": 401, "message": "invalid token"})
			return
		}
		claims := token.Claims.(jwt.MapClaims)
		// ⑧ safe type assertion with fallback
		if v, ok := claims["user_id"].(float64); ok {
			c.Set("user_id", uint(v))
		} else {
			c.AbortWithStatusJSON(401, gin.H{"code": 401, "message": "invalid token claims"})
			return
		}
		if v, ok := claims["is_admin"].(bool); ok {
			c.Set("is_admin", v)
		} else {
			c.Set("is_admin", false)
		}
		c.Next()
	}
}

// AdminOnly rejects non-admin requests
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, _ := c.Get("is_admin")
		if !isAdmin.(bool) {
			c.AbortWithStatusJSON(403, gin.H{"code": 403, "message": "admin only"})
			return
		}
		c.Next()
	}
}

// CORS sets permissive CORS headers (development-friendly)
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}
		c.Next()
	}
}

// ⑦ RateLimit token-bucket per IP
type visitor struct {
	tokens   int
	lastSeen time.Time
}

func RateLimit(rpm, burst int) gin.HandlerFunc {
	if rpm <= 0 || burst <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	interval := 60 / time.Duration(rpm) // seconds per token refill
	mu := &sync.Mutex{}
	visitors := make(map[string]*visitor)
	// auto-cleanup stale entries every 5 min
	go func() {
		t := time.NewTicker(time.Minute * 5)
		defer t.Stop()
		for range t.C {
			mu.Lock()
			for ip, v := range visitors {
				if time.Since(v.lastSeen) > time.Minute*5 {
					delete(visitors, ip)
				}
			}
			mu.Unlock()
		}
	}()
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()
		mu.Lock()
		v, ok := visitors[ip]
		if !ok {
			v = &visitor{tokens: burst, lastSeen: now}
			visitors[ip] = v
		}
		elapsed := now.Sub(v.lastSeen).Seconds()
		if elapsed > 0 {
			add := int(elapsed / interval.Seconds())
			if add > 0 {
				v.tokens += add
				if v.tokens > burst {
					v.tokens = burst
				}
				v.lastSeen = now
			}
		}
		if v.tokens <= 0 {
			mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{"code": 429, "message": "too many requests"})
			c.Abort()
			return
		}
		v.tokens--
		mu.Unlock()
		c.Next()
	}
}
