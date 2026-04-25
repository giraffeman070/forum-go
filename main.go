package main

import (
	"log"

	"forum-go/config"
	"forum-go/controller"
	"forum-go/logger"
	"forum-go/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 初始化日志
	if err := logger.Init(); err != nil {
		log.Fatal("日志初始化失败:", err)
	}

	// 2. 初始化数据库
	db := config.InitMySQL()

	// 3. 初始化 Gin
	r := gin.Default()

	// 4. 初始化 Controller
	userController := controller.NewUserController(db)
	postController := controller.NewPostController(db)
	commentController := controller.NewCommentController(db)

	// ===================== 测试接口 =====================
	r.GET("/ping", func(c *gin.Context) {
		log.Println("收到 /ping 请求")
		c.JSON(200, gin.H{"message": "pong"})
	})

	// ===================== 用户模块 =====================
	r.POST("/register", userController.Register)
	r.POST("/login", userController.Login)
	r.GET("/users", userController.GetUserList)
	// ===================== 帖子模块（无需登录） =====================
	r.GET("/posts", postController.GetPostList)
	r.GET("/posts/:id/comments", commentController.GetCommentsByPostID)

	// ===================== 需要登录的接口 =====================
	authGroup := r.Group("/")
	authGroup.Use(middleware.JWTAuth())
	{
		// 用户信息
		authGroup.GET("/user/info", func(c *gin.Context) {
			userID, _ := c.Get("user_id")
			username, _ := c.Get("username")

			log.Printf("访问 /user/info, user_id=%v, username=%v\n", userID, username)

			c.JSON(200, gin.H{
				"message":  "已登录",
				"user_id":  userID,
				"username": username,
			})
		})

		// 发帖
		authGroup.POST("/posts", postController.CreatePost)

		// 删除帖子
		authGroup.DELETE("/posts/:id", postController.DeletePost)
		authGroup.POST("/posts/:id/comments", commentController.CreateComment)
	}

	// 5. 启动服务
	log.Println("server running at :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("服务启动失败:", err)
	}
}