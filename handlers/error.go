package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"weibo/pkg/apperror"
	"weibo/pkg/response"
)

// HandleError 统一错误响应处理
func HandleError(c *gin.Context, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		response.Error(c, appErr.Code, appErr.Message)
		return
	}
	response.Error(c, http.StatusInternalServerError, "internal server error")
}