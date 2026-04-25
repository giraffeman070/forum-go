package controller

import (
	"net/http"
	"strconv"

	"forum-go/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PostController struct {
	postService *service.PostService
}

// 构造函数
func NewPostController(db *gorm.DB) *PostController {
	return &PostController{
		postService: service.NewPostService(db),
	}
}

type CreatePostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// 发帖
func (ctl *PostController) CreatePost(c *gin.Context) {
	var req CreatePostRequest

	// 1. 解析前端传来的 JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数错误",
		})
		return
	}

	// 2. 从 JWT 中间件存入的上下文里取当前登录用户 ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "用户未登录",
		})
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "用户信息错误",
		})
		return 
	}

	// 3. 调用 service 发帖
	err := ctl.postService.CreatePost(req.Title, req.Content, uint(userID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "发布成功",
	})
}

// 查看帖子列表
func (ctl *PostController) GetPostList(c *gin.Context) {
	posts, err := ctl.postService.GetPostList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "获取帖子列表失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取成功",
		"data":    posts,
	})
}

// 删除帖子
func (ctl *PostController) DeletePost(c *gin.Context) {
	// 1. 获取路径参数 id
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "帖子ID错误",
		})
		return
	}

	// 2. 获取当前登录用户 ID
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "用户未登录",
		})
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "用户信息错误",
		})
		return
	}

	// 3. 调用 service 删除
	err = ctl.postService.DeletePost(uint(id), uint(userID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "删除成功",
	})
}