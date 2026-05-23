package services

import (
	"log/slog"
	"weibo/database"
	"weibo/models"
	"weibo/pkg/apperror"
)

// CommentService 评论服务
type CommentService struct{}

// NewCommentService 创建新的评论服务
func NewCommentService() *CommentService {
	return &CommentService{}
}

// Create 创建评论（仅已认证用户）
func (s *CommentService) Create(content string, userID int64, postID int64) (*models.Comment, error) {
	// 检查文章是否存在
	var post models.Post
	result := database.DB.First(&post, postID)
	if result.Error != nil {
		return nil, apperror.NotFound("post not found")
	}

	comment := &models.Comment{
		Content:   content,
		UserID:    userID,
		PostID:    postID,
		CreatedBy: &userID,
	}

	result = database.DB.Create(comment)
	if result.Error != nil {
		slog.Error("failed to create comment", "error", result.Error, "user_id", userID, "post_id", postID)
		return nil, apperror.Internal("failed to create comment")
	}

	slog.Info("comment created", "comment_id", comment.ID, "user_id", userID, "post_id", postID)
	return comment, nil
}

// ListByPostID 获取某篇文章的所有评论列表
func (s *CommentService) ListByPostID(postID int64) ([]models.Comment, error) {
	var comments []models.Comment
	result := database.DB.Preload("User").Where("post_id = ?", postID).Find(&comments)
	if result.Error != nil {
		slog.Error("failed to list comments", "error", result.Error, "post_id", postID)
		return nil, apperror.Internal("failed to list comments")
	}

	return comments, nil
}