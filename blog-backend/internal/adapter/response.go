package adapter

import "github.com/yourname/hoshizora-blog/internal/errcode"

// ApiResult 统一 API 响应结构（后端 handler → client 契约）
type ApiResult struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message"`
}

// Ok 构造成功响应
func Ok(data interface{}) ApiResult {
	return ApiResult{Code: 200, Data: data, Message: errcode.OK}
}

// Err 构造失败响应
func Err(code int, msg string) ApiResult {
	return ApiResult{Code: code, Data: nil, Message: msg}
}

// ErrCode 构造失败响应（基于业务码常量）
func ErrCode(code int, msg string) ApiResult {
	return ApiResult{Code: code, Message: msg}
}

// Created 构造 201 创建响应
func Created(data interface{}) ApiResult {
	return ApiResult{Code: 201, Data: data, Message: "created"}
}
