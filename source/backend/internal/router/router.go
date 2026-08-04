package router

import (
	"management-app/backend/internal/handler"

	"github.com/gin-gonic/gin"
)

// SetupRouter ルーティングを設定します。
func SetupRouter(userHandler *handler.UserHandler) *gin.Engine {

	router := gin.Default()

	// ヘルスチェック
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// ユーザー
	router.GET("/users", userHandler.FindAll)

	return router
}
