package router

import (
	"net/http"

	"management-app/backend/internal/handler"

	"github.com/gin-gonic/gin"
)

// SetupRouter ルーティングを設定します。
func SetupRouter(userHandler *handler.UserHandler) *gin.Engine {

	router := gin.Default()

	// ヘルスチェック
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// ユーザーAPI
	router.GET("/users", userHandler.FindAll)
	router.GET("/users/:key", userHandler.FindByKey)
	router.POST("/users", userHandler.Create)
	router.PUT("/users/:key", userHandler.Update)
	router.DELETE("/users/:key", userHandler.Delete)

	return router
}
