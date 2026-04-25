package middleware

import (
	"net/http"
	"strings"

	"forum-go/utils"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头里取 Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "未携带 token",
			})
			c.Abort()
			return
		}

		// 2. 检查格式：Bearer xxxxx
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "token 格式错误",
			})
			c.Abort()
			return
		}

		// 3. 解析 token
		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "token 无效或已过期",
			})
			c.Abort()
			return
		}

		// 4. 把用户信息存到上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		// 5. 放行
		c.Next()
	}
}