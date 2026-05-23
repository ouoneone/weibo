package middleware

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"
	"weibo/pkg/apperror"
	"weibo/pkg/response"
	"weibo/utils"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware(jwtUtil *utils.JWTUtil) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			slog.Warn("missing authorization header", "path", c.Request.URL.Path)
			responseError(c, apperror.Unauthorized("authorization header is required"))
			c.Abort()
			return
		}

		tokenString := ""
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			slog.Warn("invalid authorization format", "path", c.Request.URL.Path)
			responseError(c, apperror.Unauthorized("authorization header must be in the format 'Bearer {token}'"))
			c.Abort()
			return
		}

		claims, err := jwtUtil.ParseToken(tokenString)
		if err != nil {
			slog.Warn("invalid token", "error", err, "path", c.Request.URL.Path)
			responseError(c, apperror.Unauthorized("invalid token"))
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)

		slog.Info("authenticated request", "user_id", claims.UserID, "username", claims.Username, "path", c.Request.URL.Path)
		c.Next()
	}
}

// responseError 统一错误响应
func responseError(c *gin.Context, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		response.Error(c, appErr.Code, appErr.Message)
		return
	}
	response.Error(c, 500, "internal server error")
}