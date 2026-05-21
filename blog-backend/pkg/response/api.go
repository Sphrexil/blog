package response

import "github.com/gin-gonic/gin"

type Response[T any] struct {
	Code    int    `json:"code"`
	Data    T      `json:"data,omitempty"`
	Message string `json:"message"`
}

func OK[T any](c *gin.Context, data T) {
	c.JSON(200, Response[T]{Code: 200, Data: data, Message: "success"})
}

func Fail(c *gin.Context, code int, msg string) {
	c.JSON(code, Response[any]{Code: code, Message: msg})
}

type PageData[T any] struct {
	List  []T `json:"list"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
}