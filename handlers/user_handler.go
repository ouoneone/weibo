package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"weibo/pkg/response"
	"weibo/services"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *services.UserService
}

// NewUserHandler 创建新的用户处理器
func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// RegisterHandler 注册处理器
func (h *UserHandler) RegisterHandler(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
		Email    string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.userService.Register(req.Username, req.Password, req.Email)
	if err != nil {
		HandleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "register success", gin.H{
		"user_id":  user.ID,
		"username": user.Username,
	})
}

// LoginHandler 登录处理器
func (h *UserHandler) LoginHandler(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	user, token, err := h.userService.Login(req.Username, req.Password)
	if err != nil {
		HandleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "login success", gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}

// ProfileHandler 获取用户信息（需要认证）
func (h *UserHandler) ProfileHandler(c *gin.Context) {
	userID, _ := c.Get("userID")
	username, _ := c.Get("username")

	response.Success(c, gin.H{
		"user_id":  userID,
		"username": username,
	})
}