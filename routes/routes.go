package routes

import (
	"github.com/gin-gonic/gin"
	"weibo/handlers"
	"weibo/middleware"
	"weibo/services"
	"weibo/utils"
)

// SetupRoutes 初始化路由
func SetupRoutes(engine *gin.Engine, userService *services.UserService, postService *services.PostService, commentService *services.CommentService, jwtUtil *utils.JWTUtil) {
	userHandler := handlers.NewUserHandler(userService)
	postHandler := handlers.NewPostHandler(postService)
	commentHandler := handlers.NewCommentHandler(commentService)

	// 公开路由（不需要认证）
	public := engine.Group("/api")
	{
		public.POST("/register", userHandler.RegisterHandler)
		public.POST("/login", userHandler.LoginHandler)
		public.GET("/posts", postHandler.ListHandler)
		public.GET("/posts/:id", postHandler.GetHandler)
		public.GET("/posts/:id/comments", commentHandler.ListHandler)
	}

	// 认证路由（需要JWT认证）
	protected := engine.Group("/api")
	protected.Use(middleware.AuthMiddleware(jwtUtil))
	{
		protected.GET("/profile", userHandler.ProfileHandler)
		protected.POST("/posts", postHandler.CreateHandler)
		protected.PUT("/posts/:id", postHandler.UpdateHandler)
		protected.DELETE("/posts/:id", postHandler.DeleteHandler)
		protected.POST("/posts/:id/comments", commentHandler.CreateHandler)
	}
}