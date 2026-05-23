package services

import (
	"log/slog"
	"weibo/database"
	"weibo/models"
	"weibo/pkg/apperror"
	"weibo/utils"
)

// UserService 用户服务
type UserService struct {
	jwtUtil *utils.JWTUtil
}

// NewUserService 创建新的用户服务
func NewUserService(jwtUtil *utils.JWTUtil) *UserService {
	return &UserService{
		jwtUtil: jwtUtil,
	}
}

// Register 用户注册
func (s *UserService) Register(username, password, email string) (*models.User, error) {
	// 检查用户名是否已存在
	var existingUser models.User
	result := database.DB.Where("username = ?", username).First(&existingUser)
	if result.Error == nil {
		return nil, apperror.Conflict("username already exists")
	}

	// 检查邮箱是否已存在
	var existingEmailUser models.User
	result = database.DB.Where("email = ?", email).First(&existingEmailUser)
	if result.Error == nil {
		return nil, apperror.Conflict("email already exists")
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		slog.Error("failed to hash password", "error", err)
		return nil, apperror.Internal("failed to hash password")
	}

	// 创建新用户
	user := &models.User{
		Username: username,
		Password: hashedPassword,
		Email:    email,
	}

	result = database.DB.Create(user)
	if result.Error != nil {
		slog.Error("failed to create user", "error", result.Error, "username", username)
		return nil, apperror.Internal("failed to create user")
	}

	slog.Info("user registered", "user_id", user.ID, "username", username)
	return user, nil
}

// Login 用户登录
func (s *UserService) Login(username, password string) (*models.User, string, error) {
	// 查找用户
	var user models.User
	result := database.DB.Where("username = ?", username).First(&user)
	if result.Error != nil {
		return nil, "", apperror.Unauthorized("invalid username or password")
	}

	// 验证密码
	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, "", apperror.Unauthorized("invalid username or password")
	}

	// 生成JWT令牌
	token, err := s.jwtUtil.GenerateToken(user.ID, user.Username)
	if err != nil {
		slog.Error("failed to generate token", "error", err, "user_id", user.ID)
		return nil, "", apperror.Internal("failed to generate token")
	}

	slog.Info("user logged in", "user_id", user.ID, "username", username)
	return &user, token, nil
}