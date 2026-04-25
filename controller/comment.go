package controller

import (
	"net/http"
	"strconv"

	"forum-go/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CommentController struct {
	commentService *service.CommentService
}

func NewCommentController(db *gorm.DB) *CommentController {
	return &CommentController{
		commentService: service.NewCommentService(db),
	}
}

type CreateCommentRequest struct {
	Content string `json:"content"`
}

// 发表评论
func (ctl *CommentController) CreateComment(c *gin.Context) {
	// 1. 取路径参数里的帖子 id
	postIDStr := c.Param("id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "帖子ID错误",
		})
		return
	}

	// 2. 解析请求体
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数错误",
		})
		return
	}

	// 3. 从 JWT 中间件里取当前登录用户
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

	// 4. 调用 service
	err = ctl.commentService.CreateComment(uint(postID), uint(userID), req.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "评论成功",
	})
}

// 查看评论列表
func (ctl *CommentController) GetCommentsByPostID(c *gin.Context) {
	postIDStr := c.Param("id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "帖子ID错误",
		})
		return
	}

	comments, err := ctl.commentService.GetCommentsByPostID(uint(postID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": comments,
	})
}