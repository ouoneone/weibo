package services

import (
	"log/slog"
	"weibo/database"
	"weibo/models"
	"weibo/pkg/apperror"
)

// PostService 文章服务
type PostService struct{}

// NewPostService 创建新的文章服务
func NewPostService() *PostService {
	return &PostService{}
}

// Create 创建文章（仅已认证用户）
func (s *PostService) Create(title, content string, userID int64) (*models.Post, error) {
	post := &models.Post{
		Title:     title,
		Content:   content,
		UserID:    userID,
		CreatedBy: &userID,
	}

	result := database.DB.Create(post)
	if result.Error != nil {
		slog.Error("failed to create post", "error", result.Error, "user_id", userID)
		return nil, apperror.Internal("failed to create post")
	}

	slog.Info("post created", "post_id", post.ID, "user_id", userID)
	return post, nil
}

// GetByID 获取单个文章详情
func (s *PostService) GetByID(id int64) (*models.Post, error) {
	var post models.Post
	result := database.DB.Preload("User").First(&post, id)
	if result.Error != nil {
		return nil, apperror.NotFound("post not found")
	}

	return &post, nil
}

// List 获取所有文章列表
func (s *PostService) List() ([]models.Post, error) {
	var posts []models.Post
	result := database.DB.Preload("User").Find(&posts)
	if result.Error != nil {
		slog.Error("failed to list posts", "error", result.Error)
		return nil, apperror.Internal("failed to list posts")
	}

	return posts, nil
}

// Update 更新文章（仅作者可更新）
func (s *PostService) Update(id int64, title, content string, userID int64) (*models.Post, error) {
	var post models.Post
	result := database.DB.First(&post, id)
	if result.Error != nil {
		return nil, apperror.NotFound("post not found")
	}

	if post.UserID != userID {
		return nil, apperror.Forbidden("only the author can update this post")
	}

	post.Title = title
	post.Content = content
	post.UpdatedBy = &userID

	result = database.DB.Save(&post)
	if result.Error != nil {
		slog.Error("failed to update post", "error", result.Error, "post_id", id)
		return nil, apperror.Internal("failed to update post")
	}

	slog.Info("post updated", "post_id", id, "user_id", userID)
	return &post, nil
}

// Delete 删除文章（仅作者可删除）
func (s *PostService) Delete(id int64, userID int64) error {
	var post models.Post
	result := database.DB.First(&post, id)
	if result.Error != nil {
		return apperror.NotFound("post not found")
	}

	if post.UserID != userID {
		return apperror.Forbidden("only the author can delete this post")
	}

	result = database.DB.Delete(&post)
	if result.Error != nil {
		slog.Error("failed to delete post", "error", result.Error, "post_id", id)
		return apperror.Internal("failed to delete post")
	}

	slog.Info("post deleted", "post_id", id, "user_id", userID)
	return nil
}