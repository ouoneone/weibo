package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"weibo/pkg/response"
	"weibo/services"
)

// PostHandler 文章处理器
type PostHandler struct {
	postService *services.PostService
}

// NewPostHandler 创建新的文章处理器
func NewPostHandler(postService *services.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

// CreateHandler 创建文章（需要认证）
func (h *PostHandler) CreateHandler(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	post, err := h.postService.Create(req.Title, req.Content, userID.(int64))
	if err != nil {
		HandleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "post created successfully", gin.H{
		"id":         post.ID,
		"title":      post.Title,
		"content":    post.Content,
		"user_id":    post.UserID,
		"created_at": post.CreatedAt,
	})
}

// GetHandler 获取单个文章详情
func (h *PostHandler) GetHandler(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid post id")
		return
	}

	post, err := h.postService.GetByID(id)
	if err != nil {
		HandleError(c, err)
		return
	}

	response.Success(c, gin.H{
		"id":         post.ID,
		"title":      post.Title,
		"content":    post.Content,
		"user_id":    post.UserID,
		"username":   post.User.Username,
		"created_at": post.CreatedAt,
		"updated_at": post.UpdatedAt,
	})
}

// ListHandler 获取所有文章列表
func (h *PostHandler) ListHandler(c *gin.Context) {
	posts, err := h.postService.List()
	if err != nil {
		HandleError(c, err)
		return
	}

	var postList []gin.H
	for _, post := range posts {
		postList = append(postList, gin.H{
			"id":         post.ID,
			"title":      post.Title,
			"content":    post.Content,
			"user_id":    post.UserID,
			"username":   post.User.Username,
			"created_at": post.CreatedAt,
		})
	}

	response.Success(c, gin.H{
		"posts": postList,
	})
}

// UpdateHandler 更新文章（需要认证，仅作者可更新）
func (h *PostHandler) UpdateHandler(c *gin.Context) {
	userID, _ := c.Get("userID")

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid post id")
		return
	}

	var req struct {
		Title   string `json:"title" binding:"required"`
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	post, err := h.postService.Update(id, req.Title, req.Content, userID.(int64))
	if err != nil {
		HandleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "post updated successfully", gin.H{
		"id":         post.ID,
		"title":      post.Title,
		"content":    post.Content,
		"updated_at": post.UpdatedAt,
	})
}

// DeleteHandler 删除文章（需要认证，仅作者可删除）
func (h *PostHandler) DeleteHandler(c *gin.Context) {
	userID, _ := c.Get("userID")

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid post id")
		return
	}

	err = h.postService.Delete(id, userID.(int64))
	if err != nil {
		HandleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "post deleted successfully", nil)
}