package router

// *****************************************************************************
// インポート
// *****************************************************************************

import (
	"net/http"

	"management-app/backend/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// *****************************************************************************
// 関数
// *****************************************************************************

// SetupRouter ルーティングを設定します。
func SetupRouter(userHandler *handler.UserHandler) *gin.Engine {

	// ルーター生成
	router := gin.Default()

	// CORS設定
	router.Use(cors.Default())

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

	// 結果
	return router
}
