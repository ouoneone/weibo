package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"weibo/pkg/response"
	"weibo/services"
)

// CommentHandler 评论处理器
type CommentHandler struct {
	commentService *services.CommentService
}

// NewCommentHandler 创建新的评论处理器
func NewCommentHandler(commentService *services.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

// CreateHandler 创建评论（需要认证）
func (h *CommentHandler) CreateHandler(c *gin.Context) {
	userID, _ := c.Get("userID")

	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid post id")
		return
	}

	var req struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	comment, err := h.commentService.Create(req.Content, userID.(int64), postID)
	if err != nil {
		HandleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "comment created successfully", gin.H{
		"id":         comment.ID,
		"content":    comment.Content,
		"user_id":    comment.UserID,
		"post_id":    comment.PostID,
		"created_at": comment.CreatedAt,
	})
}

// ListHandler 获取某篇文章的所有评论（公开）
func (h *CommentHandler) ListHandler(c *gin.Context) {
	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid post id")
		return
	}

	comments, err := h.commentService.ListByPostID(postID)
	if err != nil {
		HandleError(c, err)
		return
	}

	var commentList []gin.H
	for _, comment := range comments {
		commentList = append(commentList, gin.H{
			"id":         comment.ID,
			"content":    comment.Content,
			"user_id":    comment.UserID,
			"username":   comment.User.Username,
			"post_id":    comment.PostID,
			"created_at": comment.CreatedAt,
		})
	}

	response.Success(c, gin.H{
		"comments": commentList,
	})
}