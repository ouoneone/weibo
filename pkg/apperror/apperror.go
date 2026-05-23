package apperror

import "net/http"

// AppError 统一业务错误类型，携带HTTP状态码
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

// New 创建自定义错误
func New(code int, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// BadRequest 400 - 请求参数错误
func BadRequest(message string) *AppError {
	return New(http.StatusBadRequest, message)
}

// Unauthorized 401 - 未认证
func Unauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, message)
}

// Forbidden 403 - 无权限
func Forbidden(message string) *AppError {
	return New(http.StatusForbidden, message)
}

// NotFound 404 - 资源不存在
func NotFound(message string) *AppError {
	return New(http.StatusNotFound, message)
}

// Conflict 409 - 资源冲突
func Conflict(message string) *AppError {
	return New(http.StatusConflict, message)
}

// Internal 500 - 内部错误
func Internal(message string) *AppError {
	return New(http.StatusInternalServerError, message)
}